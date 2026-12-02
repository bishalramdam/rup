package rup

import (
	"os"

	"gioui.org/app"
	"gioui.org/op"
	"gioui.org/unit"
)

// runWindow shows the app in a real window (a desktop window, or the whole
// screen on Android) with the Gio renderer, until it is closed.
//
// It runs on the goroutine that runs the रत्न program, so every call into
// रत्न code happens on that one goroutine (rule 2). Work from other threads
// arrives through App.Post, which wakes this loop with Invalidate. Gio needs
// the main goroutine for itself: see Main.
func runWindow(a *App) error {
	w := new(app.Window)
	w.Option(app.Title(a.Title), app.Size(unit.Dp(420), unit.Dp(760)))
	a.setWake(w.Invalidate) // Invalidate is safe from any goroutine
	defer a.setWake(nil)
	r := newGioRenderer(a)
	picker := newPhotoPicker(w) // तस्बिर.छान
	defer func() { pickImage, pickAny = nil, nil }()
	var ops op.Ops
	barsSet := false
	for {
		ev := w.Event()
		picker.listen(ev)
		switch e := ev.(type) {
		case app.DestroyEvent:
			return e.Err
		default:
			platformViewEvent(e) // Android: keep the View for JNI features (माइक)
		case app.FrameEvent:
			if !barsSet {
				// Android: system bars in the app's background colour. Gio
				// passes the colour's brightness on, so Android draws dark
				// icons. This must wait for the first frame: when GioView
				// attaches to the window, Android applies its old-style UI
				// flags, which would undo an earlier request (white icons on
				// white, found on a real phone). Computers ignore it.
				bg := white
				if a.theme.bg.A != 0 {
					bg = a.theme.bg
				}
				w.Option(app.StatusColor(bg), app.NavigationColor(bg))
				barsSet = true
			}
			gtx := app.NewContext(&ops, e)
			r.Frame(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

// Main runs a रत्न program that may open a रूप window. run executes the
// program and returns the process exit code. Gio must own the main
// goroutine (macOS and Android require it), so the program runs on another
// one, and the process exits when it finishes.
func Main(run func() int) {
	go func() { os.Exit(run()) }()
	app.Main()
}
