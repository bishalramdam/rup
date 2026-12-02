package rup

import (
	"sort"

	"golang.org/x/exp/shiny/materialdesign/icons"
)

// Icons by their Nepali names, for बटन's प्रतीक and the प्रतीक widget.
// Material Design icons (Apache 2.0), drawn as vectors by Gio.
var iconData = map[string][]byte{
	"चलाउ":      icons.AVPlayArrow,           // play
	"बन्द":      icons.AVStop,                // stop
	"फेरि":      icons.AVReplay,              // replay
	"माइक":      icons.AVMic,                 // microphone
	"कुञ्जी":    icons.CommunicationVPNKey,   // key
	"मेटाउ":     icons.ActionDelete,          // delete
	"पछाडि":     icons.NavigationArrowBack,   // back
	"थप":        icons.ContentAdd,            // add
	"ठीक":       icons.ActionDone,            // done
	"आवाज":      icons.AVVolumeUp,            // sound
	"किताब":     icons.ActionBook,            // book (stories)
	"बोली":      icons.ActionRecordVoiceOver, // speaking person
	"फेरि_बनाउ": icons.ActionAutorenew,       // make again
	"पठाउ":      icons.ContentSend,           // send
	"तस्बिर":    icons.ImagePhoto,            // photo
	"हटाउ":      icons.NavigationClose,       // remove (close)
	"कुराकानी":  icons.CommunicationChat,     // chat
	"सेटिङ":     icons.ImageTune,             // settings (sliders)
	"इतिहास":    icons.ActionHistory,         // past conversations
	"नयाँ":      icons.ContentCreate,         // new (a pencil)
	"क्यामेरा":  icons.ImagePhotoCamera,      // camera
	"फाइल":      icons.EditorAttachFile,      // file (paper clip)
	"तस्बिरहरू": icons.ImagePhotoLibrary,     // photo library
	"छानिएको":   icons.ToggleRadioButtonChecked,
	"नछानिएको":  icons.ToggleRadioButtonUnchecked,
}

// iconNames lists the names, sorted, for error messages.
var iconNames = func() []string {
	var out []string
	for n := range iconData {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}()
