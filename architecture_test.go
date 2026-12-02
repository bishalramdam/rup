package rup

// Tests for the rules in docs/ARCHITECTURE.md.

import (
	"go/parser"
	"go/token"
	"strings"
	"sync"
	"testing"

	"ratna/api"
)

// Rule 1: the app core and the widget functions know nothing about any
// renderer, so another renderer (real Android widgets, path D) can be added
// next to Gio without touching them.
func TestCoreHasNoRenderer(t *testing.T) {
	for _, file := range []string{"app.go", "rup.go"} {
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			if strings.Contains(imp.Path.Value, "gioui.org") {
				t.Errorf("%s imports %s: renderer code belongs in render_gio.go", file, imp.Path.Value)
			}
		}
	}
}

// Rule 1: the tree holds only रत्न values.
func TestTreeIsPlainRatnaValues(t *testing.T) {
	a := open(t, readExample(t, "किनमेल.ra"))
	var walk func(o api.Object)
	walk = func(o api.Object) {
		switch v := o.(type) {
		case *api.Hash:
			for _, k := range v.Order {
				walk(v.Pairs[k].Value)
			}
		case *api.Array:
			for _, e := range v.Elements {
				walk(e)
			}
		case *api.String, *api.Integer, *api.Float, *api.Boolean:
		default:
			if !api.IsCallable(o) && o != api.Nil {
				t.Errorf("the tree holds a %T", o)
			}
		}
	}
	walk(a.tree)
}

// Rule 2: work posted from other goroutines (Java callbacks, timers) runs
// on the रत्न goroutine, at the next frame. Run with -race.
func TestPostFromOtherGoroutines(t *testing.T) {
	a := open(t, readExample(t, "गन्ती.ra"))
	start := texts(a.tree)[1]
	path, _ := findButton(a.tree, "+ थप", "r")
	plus := buttonHandler(t, a, path)

	a.setWake(func() {})
	var posted sync.WaitGroup
	for i := 0; i < 5; i++ {
		posted.Add(1)
		go func() { // like a callback on Android's UI thread
			defer posted.Done()
			a.Post(func() { a.handle(plus) })
		}()
	}
	posted.Wait()
	if texts(a.tree)[1] != start {
		t.Fatal("posted work ran before the next frame, off the रत्न goroutine")
	}
	frame(a)
	if got := texts(a.tree)[1]; got != addNepali(start, 5) {
		t.Fatalf("after 5 posts: got %s, want %s", got, addNepali(start, 5))
	}
}

func buttonHandler(t *testing.T, a *App, path string) api.Object {
	t.Helper()
	n := a.tree
	for _, step := range strings.Split(path, "/")[1:] {
		if kids := children(n); kids != nil {
			i := 0
			for _, r := range step {
				i = i*10 + int(r-'0')
			}
			n = kids[i].(*api.Hash)
		} else {
			k, _ := get(n, keyKids)
			n = k.(*api.Hash)
		}
	}
	fn, ok := get(n, keyOn)
	if !ok {
		t.Fatal("no handler")
	}
	return fn
}

// addNepali adds n to a number written in Nepali digits.
func addNepali(s string, n int64) string {
	var v int64
	for _, r := range s {
		v = v*10 + int64(r-'०')
	}
	return api.Num(v + n)
}

// Rule 3: भण्डार keeps every kind of value, in order, across a restart.
func TestStoreSurvivesRestart(t *testing.T) {
	theStore = &store{}
	code := Run(`भण्डार = "भण्डार" ल्याउ
भण्डार.राख("मान", {नाम: "राम", अङ्क: [१, २.०, -३.५], ठीक: सही, केही: खाली})
भण्डार.राख("हटाउने", १)
भण्डार.हटाउ("हटाउने")`, "")
	if code != 0 {
		t.Fatal("saving failed")
	}

	theStore = &store{} // like a new process after Android killed the app
	var got []string
	api.RegisterNative("परीक्षण_भण्डार", "देखाउ", func(c api.Caller, line int, args ...api.Object) api.Object {
		for _, a := range args {
			got = append(got, a.Inspect())
		}
		return api.Nil
	})
	code = Run(`भण्डार = "भण्डार" ल्याउ
प = "परीक्षण_भण्डार" ल्याउ
प.देखाउ(भण्डार.पढ("मान"), भण्डार.पढ("हटाउने", "छैन"), भण्डार.पढ("कहिल्यै_नराखेको"))`, "")
	if code != 0 {
		t.Fatal("reading failed")
	}
	want := []string{
		`{"नाम": "राम", "अङ्क": [१, २.०, -३.५], "ठीक": सही, "केही": खाली}`,
		`"छैन"`,
		`खाली`,
	}
	if strings.Join(got, " | ") != strings.Join(want, " | ") {
		t.Fatalf("got  %s\nwant %s", strings.Join(got, " | "), strings.Join(want, " | "))
	}
}

func TestStoreRejectsFunctions(t *testing.T) {
	theStore = &store{}
	if Run(`भण्डार = "भण्डार" ल्याउ
भण्डार.राख("क", काम() १ सकियो)`, "") == 0 {
		t.Fatal("a function can't be saved: want an error")
	}
}
