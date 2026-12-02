package rup

import (
	"sync"

	"gioui.org/widget"
)

// Drawing icons is the renderer's job; their names live in icon_names.go
// so the core (rup.go) can check them without importing Gio.

var (
	iconMu    sync.Mutex
	iconCache = map[string]*widget.Icon{}
)

// iconByName returns the icon with this Nepali name.
func iconByName(name string) (*widget.Icon, bool) {
	iconMu.Lock()
	defer iconMu.Unlock()
	if ic, ok := iconCache[name]; ok {
		return ic, true
	}
	data, ok := iconData[name]
	if !ok {
		return nil, false
	}
	ic, err := widget.NewIcon(data)
	if err != nil {
		return nil, false
	}
	iconCache[name] = ic
	return ic, true
}
