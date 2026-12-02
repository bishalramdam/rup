package rup

import (
	"image/color"
	"sync"

	"ratna/api"
)

// This file is the renderer-independent core of a running app. It must not
// import any renderer (Gio today, native Android widgets later): see rule 1
// in docs/ARCHITECTURE.md. TestCoreHasNoRenderer checks it.

// RunApp shows an App with a renderer and returns when it is closed. The
// default is the Gio window (window.go). Tests replace it.
var RunApp = runWindow

// App is one running रूप program: the view function, the tree it last
// built, and the queue of work posted from other threads.
//
// A renderer drives it like this, always on the रत्न goroutine:
//
//	a.runPosted()     work posted from other threads (rule 2)
//	a.settle()        rebuild the tree if something changed
//	draw a.tree       calling a.handle(…) for taps and typing
//	a.settle()        and draw again if a handler changed the state
type App struct {
	c     api.Caller
	line  int
	Title string
	view  api.Object
	tree  *api.Hash
	err   *api.Error // shown on screen in red, like Flutter's error screen
	dirty bool       // an event handler ran: build the tree again

	theme appTheme // from चलाउ's शैली; the renderer reads it

	mu    sync.Mutex
	queue []func()
	wake  func() // set by the renderer: makes it call runPosted soon
}

// appTheme holds the app-wide colours from चलाउ(शीर्षक, दृश्य, शैली).
type appTheme struct {
	accent, bg, ink color.NRGBA
	hasAccent       bool
}

func newApp(c api.Caller, line int, title string, view api.Object) *App {
	return &App{c: c, line: line, Title: title, view: view}
}

// rebuild calls the view function and keeps the tree it returns.
func (a *App) rebuild() {
	a.dirty = false
	r := a.c.Call(a.line, a.view, nil)
	if e, ok := r.(*api.Error); ok {
		a.err = e
		return
	}
	n, ok := r.(*api.Hash)
	if !ok || !isNode(n) {
		a.err = api.NewError(a.line, "दृश्य काम ले विजेट फर्काउनुपर्छ, %s होइन", r.Type())
		return
	}
	a.tree, a.err = n, nil
}

// handle runs an event handler, then marks the tree for rebuilding. Only
// on the रत्न goroutine.
func (a *App) handle(fn api.Object, args ...api.Object) {
	if e, ok := a.c.Call(a.line, fn, args).(*api.Error); ok {
		a.err = e
	}
	a.dirty = true
}

// settle rebuilds the tree after handlers ran. It reports whether anything
// changed, so the renderer should draw again. After a handler failed, the
// error stays on screen and the tree is not rebuilt.
func (a *App) settle() bool {
	if !a.dirty {
		return false
	}
	if a.err == nil {
		a.rebuild()
	} else {
		a.dirty = false
	}
	return true
}

// Post asks for fn to run on the रत्न goroutine. It is safe to call from
// any goroutine or thread: a Java callback, a timer, a network reply. This
// is the only way such events may reach रत्न code (rule 2), because the
// engines are not thread-safe. fn usually calls a.handle(…).
func (a *App) Post(fn func()) {
	a.mu.Lock()
	a.queue = append(a.queue, fn)
	wake := a.wake
	a.mu.Unlock()
	if wake != nil {
		wake()
	}
}

// setWake tells Post how to wake the renderer.
func (a *App) setWake(f func()) {
	a.mu.Lock()
	a.wake = f
	a.mu.Unlock()
}

// runPosted runs the work posted so far. Only on the रत्न goroutine.
func (a *App) runPosted() {
	a.mu.Lock()
	q := a.queue
	a.queue = nil
	a.mu.Unlock()
	for _, f := range q {
		f()
	}
}
