// Package rup is रूप, a Flutter-like UI framework for रत्न.
//
// The idea is Flutter's: the screen is a function of the state.
//
//	रूप = "रूप" ल्याउ
//	अवस्था = {गन्ती: ०}
//	काम दृश्य()
//	  रूप.केन्द्र(रूप.ठाडो([
//	    रूप.पाठ(अवस्था.गन्ती, {आकार: ४८}),
//	    रूप.बटन("थप", काम() अवस्था.गन्ती += १ सकियो)
//	  ]))
//	सकियो
//	रूप.चलाउ("गन्ती", दृश्य)
//
// A widget function such as रूप.पाठ only returns a शब्दकोश that describes
// the widget (its किसिम, "kind", plus its values). The framework calls the
// app's view function to get the whole tree, draws it, and after every event
// handler (a tap, typed text) calls the view function again and redraws.
//
// Drawing is done by Gio (gioui.org), which, like Flutter's engine, paints
// every pixel itself. So the same app runs in a window on a computer and as
// an Android app.
package rup

import (
	"fmt"
	"image/color"
	"strings"

	"ratna/api"
)

// Module is the name programs import: "रूप" ल्याउ.
const Module = "रूप"

// Kinds of widget node. A node is a शब्दकोश with किसिम set to one of these.
const (
	kText    = "पाठ"
	kButton  = "बटन"
	kInput   = "इनपुट"
	kColumn  = "ठाडो"
	kRow     = "तेर्सो"
	kCenter  = "केन्द्र"
	kSpace   = "ठाउँ"
	kPad     = "किनारा"
	kScroll  = "स्क्रोल"
	kBox     = "बाकस"
	kExpand  = "फैलिने"
	kCheck   = "छनोट"
	kBar     = "प्रगति"
	kIcon    = "प्रतीक"
	kTabs    = "ट्याबहरू"
	kSlider  = "स्लाइडर"
	kLayer   = "थुप्रो"
	keyKind  = "किसिम"
	keyValue = "मान"
	keyStyle = "शैली"
	keyOn    = "काम"
	keyKids  = "भित्र"
	keySize  = "नाप"
	keyText  = "पाठ" // a controlled इनपुट's text
)

