package rup

import (
	_ "embed"
	"image"
	"image/color"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/font/opentype"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"ratna/api"
)

// Noto Sans Devanagari (SIL Open Font License, fonts/OFL.txt). It is built
// into every app, so Nepali text looks the same on every computer and phone.
//
//go:embed fonts/NotoSansDevanagari.ttf
var notoDevanagari []byte

// gioRenderer draws an App's tree with Gio: it paints every pixel itself,
// like Flutter. It is one renderer of the tree; a renderer that drives real
// Android widgets (path D, docs/ARCHITECTURE.md) could sit next to it.
//
// It keeps what must live longer than one tree: Gio's widget state (a
// button's press, a text field's text and cursor, a list's scroll).
//
// Like Flutter without keys, state belongs to a POSITION in the tree, a path
// such as "r/0/2" (root → first child → third child). If a rebuild moves a
// text field to another position, it gets the state of that position.
type gioRenderer struct {
	a       *App
	bg      color.NRGBA
	checks  map[string]*widget.Bool
	floats  map[string]*widget.Float
	th      *material.Theme
	clicks  map[string]*widget.Clickable
	editors map[string]*widget.Editor
	lists   map[string]*widget.List
}

func newGioRenderer(a *App) *gioRenderer {
	th := material.NewTheme()
	faces, err := opentype.ParseCollection(notoDevanagari)
	if err != nil {
		panic("रूप: Devanagari font: " + err.Error()) // the font is built in: a broken build
	}
	th.Face = faces[0].Font.Typeface
	th.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(append(faces, gofont.Collection()...)))
	th.TextSize = 18
	r := &gioRenderer{
		a:       a,
		checks:  map[string]*widget.Bool{},
		floats:  map[string]*widget.Float{},
		th:      th,
		clicks:  map[string]*widget.Clickable{},
		editors: map[string]*widget.Editor{},
		lists:   map[string]*widget.List{},
	}
	r.applyTheme()
	return r
}

// Frame draws one frame on the रत्न goroutine. It reports whether the
// tree changed, in which case it has already asked Gio to draw again.
func (r *gioRenderer) Frame(gtx layout.Context) bool {
	a := r.a
	a.runPosted() // events from other threads (rule 2)
	a.settle()
	paint.Fill(gtx.Ops, r.bg)
	if a.err != nil {
		r.drawError(gtx)
	} else {
		r.draw(gtx, a.tree, "r")
	}
	if a.settle() { // a tap or typing ran a handler while drawing
		gtx.Execute(op.InvalidateCmd{})
		return true
	}
	return false
}

func (r *gioRenderer) drawError(gtx layout.Context) {
	paint.Fill(gtx.Ops, color.NRGBA{R: 0xb0, G: 0x12, B: 0x1b, A: 0xff})
	l := material.Label(r.th, 16, "✗ "+r.a.err.Message)
	l.Color = white
	layout.UniformInset(24).Layout(gtx, l.Layout)
}

