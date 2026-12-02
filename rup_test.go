package rup

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"ratna/api"
)

// The tests keep their data in a temporary folder, not the real one.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "rup-test-")
	if err != nil {
		panic(err)
	}
	testDir = dir
	storeDir = func() (string, error) { return dir, nil }
	Register()
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

var testDir string

// freshStore forgets everything saved with भण्डार, like a new install.
func freshStore() {
	os.Remove(filepath.Join(testDir, "भण्डार.json"))
	theStore = &store{}
}

// Each App gets its own Gio renderer, as in a real window.
var renderers = map[*App]*gioRenderer{}

func rend(a *App) *gioRenderer {
	if renderers[a] == nil {
		renderers[a] = newGioRenderer(a)
	}
	return renderers[a]
}

// open runs a program whose चलाउ, instead of opening a window, hands the
// App to the test.
func open(t *testing.T, src string) *App {
	t.Helper()
	var got *App
	RunApp = func(a *App) error { got = a; return nil }
	defer func() { RunApp = runWindow }()
	if code := Run(src, ""); code != 0 {
		t.Fatalf("program failed (exit %d)", code)
	}
	if got == nil {
		t.Fatal("program did not call रूप.चलाउ")
	}
	return got
}

// frame lays the app out once, without drawing it.
func frame(a *App) {
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Constraints: layout.Exact(image.Pt(420, 760)),
		Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now()}
	rend(a).Frame(gtx)
}

// tap presses the button whose label is label, then runs a frame so the
// handler runs and the tree is rebuilt.
func tap(t *testing.T, a *App, label string) {
	t.Helper()
	path, ok := findButton(a.tree, label, "r")
	if !ok {
		t.Fatalf("no button %q", label)
	}
	frame(a) // makes sure the button's state exists
	rend(a).clicks[path].Click()
	frame(a)
}

// texts lists every पाठ in the tree, in order.
func texts(n api.Object) []string {
	h, ok := n.(*api.Hash)
	if !ok {
		return nil
	}
	if kindOf(h) == kText {
		return []string{str(h, keyValue)}
	}
	var out []string
	if kids := children(h); kids != nil {
		for _, k := range kids {
			out = append(out, texts(k)...)
		}
	} else if k, ok := get(h, keyKids); ok {
		out = texts(k)
	}
	return out
}

func readExample(t *testing.T, name string) string {
	src, err := os.ReadFile(filepath.Join("examples", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}

func TestCounter(t *testing.T) {
	freshStore()
	a := open(t, readExample(t, "गन्ती.ra"))
	if got := texts(a.tree)[1]; got != "०" {
		t.Fatalf("start: got %q, want ०", got)
	}
	for i := 0; i < 3; i++ {
		tap(t, a, "+ थप")
	}
	tap(t, a, "− घटाउ")
	if got := texts(a.tree)[1]; got != "२" {
		t.Fatalf("after +3 −1: got %q, want २", got)
	}
	theStore = &store{} // the app is killed and started again
	if got := texts(open(t, readExample(t, "गन्ती.ra")).tree)[1]; got != "२" {
		t.Fatalf("after a restart: got %q, want २ (भण्डार should remember)", got)
	}
}

func TestHandlerErrorShowsOnScreen(t *testing.T) {
	a := open(t, `रूप = "रूप" ल्याउ
काम दृश्य()
  रूप.बटन("टुट", काम() १ / ० सकियो)
सकियो
रूप.चलाउ("x", दृश्य)`)
	tap(t, a, "टुट")
	if a.err == nil || !strings.Contains(a.err.Message, "लाइन") {
		t.Fatalf("want an error with its line, got %v", a.err)
	}
}

func TestBadWidgetIsAnError(t *testing.T) {
	RunApp = func(a *App) error { return nil }
	defer func() { RunApp = runWindow }()
	if code := Run(`रूप = "रूप" ल्याउ
रूप.ठाडो([१, २])`, ""); code == 0 {
		t.Fatal("a list of numbers is not widgets: want an error")
	}
}

// TestScreenshot draws the counter app on the GPU without a window and saves
// PNGs, so a person can look at them: RUP_SHOTS=dir go test -run Screenshot
func TestScreenshot(t *testing.T) {
	dir := os.Getenv("RUP_SHOTS")
	if dir == "" {
		t.Skip("set RUP_SHOTS=folder to save screenshots")
	}
	freshStore()
	for _, name := range []string{"गन्ती.ra", "नमस्ते.ra", "किनमेल.ra"} {
		a := open(t, readExample(t, name))
		if name == "गन्ती.ra" {
			for i := 0; i < 7; i++ {
				tap(t, a, "+ थप")
			}
		}
		if name == "किनमेल.ra" {
			tap(t, a, "थप्नुहोस्")
		}
		shot(t, a, filepath.Join(dir, strings.TrimSuffix(name, ".ra")+".png"))
	}
}

func shot(t *testing.T, a *App, file string) {
	size := image.Pt(840, 1520) // a phone-like 420×760 dp window at 2× scale
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Skipf("no GPU for headless drawing: %v", err)
	}
	defer w.Release()
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Constraints: layout.Exact(size),
		Metric: unit.Metric{PxPerDp: 2, PxPerSp: 2}, Now: time.Now()}
	var router input.Router // an input source, so widgets draw as enabled
	gtx.Source = router.Source()
	rend(a).Frame(gtx)
	if err := w.Frame(&ops); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rectangle{Max: size})
	if err := w.Screenshot(img); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