// Register adds the रूप module and the platform modules (भण्डार, जाल,
// आवाज). Call it once before running a program.
func Register() {
	registerStore()
	registerNet()
	registerStream()
	registerAudio()
	registerMic()
	registerTime()
	registerPhoto()
	registerCamera()
	add := func(name string, fn api.Function) { api.RegisterNative(Module, name, fn) }

	// पाठ(मान) or पाठ(मान, शैली): text. शैली keys: आकार, रङ, मोटो.
	add(kText, func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, kText, args, 1, 2); err != nil {
			return err
		}
		n := node(kText)
		set(n, keyValue, &api.String{Value: api.Display(args[0])})
		if len(args) == 2 {
			if err := wantHash(line, kText, args[1]); err != nil {
				return err
			}
			set(n, keyStyle, args[1])
		}
		return n
	})

	// बटन(लेबल, काम) or बटन(लेबल, काम, शैली): a button; काम runs when it
	// is tapped. शैली:
	//   किसिम  "मुख्य" (filled, the default), "हल्का" (text only, quiet),
	//          "सूची" (a menu row: icon in a light circle, then the label),
	//          "गोलो" (a round button showing only its प्रतीक; लेबल is
	//          its description, used by ratna-rup --tap)
	//   प्रतीक  an icon name (see प्रतीक)
	//   पूरा   सही: full width
	//   केवल_प्रतीक  सही (with हल्का and प्रतीक): show only the icon
	//   नाप    the round button's size in dp (default ८०)
	//   घुम्दै  सही: the round button shows a spinner (work in progress)
	//   घेरा   ०…१: rings around a round button that grow with the value
	//          (for example माइक.स्तर())
	add(kButton, func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, kButton, args, 2, 3); err != nil {
			return err
		}
		if err := wantFunc(line, kButton, args[1]); err != nil {
			return err
		}
		n := node(kButton)
		set(n, keyValue, &api.String{Value: api.Display(args[0])})
		set(n, keyOn, args[1])
		if len(args) == 3 {
			s, ok := args[2].(*api.Hash)
			if !ok {
				return api.NewError(line, "बटन को शैली शब्दकोश हुनुपर्छ, %s होइन", args[2].Type())
			}
			if err := checkIconStyle(line, s); err != nil {
				return err
			}
			if v, ok := get(s, "किसिम"); ok {
				switch api.Display(v) {
				case "मुख्य", "हल्का", "गोलो", "सूची":
				default:
					return api.NewError(line, "बटन को किसिम \"मुख्य\", \"हल्का\", \"गोलो\" वा \"सूची\" हुनुपर्छ, %q होइन", api.Display(v))
				}
			}
			set(n, keyStyle, s)
		}
		return n
	})

	// ट्याबहरू(वस्तुहरू, छानिएको, काम): a bottom tab bar (Flutter's
	// NavigationBar). वस्तुहरू is a list of {नाम, प्रतीक}; छानिएको is the
	// index of the open tab (from ०); काम(क्रम) runs with the tapped index.
	// Put it last in a ठाडो whose content above is फैलिने.
	add(kTabs, func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, kTabs, args, 3, 3); err != nil {
			return err
		}
		items, ok := args[0].(*api.Array)
		if !ok || len(items.Elements) == 0 {
			return api.NewError(line, "ट्याबहरू लाई {नाम, प्रतीक} हरूको सूची चाहिन्छ")
		}
		for i, it := range items.Elements {
			h, ok := it.(*api.Hash)
			if !ok {
				return api.NewError(line, "ट्याबहरू को %s औं वस्तु {नाम, प्रतीक} हुनुपर्छ", api.Num(int64(i+1)))
			}
			if _, ok := get(h, "नाम"); !ok {
				return api.NewError(line, "ट्याबहरू को %s औं वस्तुमा नाम छैन", api.Num(int64(i+1)))
			}
			if err := checkIconStyle(line, h); err != nil {
				return err
			}
		}
		if _, ok := args[1].(*api.Integer); !ok {
			return api.NewError(line, "ट्याबहरू को दोस्रो मान छानिएको ट्याबको क्रम (संख्या) हुनुपर्छ")
		}
		if err := wantFunc(line, kTabs, args[2]); err != nil {
			return err
		}
		n := node(kTabs)
		set(n, "वस्तुहरू", items)
		set(n, keyText, args[1])
		set(n, keyOn, args[2])
		return n
	})

	// स्लाइडर(मान, न्यून, अधिक, काम) or …(…, शैली): a slider from न्यून to
	// अधिक showing मान (Flutter's Slider); काम(नयाँ_मान) runs while it is
	// dragged. Controlled: keep the value in the state. शैली {पाइला: ०.१}
	// rounds to steps (whole steps give whole numbers).
	add(kSlider, func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, kSlider, args, 4, 5); err != nil {
			return err
		}
		for i := 0; i < 3; i++ {
			if _, ok := number(args[i]); !ok {
				return api.NewError(line, "स्लाइडर को मान, न्यून र अधिक संख्या हुनुपर्छ, %s होइन", args[i].Type())
			}
		}
		lo, _ := number(args[1])
		hi, _ := number(args[2])
		if hi <= lo {
			return api.NewError(line, "स्लाइडर को अधिक न्यूनभन्दा ठूलो हुनुपर्छ")
		}
		if err := wantFunc(line, kSlider, args[3]); err != nil {
			return err
		}
		n := node(kSlider)
		set(n, keySize, args[0])
		set(n, "न्यून", args[1])
		set(n, "अधिक", args[2])
		set(n, keyOn, args[3])
		if len(args) == 5 {
			if err := wantHash(line, kSlider, args[4]); err != nil {
				return err
			}
			set(n, keyStyle, args[4])
		}
		return n
	})

	// थुप्रो(आधार, माथि, शैली): माथि floats over आधार (Flutter's Stack),
	// placed by शैली मिलान ("तल_बायाँ" default, "तल_दायाँ", "माथि_बायाँ",
	// "बीच"). माथि may be खाली (nothing floats). With शैली बाहिर_थिच: काम,
	// a tap anywhere outside माथि calls काम (close a menu).
	add(kLayer, func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, kLayer, args, 2, 3); err != nil {
			return err
		}
		if err := wantNode(line, kLayer, args[0]); err != nil {
			return err
		}
		if args[1] != api.Nil {
			if err := wantNode(line, kLayer, args[1]); err != nil {
				return err
			}
		}
		n := node(kLayer)
		set(n, keyKids, &api.Array{Elements: []api.Object{args[0], args[1]}})
		if len(args) == 3 {
			if err := wantHash(line, kLayer, args[2]); err != nil {
				return err
			}
			set(n, keyStyle, args[2])
		}
		return n
	})

	// प्रतीक(नाम) or प्रतीक(नाम, शैली): an icon. शैली: रङ, नाप (dp, default २४).
	add(kIcon, func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, kIcon, args, 1, 2); err != nil {
			return err
		}
		name := api.Display(args[0])
		if _, ok := iconData[name]; !ok {
			return api.NewError(line, "%q नामको प्रतीक छैन। भएका: %s", name, strings.Join(iconNames, ", "))
		}
		n := node(kIcon)
		set(n, keyValue, &api.String{Value: name})
		if len(args) == 2 {
			if err := wantHash(line, kIcon, args[1]); err != nil {
				return err
			}
			set(n, keyStyle, args[1])
		}
		return n
	})

	// इनपुट(संकेत, काम) or इनपुट(संकेत, काम, पाठ): a text field. संकेत is
	// the grey hint shown while it is empty; काम(पाठ) runs with the whole
	// text after every change.
	//
	// With the third value the field is "controlled", like React's inputs
	// and Flutter's TextEditingController: it always shows पाठ. Keep पाठ in
	// the state, set it in काम, and set it to "" to clear the field.
	//
	// A fourth value is a शैली: {गोप्य: सही} hides the text (passwords,
	// API keys), {धेरै_लाइन: सही} allows several lines.
	add(kInput, func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, kInput, args, 2, 4); err != nil {
			return err
		}
		if err := wantFunc(line, kInput, args[1]); err != nil {
			return err
		}
		n := node(kInput)
		set(n, keyValue, &api.String{Value: api.Display(args[0])})
		set(n, keyOn, args[1])
		if len(args) >= 3 {
			set(n, keyText, &api.String{Value: api.Display(args[2])})
		}
		if len(args) == 4 {
			if err := wantHash(line, kInput, args[3]); err != nil {
				return err
			}
			set(n, keyStyle, args[3])
		}
		return n
	})

	// ठाडो([...]) stacks children top to bottom, तेर्सो([...]) left to right.
	// स्क्रोल([...]) is ठाडो that scrolls when it is too long; with
	// {अन्त्यमा: सही} it starts at the end and follows new items (chat). An optional
	// शैली {मिलान: "सुरु" | "बीच" | "अन्त्य"} lines the children up across
	// (ठाडो: left/centre/right, default left; तेर्सो: top/middle/bottom,
	// default middle).
	for _, kind := range []string{kColumn, kRow, kScroll} {
		kind := kind
		add(kind, func(c api.Caller, line int, args ...api.Object) api.Object {
			if err := arity(line, kind, args, 1, 2); err != nil {
				return err
			}
			list, ok := args[0].(*api.Array)
			n := node(kind)
			if len(args) == 2 { // शैली: {मिलान: "सुरु" | "बीच" | "अन्त्य"}
				if err := wantHash(line, kind, args[1]); err != nil {
					return err
				}
				set(n, keyStyle, args[1])
			}
			if !ok {
				return api.NewError(line, "%s लाई विजेटहरूको सूची चाहिन्छ, %s होइन", kind, args[0].Type())
			}
			for i, kid := range list.Elements {
				if !isNode(kid) {
					return api.NewError(line, "%s को %s औं मान विजेट होइन (%s)", kind, api.Num(int64(i+1)), kid.Type())
				}
			}
			set(n, keyKids, list)
			return n
		})
	}

	// केन्द्र(विजेट) centres its child; फैलिने(विजेट) inside ठाडो/तेर्सो
	// takes all the space that is left.
	for _, kind := range []string{kCenter, kExpand} {
		kind := kind
		add(kind, func(c api.Caller, line int, args ...api.Object) api.Object {
			if err := arity(line, kind, args, 1, 1); err != nil {
				return err
			}
			if err := wantNode(line, kind, args[0]); err != nil {
				return err
			}
			n := node(kind)
			set(n, keyKids, args[0])
			return n
		})
	}

	// ठाउँ(नाप): empty space, नाप dp wide and tall.
	add(kSpace, func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, kSpace, args, 1, 1); err != nil {
			return err
		}
		if _, ok := number(args[0]); !ok {
			return api.NewError(line, "ठाउँ लाई संख्या चाहिन्छ, %s होइन", args[0].Type())
		}
		n := node(kSpace)
		set(n, keySize, args[0])
		return n
	})

	// किनारा(नाप, विजेट): space of नाप dp on every side of the child.
	add(kPad, func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, kPad, args, 2, 2); err != nil {
			return err
		}
		if _, ok := number(args[0]); !ok {
			return api.NewError(line, "किनारा को पहिलो मान संख्या हुनुपर्छ, %s होइन", args[0].Type())
		}
		if err := wantNode(line, kPad, args[1]); err != nil {
			return err
		}
		n := node(kPad)
		set(n, keySize, args[0])
		set(n, keyKids, args[1])
		return n
	})

	// बाकस(शैली, विजेट): a coloured box around the child. शैली keys:
	// पृष्ठभूमि (colour), भित्र (padding), गोलाइ (corner radius).
	add(kBox, func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, kBox, args, 2, 2); err != nil {
			return err
		}
		if err := wantHash(line, kBox, args[0]); err != nil {
			return err
		}
		if err := wantNode(line, kBox, args[1]); err != nil {
			return err
		}
		n := node(kBox)
		set(n, keyStyle, args[0])
		set(n, keyKids, args[1])
		return n
	})

	// छनोट(लेबल, मान, काम): a check box (Flutter's CheckboxListTile). It
	// shows मान (सही/गलत) and calls काम(नयाँ_मान) when tapped; keep the
	// value in the state, like a controlled इनपुट.
	//
	// A fourth value {किसिम: "एक"} gives a radio look, for picking one of
	// many: tapping it always calls काम(सही).
	add(kCheck, func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, kCheck, args, 3, 4); err != nil {
			return err
		}
		if _, ok := args[1].(*api.Boolean); !ok {
			return api.NewError(line, "छनोट को दोस्रो मान सही वा गलत हुनुपर्छ, %s होइन", args[1].Type())
		}
		if err := wantFunc(line, kCheck, args[2]); err != nil {
			return err
		}
		n := node(kCheck)
		set(n, keyValue, &api.String{Value: api.Display(args[0])})
		set(n, keyText, args[1])
		set(n, keyOn, args[2])
		if len(args) == 4 {
			if err := wantHash(line, kCheck, args[3]); err != nil {
				return err
			}
			set(n, keyStyle, args[3])
		}
		return n
	})

	// प्रगति(मान) or प्रगति(मान, शैली): a horizontal bar filled to मान
	// (०.० … १.०), like Flutter's LinearProgressIndicator. Good for progress
	// and live meters (माइक.स्तर()). शैली: रङ (colour), उचाइ (height, dp).
	add(kBar, func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, kBar, args, 1, 2); err != nil {
			return err
		}
		if _, ok := number(args[0]); !ok {
			return api.NewError(line, "प्रगति लाई ० देखि १ सम्मको संख्या चाहिन्छ, %s होइन", args[0].Type())
		}
		n := node(kBar)
		set(n, keySize, args[0])
		if len(args) == 2 {
			if err := wantHash(line, kBar, args[1]); err != nil {
				return err
			}
			set(n, keyStyle, args[1])
		}
		return n
	})

	// चलाउ(शीर्षक, दृश्य) or चलाउ(शीर्षक, दृश्य, शैली): open the app.
	// दृश्य is a function with no arguments that returns the widget tree.
	// शैली sets the whole app's colours: रङ (accent: filled buttons,
	// selection, progress), पृष्ठभूमि (background, also the phone's system
	// bars), पाठ (text). चलाउ returns when the window is closed.
	add("चलाउ", func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, "चलाउ", args, 2, 3); err != nil {
			return err
		}
		if err := wantFunc(line, "चलाउ", args[1]); err != nil {
			return err
		}
		a := newApp(c, line, api.Display(args[0]), args[1])
		if len(args) == 3 {
			s, ok := args[2].(*api.Hash)
			if !ok {
				return api.NewError(line, "चलाउ को शैली शब्दकोश हुनुपर्छ, %s होइन", args[2].Type())
			}
			if err := a.setTheme(line, s); err != nil {
				return err
			}
		}
		if a.rebuild(); a.err != nil { // a broken view: stop before opening a window
			return a.err
		}
		setCurrent(a) // जाल posts its answers to this app
		if err := RunApp(a); err != nil {
			return api.NewError(line, "रूप: झ्याल खोल्न सकिएन: %s", err)
		}
		return api.Nil
	})
}

