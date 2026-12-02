package rup

// The real photo picker: gioui.org/x/explorer, which brings its own Java
// for Android's picker (an Activity result that GioActivity doesn't pass
// on), and native file dialogs on computers.

import (
	"errors"
	"io"

	"gioui.org/app"
	"gioui.org/io/event"
	"gioui.org/x/explorer"
)

type photoPicker struct{ ex *explorer.Explorer }

// newPhotoPicker connects a picker to a window and makes it the one
// तस्बिर.छान uses.
func newPhotoPicker(w *app.Window) *photoPicker {
	p := &photoPicker{ex: explorer.NewExplorer(w)}
	pickImage = func() (io.ReadCloser, error) {
		return p.ex.ChooseFile("jpg", "jpeg", "png", "webp")
	}
	pickAny = func() (io.ReadCloser, error) { return p.ex.ChooseFile() }
	return p
}

// listen gives the picker every window event (it needs Android's View).
func (p *photoPicker) listen(e event.Event) { p.ex.ListenEvents(e) }

func isCancel(err error) bool { return errors.Is(err, explorer.ErrUserDecline) }
