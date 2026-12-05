// ratna-rup runs a रत्न program that uses the रूप UI framework.
//
//	ratna-rup app.ra                          open it in a window on this computer
//	ratna-rup check app.ra [actions…]         run it without a window; print the widget tree
//	ratna-rup shot  app.ra out.png [actions…] the same, then draw the screen to a PNG
//
// Actions run in order, like a user would:
//
//	--tap "बटनको लेबल"          press the first button with exactly this label
//	--type "संकेत=पाठ"          type पाठ into the इनपुट whose hint is exactly
//	                            संकेत (split at the first "=")
//
// check and shot are for coding agents and scripts: they need no screen and
// exit with 1 if the program fails, an action fails, or the app shows its
// red error screen. भण्डार data goes to a fresh temporary folder, or to
// --store DIR: two runs with the same DIR are like closing and reopening.
// --mic FILE makes माइक "record" FILE, since there is no microphone.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"rup"
)

const usage = `प्रयोग:
  ratna-rup app.ra                          झ्यालमा खोल्ने
  ratna-rup check app.ra [कार्यहरू…]         झ्याल बिना चलाउने; विजेट-रूख देखाउने
  ratna-rup shot  app.ra out.png [कार्यहरू…] त्यसपछि स्क्रिन PNG मा
  ratna-rup -version                        संस्करण देखाउने
कार्यहरू (क्रमैसँग): --tap "लेबल"   --type "संकेत=पाठ"
भण्डार: --store DIR  (उही DIR = एप बन्द गरेर फेरि खोलेजस्तै)
माइक:   --mic FILE   (माइकले यो फाइल रेकर्ड गरेजस्तै)
तस्बिर: --image FILE (तस्बिर छान्दा यो फाइल छानेजस्तै)`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail(2, usage)
	}
	switch args[0] {
	case "check":
		if len(args) < 2 {
			fail(2, usage)
		}
		os.Exit(headless(args[1], "", args[2:]))
	case "shot":
		if len(args) < 3 {
			fail(2, usage)
		}
		os.Exit(headless(args[1], args[2], args[3:]))
	case "-h", "--help", "help":
		fmt.Println(usage)
		return
	case "-version", "--version", "version":
		fmt.Println("रूप v" + rup.Version)
		return
	}
	if len(args) != 1 {
		fail(2, usage)
	}
	path := args[0]
	src := read(path)
	rup.AppName = strings.TrimSuffix(filepath.Base(path), ".ra") // its folder for भण्डार
	rup.Register()
	rup.Main(func() int { return rup.Run(src, filepath.Dir(path)) })
}

// headless runs the app without a window, applies the actions, prints the
// tree, and (if png is set) saves a screenshot.
func headless(path, png string, actions []string) int {
	src := read(path)
	var rest []string
	store := ""
	for i := 0; i < len(actions); i++ {
		if actions[i] == "--store" && i+1 < len(actions) {
			store = actions[i+1]
			i++
			continue
		}
		if actions[i] == "--image" && i+1 < len(actions) {
			rup.PhotoFile = actions[i+1]
			i++
			continue
		}
		if actions[i] == "--mic" && i+1 < len(actions) {
			rup.MicFile = actions[i+1]
			i++
			continue
		}
		rest = append(rest, actions[i])
	}
	actions = rest
	var err error
	if store != "" {
		err = rup.UseStoreDir(store)
	} else {
		err = rup.UseTempStore()
	}
	if err != nil {
		fail(1, "✗ "+err.Error())
	}
	rup.NetLog = func(s string) { fmt.Println("→ जाल: " + s) }
	rup.AudioLog = func(s string) { fmt.Println("→ आवाज: " + s) }
	rup.MicLog = func(s string) { fmt.Println("→ माइक: " + s) }
	rup.Register()
	h, code := rup.OpenHeadless(src, filepath.Dir(path))
	if code != 0 {
		return code
	}
	for i := 0; i < len(actions); i++ {
		if i+1 >= len(actions) {
			fail(2, "✗ "+actions[i]+" पछि मान चाहिन्छ\n"+usage)
		}
		flag, val := actions[i], actions[i+1]
		i++
		var err error
		switch flag {
		case "--tap":
			fmt.Printf("→ थिच्यो: %s\n", val)
			err = h.Tap(val)
		case "--type":
			hint, text, ok := strings.Cut(val, "=")
			if !ok {
				fail(2, `✗ --type लाई "संकेत=पाठ" चाहिन्छ`)
			}
			// echo the text only for a visible field that exists: a missing
			// field can't say whether it was meant to be hidden (a key)
			shown := fmt.Sprintf("%q", text)
			if h.Secret(hint) || !h.HasInput(hint) {
				shown = "•••• (देखाइएन)"
			}
			fmt.Printf("→ लेख्यो: %s ← %s\n", hint, shown)
			err = h.Type(hint, text)
		default:
			fail(2, "✗ थाहा नभएको कार्य: "+flag+"\n"+usage)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "✗ "+err.Error())
			return 1
		}
	}
	fmt.Print(h.Outline())
	if png != "" {
		if err := h.Screenshot(png); err != nil {
			fmt.Fprintln(os.Stderr, "✗ स्क्रिनसट: "+err.Error())
			return 1
		}
		fmt.Printf("✓ स्क्रिनसट: %s (४२०×७६० dp, २× स्केल)\n", png)
	}
	if h.Err() != "" {
		return 1
	}
	return 0
}

func read(path string) string {
	src, err := os.ReadFile(path)
	if err != nil {
		fail(1, "✗ फाइल खोल्न सकिएन: "+path)
	}
	return string(src)
}

func fail(code int, msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(code)
}
