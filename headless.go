package rup

// Running an app without a window: for coding agents (which can't look at a
// window but can read text and images) and for tests. Used by
// `ratna-rup check` and `ratna-rup shot`.

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"strconv"
	"strings"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"ratna/api"
)

// Headless is an app running without a window, at a phone-like size.
type Headless struct {
	App    *App
	r      *gioRenderer
	Size   image.Point // in dp
	Scale  float32     // pixels per dp in screenshots
	router input.Router
}

// OpenHeadless runs a program until it calls रूप.चलाउ, and returns the
// app without opening a window. The exit code is non-zero when the program
// failed or never called चलाउ; the error is already printed to stderr.
func OpenHeadless(src, dir string) (*Headless, int) {
	var got *App
	saved := RunApp
	RunApp = func(a *App) error { got = a; return nil }
	code := Run(src, dir)
	RunApp = saved
	if code != 0 {
		return nil, code
	}
	if got == nil {
		fmt.Fprintln(os.Stderr, "✗ प्रोग्रामले रूप.चलाउ(शीर्षक, दृश्य) बोलाएन: कुनै स्क्रिन छैन")
		return nil, 1
	}
	h := &Headless{App: got, r: newGioRenderer(got), Size: image.Pt(420, 760), Scale: 2}
	h.Frame()
	return h, 0
}

// UseTempStore keeps भण्डार data in a fresh temporary folder, so headless
// runs don't touch the app's real saved data.
func UseTempStore() error {
	dir, err := os.MkdirTemp("", "rup-store-")
	if err != nil {
		return err
	}
	return UseStoreDir(dir)
}

// UseStoreDir keeps भण्डार data in dir. Two runs with the same dir behave
// like closing the app and opening it again.
func UseStoreDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	storeDir = func() (string, error) { return dir, nil }
	theStore = &store{}
	return nil
}

func (h *Headless) context(ops *op.Ops, scale float32) layout.Context {
	size := image.Pt(int(float32(h.Size.X)*scale), int(float32(h.Size.Y)*scale))
	gtx := layout.Context{Ops: ops, Constraints: layout.Exact(size),
		Metric: unit.Metric{PxPerDp: scale, PxPerSp: scale}, Now: time.Now()}
	gtx.Source = h.router.Source() // an input source, so widgets draw as enabled
	return gtx
}

// Frame lays the app out once (running any handlers that are due), and
// repeats while the tree keeps changing.
func (h *Headless) Frame() {
	for i := 0; i < 5; i++ {
		var ops op.Ops
		if !h.r.Frame(h.context(&ops, 1)) {
			return
		}
	}
}

// Tap presses the button labelled label.
func (h *Headless) Tap(label string) error {
	path, ok := findButton(h.App.tree, label, "r")
	if !ok {
		return fmt.Errorf("बटन %q भेटिएन (भएका बटन: %s)", label, strings.Join(buttonLabels(h.App.tree), ", "))
	}
	h.Frame()
	h.r.clicks[path].Click()
	h.Frame()
	return nil
}

// Type replaces the text of the इनपुट whose hint is hint, as if the user
// typed text, and runs its handler.
func (h *Headless) Type(hint, text string) error {
	path, field := findInput(h.App.tree, hint, "r")
	if field == nil {
		return fmt.Errorf("संकेत %q भएको इनपुट भेटिएन", hint)
	}
	h.Frame()
	h.r.editors[path].SetText(text)
	if fn, ok := get(field, keyOn); ok {
		h.App.handle(fn, &api.String{Value: text})
	}
	h.Frame()
	return nil
}

// Image draws the app on the GPU, without a window.
func (h *Headless) Image() (*image.RGBA, error) {
	var ops op.Ops
	gtx := h.context(&ops, h.Scale)
	size := gtx.Constraints.Max
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		return nil, fmt.Errorf("GPU भेटिएन (headless): %w", err)
	}
	defer w.Release()
	h.r.Frame(gtx)
	if err := w.Frame(&ops); err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rectangle{Max: size})
	if err := w.Screenshot(img); err != nil {
		return nil, err
	}
	return img, nil
}

