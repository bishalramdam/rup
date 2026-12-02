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
	keyKind  = "किसिम"
	keyValue = "मान"
	keyStyle = "शैली"
	keyOn    = "काम"
	keyKids  = "भित्र"
	keySize  = "नाप"
	keyText  = "पाठ" // a controlled इनपुट's text
)

// Register adds the रूप module and the platform modules (भण्डार …).
// Call it once before running a program.
func Register() {
	registerStore()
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

	// बटन(लेबल, काम): a button; काम runs when it is tapped.
	add(kButton, func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, kButton, args, 2, 2); err != nil {
			return err
		}
		if err := wantFunc(line, kButton, args[1]); err != nil {
			return err
		}
		n := node(kButton)
		set(n, keyValue, &api.String{Value: api.Display(args[0])})
		set(n, keyOn, args[1])
		return n
	})

	// इनपुट(संकेत, काम) or इनपुट(संकेत, काम, पाठ): a text field. संकेत is
	// the grey hint shown while it is empty; काम(पाठ) runs with the whole
	// text after every change.
	//
	// With the third value the field is "controlled", like React's inputs
	// and Flutter's TextEditingController: it always shows पाठ. Keep पाठ in
	// the state, set it in काम, and set it to "" to clear the field.
	add(kInput, func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, kInput, args, 2, 3); err != nil {
			return err
		}
		if err := wantFunc(line, kInput, args[1]); err != nil {
			return err
		}
		n := node(kInput)
		set(n, keyValue, &api.String{Value: api.Display(args[0])})
		set(n, keyOn, args[1])
		if len(args) == 3 {
			set(n, keyText, &api.String{Value: api.Display(args[2])})
		}
		return n
	})

	// ठाडो([...]) stacks children top to bottom, तेर्सो([...]) left to right.
	// स्क्रोल([...]) is ठाडो that scrolls when it is too long. An optional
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

	// चलाउ(शीर्षक, दृश्य): open the app. दृश्य is a function with no
	// arguments that returns the widget tree. चलाउ returns when the window
	// is closed.
	add("चलाउ", func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, "चलाउ", args, 2, 2); err != nil {
			return err
		}
		if err := wantFunc(line, "चलाउ", args[1]); err != nil {
			return err
		}
		a := newApp(c, line, api.Display(args[0]), args[1])
		if a.rebuild(); a.err != nil { // a broken view: stop before opening a window
			return a.err
		}
		if err := RunApp(a); err != nil {
			return api.NewError(line, "रूप: झ्याल खोल्न सकिएन: %s", err)
		}
		return api.Nil
	})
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
	case kText, kButton, kInput, kColumn, kRow, kCenter, kSpace, kPad, kScroll, kBox, kExpand:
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