// draw lays out one node and its children.
func (r *gioRenderer) draw(gtx layout.Context, n api.Object, path string) layout.Dimensions {
	h, ok := n.(*api.Hash)
	if !ok {
		return layout.Dimensions{}
	}
	th := r.th
	switch kindOf(h) {
	case kText:
		l := material.Label(th, th.TextSize, str(h, keyValue))
		if s, ok := style(h); ok {
			if v, ok := get(s, "आकार"); ok {
				if f, ok := number(v); ok {
					l.TextSize = unit.Sp(f)
				}
			}
			if v, ok := get(s, "रङ"); ok {
				if c, ok := parseColor(api.Display(v)); ok {
					l.Color = c
				}
			}
			if v, ok := get(s, "मोटो"); ok {
				if b, ok := v.(*api.Boolean); ok && b.Value {
					l.Font.Weight = font.Bold
				}
			}
			if v, ok := get(s, "बीचमा"); ok {
				if b, ok := v.(*api.Boolean); ok && b.Value {
					l.Alignment = text.Middle
				}
			}
			if v, ok := get(s, "दायाँ"); ok && isTrue(v) {
				return alignEnd(gtx, l)
			}
		}
		return l.Layout(gtx)

	case kIcon:
		return r.drawIcon(gtx, h)

	case kTabs:
		return r.drawTabs(gtx, h, path)

	case kSlider:
		return r.drawSlider(gtx, h, path)

	case kLayer:
		return r.drawLayer(gtx, h, path)

	case kBar:
		v := num(h, keySize)
		if v < 0 {
			v = 0
		} else if v > 1 {
			v = 1
		}
		pb := material.ProgressBar(th, v)
		pb.Height, pb.Radius = 8, 4
		if s, ok := style(h); ok {
			if c, ok := get(s, "रङ"); ok {
				if col, ok := parseColor(api.Display(c)); ok {
					pb.Color = col
				}
			}
			if hv, ok := get(s, "उचाइ"); ok {
				if f, ok := number(hv); ok {
					pb.Height, pb.Radius = unit.Dp(f), unit.Dp(f/2)
				}
			}
		}
		gtx.Constraints.Min.X = gtx.Constraints.Max.X // full width
		return pb.Layout(gtx)

	case kCheck:
		if styleText(h, "किसिम") == "एक" {
			return r.drawRadio(gtx, h, path)
		}
		b := r.checks[path]
		if b == nil {
			b = new(widget.Bool)
			r.checks[path] = b
		}
		v, _ := get(h, keyText)
		b.Value = isTrue(v) // controlled: the tree decides
		if b.Update(gtx) {  // tapped: b.Value is now the new value
			if fn, ok := get(h, keyOn); ok {
				r.a.handle(fn, &api.Boolean{Value: b.Value})
			}
		}
		cb := material.CheckBox(th, b, str(h, keyValue))
		cb.IconColor = r.accent()
		cb.TextSize = 15
		return cb.Layout(gtx)

	case kButton:
		if _, ok := style(h); !ok { // the classic button, as before
			cl := r.clickable(path)
			if fn, ok := get(h, keyOn); ok {
				for cl.Clicked(gtx) {
					r.a.handle(fn)
				}
			}
			return material.Button(th, cl, str(h, keyValue)).Layout(gtx)
		}
		return r.drawButton(gtx, h, path)

	case kInput:
		ed := r.editors[path]
		if ed == nil {
			ed = &widget.Editor{SingleLine: true}
			r.editors[path] = ed
		}
		ed.SingleLine, ed.Mask = true, 0
		if s, ok := style(h); ok {
			if v, ok := get(s, "धेरै_लाइन"); ok && isTrue(v) {
				ed.SingleLine = false
			}
			if v, ok := get(s, "गोप्य"); ok && isTrue(v) {
				ed.Mask = '•'
			}
		}
		// A controlled field shows what the tree says. Only a real
		// difference is written back, so typing (and an IME's composing
		// text) is never disturbed: after a keystroke the handler stores
		// the same text, and the two already agree.
		if v, ok := get(h, keyText); ok {
			if want := api.Display(v); ed.Text() != want {
				ed.SetText(want)
				n := ed.Len()
				ed.SetCaret(n, n) // keep typing at the end
			}
		}
		if fn, ok := get(h, keyOn); ok {
			for {
				ev, ok := ed.Update(gtx)
				if !ok {
					break
				}
				if _, changed := ev.(widget.ChangeEvent); changed {
					r.a.handle(fn, &api.String{Value: ed.Text()})
				}
			}
		}
		e := material.Editor(th, ed, str(h, keyValue))
		if s, ok := style(h); ok {
			if v, ok := get(s, "आकार"); ok {
				if f, ok := number(v); ok {
					e.TextSize = unit.Sp(f)
				}
			}
			e.HintColor = mutedColor
			if styleTrue(h, "रेखा_बिना") { // inside another box (a chat bar): no frame of its own
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Inset{Top: 12, Bottom: 12, Left: 4, Right: 4}.Layout(gtx, e.Layout)
			}
			return r.field(gtx, ed, e) // styled fields: rounded, focus colour
		}
		gtx.Constraints.Min.X = gtx.Constraints.Max.X // a text field fills the width, like Flutter's TextField
		return outline(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X - gtx.Dp(20)
			return layout.UniformInset(10).Layout(gtx, e.Layout)
		})

	case kColumn, kRow:
		axis, align := layout.Vertical, layout.Start
		if kindOf(h) == kRow {
			axis, align = layout.Horizontal, layout.Middle
		}
		if s, ok := style(h); ok {
			if v, ok := get(s, "मिलान"); ok {
				switch api.Display(v) {
				case "सुरु":
					align = layout.Start
				case "बीच":
					align = layout.Middle
				case "अन्त्य":
					align = layout.End
				}
			}
		}
		kids := children(h)
		flex := make([]layout.FlexChild, len(kids))
		for i, kid := range kids {
			kid, p := kid, path+"/"+strconv.Itoa(i)
			w := func(gtx layout.Context) layout.Dimensions { return r.draw(gtx, kid, p) }
			if kindOf(kid) == kExpand {
				flex[i] = layout.Flexed(1, w)
			} else {
				flex[i] = layout.Rigid(w)
			}
		}
		return layout.Flex{Axis: axis, Alignment: align}.Layout(gtx, flex...)

	case kScroll:
		l := r.lists[path]
		if l == nil {
			l = &widget.List{List: layout.List{Axis: layout.Vertical}}
			r.lists[path] = l
		}
		// {अन्त्यमा: सही}: start at the end and stay there as items arrive
		// (chat). Scrolling up lets the user read back.
		l.List.ScrollToEnd = styleTrue(h, "अन्त्यमा")
		kids := children(h)
		ls := material.List(th, l)
		ls.AnchorStrategy = material.Overlay                        // the scrollbar floats over the rows, so they are full width
		ls.Indicator.MinorWidth, ls.Indicator.CornerRadius = 3, 1.5 // thin and faint: a hint, not a bar
		ls.Indicator.Color = color.NRGBA{R: 0x6B, G: 0x77, B: 0x85, A: 0x50}
		ls.Indicator.HoverColor = color.NRGBA{R: 0x6B, G: 0x77, B: 0x85, A: 0x90}
		ls.Track.Color = color.NRGBA{}
		return ls.Layout(gtx, len(kids), func(gtx layout.Context, i int) layout.Dimensions {
			return r.draw(gtx, kids[i], path+"/"+strconv.Itoa(i))
		})

	case kCenter:
		// Take the full width, so centring works inside a ठाडो too (whose
		// children may otherwise shrink to their own size).
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Center.Layout(gtx, r.child(h, path))

	case kExpand:
		return r.child(h, path)(gtx)

	case kSpace:
		d := unit.Dp(num(h, keySize))
		return layout.Spacer{Width: d, Height: d}.Layout(gtx)

	case kPad:
		return layout.UniformInset(unit.Dp(num(h, keySize))).Layout(gtx, r.child(h, path))

	case kBox:
		if styleText(h, "रेखा") != "" || styleText(h, "बायाँ_रेखा") != "" || styleNum(h, "चौडाइ", 0) > 0 {
			return r.drawBox(gtx, h, path)
		}
		bg, pad, radius := color.NRGBA{}, float32(0), float32(0)
		if s, ok := style(h); ok {
			if v, ok := get(s, "पृष्ठभूमि"); ok {
				bg, _ = parseColor(api.Display(v))
			}
			if v, ok := get(s, "भित्र"); ok {
				pad, _ = number(v)
			}
			if v, ok := get(s, "गोलाइ"); ok {
				radius, _ = number(v)
			}
		}
		return layout.Background{}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				size := gtx.Constraints.Min
				defer clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(unit.Dp(radius))).Push(gtx.Ops).Pop()
				paint.Fill(gtx.Ops, bg)
				return layout.Dimensions{Size: size}
			},
			func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(pad)).Layout(gtx, r.child(h, path))
			})
	}
	return layout.Dimensions{}
}