// A controlled इनपुट shows the state's text, so the app can clear it.
func TestControlledInput(t *testing.T) {
	a := open(t, readExample(t, "किनमेल.ra"))
	frame(a)
	path, field := findKind(a.tree, kInput, "r")
	if field == nil {
		t.Fatal("no इनपुट")
	}
	onChange, _ := get(field, keyOn)
	ed := func() string { return rend(a).editors[path].Text() }

	a.handle(onChange, &api.String{Value: "चिनी"}) // as if the user typed चिनी
	frame(a)
	if ed() != "चिनी" {
		t.Fatalf("field shows %q, want चिनी", ed())
	}
	tap(t, a, "थप्नुहोस्") // adds the item and sets अवस्था.नयाँ = ""
	frame(a)
	if ed() != "" {
		t.Fatalf("after adding, field shows %q, want it empty", ed())
	}
	if got := strings.Join(texts(a.tree), " | "); !strings.Contains(got, "४. चिनी") {
		t.Fatalf("list: %s", got)
	}
}

// The headless API behind `ratna-rup check` and `shot`, used by agents.
func TestHeadlessCheck(t *testing.T) {
	freshStore()
	h, code := OpenHeadless(readExample(t, "किनमेल.ra"), "")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if err := h.Type("नयाँ सामान", "चिनी"); err != nil {
		t.Fatal(err)
	}
	if err := h.Tap("थप्नुहोस्"); err != nil {
		t.Fatal(err)
	}
	out := h.Outline()
	for _, want := range []string{`पाठ "४. चिनी"`, `इनपुट संकेत="नयाँ सामान" पाठ=""`, `पाठ "जम्मा ४ सामान"`} {
		if !strings.Contains(out, want) {
			t.Errorf("outline lacks %s:\n%s", want, out)
		}
	}
	if err := h.Tap("नभएको"); err == nil || !strings.Contains(err.Error(), `"थप्नुहोस्"`) {
		t.Errorf("a missing button should list the real ones, got %v", err)
	}
}

// Gio v0.10 draws a vowel sign's horizontal offset the wrong way round, so
// on क the े, ु, ं … sat to the right of the letter. third_party/gioui.org
// carries the fix (PATCHES.md). The sign above क must stay within क's width.
func TestDevanagariMarkPosition(t *testing.T) {
	right := func(text string) int {
		h, code := OpenHeadless(`रूप = "रूप" ल्याउ
काम दृश्य()
  रूप.पाठ("`+text+`", {आकार: १००})
सकियो
रूप.चलाउ("x", दृश्य)`, "")
		if code != 0 {
			t.Fatal("program failed")
		}
		h.Scale = 1
		img, err := h.Image()
		if err != nil {
			t.Skip(err) // no GPU
		}
		max := -1
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				if c := img.RGBAAt(x, y); c.R < 128 && x > max {
					max = x
				}
			}
		}
		return max
	}
	ka, ke := right("क"), right("के")
	if ke > ka+3 {
		t.Fatalf("े sticks out %d px right of क: Gio's mark-offset patch is missing", ke-ka)
	}
}