// Screenshot saves Image as a PNG file.
func (h *Headless) Screenshot(file string) error {
	img, err := h.Image()
	if err != nil {
		return err
	}
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// Err is the error shown on the app's red screen, or "".
func (h *Headless) Err() string {
	if h.App.err == nil {
		return ""
	}
	return h.App.err.Message
}

// Outline writes the current widget tree as indented text, one widget per
// line, so an agent can check the screen's structure without an image.
func (h *Headless) Outline() string {
	var b strings.Builder
	if h.App.err != nil {
		fmt.Fprintf(&b, "✗ रातो स्क्रिन: %s\n", h.App.err.Message)
		return b.String()
	}
	writeOutline(&b, h.App.tree, 0)
	return b.String()
}

func writeOutline(b *strings.Builder, n api.Object, depth int) {
	h, ok := n.(*api.Hash)
	if !ok {
		return
	}
	b.WriteString(strings.Repeat("  ", depth))
	kind := kindOf(h)
	b.WriteString(kind)
	switch kind {
	case kText, kButton:
		fmt.Fprintf(b, " %q", str(h, keyValue))
	case kInput:
		fmt.Fprintf(b, " संकेत=%q", str(h, keyValue))
		if v, ok := get(h, keyText); ok {
			fmt.Fprintf(b, " पाठ=%q", api.Display(v))
		}
	case kSpace, kPad:
		fmt.Fprintf(b, " %s", api.Display(mustGet(h, keySize)))
	}
	if s, ok := style(h); ok {
		b.WriteString(" " + s.Inspect())
	}
	b.WriteString("\n")
	if kids := children(h); kids != nil {
		for _, k := range kids {
			writeOutline(b, k, depth+1)
		}
	} else if k, ok := get(h, keyKids); ok {
		writeOutline(b, k, depth+1)
	}
}

func mustGet(h *api.Hash, key string) api.Object {
	v, _ := get(h, key)
	if v == nil {
		return api.Nil
	}
	return v
}

// --- finding widgets by position -------------------------------------------

// walk calls f for every widget with its path ("r/0/2" …), depth first.
func walk(n api.Object, path string, f func(path string, h *api.Hash) bool) bool {
	h, ok := n.(*api.Hash)
	if !ok {
		return false
	}
	if f(path, h) {
		return true
	}
	if kids := children(h); kids != nil {
		for i, k := range kids {
			if walk(k, path+"/"+strconv.Itoa(i), f) {
				return true
			}
		}
	} else if k, ok := get(h, keyKids); ok {
		return walk(k, path+"/0", f)
	}
	return false
}

func findButton(tree api.Object, label, root string) (string, bool) {
	var found string
	ok := walk(tree, root, func(p string, h *api.Hash) bool {
		if kindOf(h) == kButton && str(h, keyValue) == label {
			found = p
			return true
		}
		return false
	})
	return found, ok
}

func findKind(tree api.Object, kind, root string) (string, *api.Hash) {
	var path string
	var node *api.Hash
	walk(tree, root, func(p string, h *api.Hash) bool {
		if kindOf(h) == kind {
			path, node = p, h
			return true
		}
		return false
	})
	return path, node
}

func findInput(tree api.Object, hint, root string) (string, *api.Hash) {
	var path string
	var node *api.Hash
	walk(tree, root, func(p string, h *api.Hash) bool {
		if kindOf(h) == kInput && str(h, keyValue) == hint {
			path, node = p, h
			return true
		}
		return false
	})
	return path, node
}

func buttonLabels(tree api.Object) []string {
	var out []string
	walk(tree, "r", func(p string, h *api.Hash) bool {
		if kindOf(h) == kButton {
			out = append(out, strconv.Quote(str(h, keyValue)))
		}
		return false
	})
	return out
}