// child returns a widget that draws the node's only child.
func (r *gioRenderer) child(h *api.Hash, path string) layout.Widget {
	kid, _ := get(h, keyKids)
	return func(gtx layout.Context) layout.Dimensions { return r.draw(gtx, kid, path+"/0") }
}

// outline draws a thin grey rounded border around a text field.
func outline(gtx layout.Context, w layout.Widget) layout.Dimensions {
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			size := gtx.Constraints.Min
			r := image.Rectangle{Max: size}
			rr := gtx.Dp(6)
			paint.FillShape(gtx.Ops, color.NRGBA{A: 0x60},
				clip.Stroke{Path: clip.UniformRRect(r, rr).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
			return layout.Dimensions{Size: size}
		}),
		layout.Stacked(w),
	)
}

func isTrue(v api.Object) bool {
	b, ok := v.(*api.Boolean)
	return ok && b.Value
}

func children(h *api.Hash) []api.Object {
	if v, ok := get(h, keyKids); ok {
		if arr, ok := v.(*api.Array); ok {
			return arr.Elements
		}
	}
	return nil
}

func style(h *api.Hash) (*api.Hash, bool) {
	v, ok := get(h, keyStyle)
	if !ok {
		return nil, false
	}
	s, ok := v.(*api.Hash)
	return s, ok
}

func str(h *api.Hash, key string) string {
	if v, ok := get(h, key); ok {
		return api.Display(v)
	}
	return ""
}

func num(h *api.Hash, key string) float32 {
	if v, ok := get(h, key); ok {
		f, _ := number(v)
		return f
	}
	return 0
}

var white = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}

// colourNames are the colours a शैली can name in Nepali.
var colourNames = map[string]string{
	"कालो": "#000000", "सेतो": "#ffffff", "रातो": "#d32f2f", "हरियो": "#388e3c",
	"निलो": "#1976d2", "पहेंलो": "#fbc02d", "सुन्तला": "#f57c00", "बैजनी": "#7b1fa2",
	"गुलाबी": "#e91e63", "खैरो": "#795548", "खरानी": "#9e9e9e",
}

// parseColor reads a Nepali colour name, or "#rrggbb" in Latin hex digits.
func parseColor(s string) (color.NRGBA, bool) {
	if hex, ok := colourNames[s]; ok {
		s = hex
	}
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return color.NRGBA{}, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return color.NRGBA{}, false
	}
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}, true
}