// setTheme reads चलाउ's शैली.
func (a *App) setTheme(line int, s *api.Hash) *api.Error {
	for key, dst := range map[string]*color.NRGBA{"रङ": &a.theme.accent, "पृष्ठभूमि": &a.theme.bg, "पाठ": &a.theme.ink} {
		v, ok := get(s, key)
		if !ok {
			continue
		}
		c, ok := parseColor(api.Display(v))
		if !ok {
			return api.NewError(line, "चलाउ को %s रङ बुझिएन: %q (\"#rrggbb\" वा रङको नाम)", key, api.Display(v))
		}
		*dst = c
		if key == "रङ" {
			a.theme.hasAccent = true
		}
	}
	return nil
}

// checkIconStyle rejects an unknown प्रतीक name in a शैली.
func checkIconStyle(line int, s *api.Hash) *api.Error {
	if v, ok := get(s, "प्रतीक"); ok {
		if _, ok := iconData[api.Display(v)]; !ok {
			return api.NewError(line, "%q नामको प्रतीक छैन। भएका: %s", api.Display(v), strings.Join(iconNames, ", "))
		}
	}
	return nil
}

// --- helpers ---------------------------------------------------------------

func node(kind string) *api.Hash {
	n := api.NewHash()
	set(n, keyKind, &api.String{Value: kind})
	return n
}

func set(h *api.Hash, key string, v api.Object) { h.Set(&api.String{Value: key}, v) }

func get(h *api.Hash, key string) (api.Object, bool) {
	return h.Get(&api.String{Value: key})
}

func kindOf(o api.Object) string {
	h, ok := o.(*api.Hash)
	if !ok {
		return ""
	}
	k, ok := get(h, keyKind)
	if !ok {
		return ""
	}
	return api.Display(k)
}

func isNode(o api.Object) bool {
	switch kindOf(o) {
	case kText, kButton, kInput, kColumn, kRow, kCenter, kSpace, kPad, kScroll, kBox, kExpand, kCheck, kBar, kIcon, kTabs, kSlider, kLayer:
		return true
	}
	return false
}

func number(o api.Object) (float32, bool) {
	switch v := o.(type) {
	case *api.Integer:
		return float32(v.Value), true
	case *api.Float:
		return float32(v.Value), true
	}
	return 0, false
}

func arity(line int, name string, args []api.Object, min, max int) *api.Error {
	if len(args) >= min && len(args) <= max {
		return nil
	}
	want := api.Num(int64(min))
	if max != min {
		want = fmt.Sprintf("%s वा %s", api.Num(int64(min)), api.Num(int64(max)))
	}
	return api.NewError(line, "%s लाई %s मान चाहिन्छ, %s दिइयो", name, want, api.Num(int64(len(args))))
}

func wantFunc(line int, name string, o api.Object) *api.Error {
	if api.IsCallable(o) {
		return nil
	}
	return api.NewError(line, "%s लाई काम चाहिन्छ, %s होइन", name, o.Type())
}

func wantHash(line int, name string, o api.Object) *api.Error {
	if _, ok := o.(*api.Hash); ok {
		return nil
	}
	return api.NewError(line, "%s को शैली शब्दकोश हुनुपर्छ, %s होइन", name, o.Type())
}

func wantNode(line int, name string, o api.Object) *api.Error {
	if isNode(o) {
		return nil
	}
	return api.NewError(line, "%s लाई विजेट चाहिन्छ, %s होइन", name, strings.TrimSpace(o.Type()))
}
