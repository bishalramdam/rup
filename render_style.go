package rup

// Styled widgets for the Gio renderer: themed colours, the three button
// kinds (मुख्य, हल्का, गोलो) with icons, the voice ring, radio rows, boxes
// with borders, and outlined text fields.

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"gioui.org/font"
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

// Neutral colours used when the app sets no theme of its own.
var (
	lineColor  = color.NRGBA{R: 0xE3, G: 0xE7, B: 0xED, A: 0xFF}
	mutedColor = color.NRGBA{R: 0x6B, G: 0x77, B: 0x85, A: 0xFF}
)

// applyTheme copies the app's colours (चलाउ's शैली) into Gio's theme.
func (r *gioRenderer) applyTheme() {
	t := r.a.theme
	r.bg = white
	if t.bg.A != 0 {
		r.bg = t.bg
	}
	if t.hasAccent {
		r.th.Palette.ContrastBg = t.accent
	}
	if t.ink.A != 0 {
		r.th.Palette.Fg = t.ink
	}
}

func (r *gioRenderer) accent() color.NRGBA { return r.th.Palette.ContrastBg }

func (r *gioRenderer) clickable(path string) *widget.Clickable {
	cl := r.clicks[path]
	if cl == nil {
		cl = new(widget.Clickable)
		r.clicks[path] = cl
	}
	return cl
}

// styleText reads a text value from a शैली.
func styleText(h *api.Hash, key string) string {
	if s, ok := style(h); ok {
		if v, ok := get(s, key); ok {
			return api.Display(v)
		}
	}
	return ""
}

func styleNum(h *api.Hash, key string, def float32) float32 {
	if s, ok := style(h); ok {
		if v, ok := get(s, key); ok {
			if f, ok := number(v); ok {
				return f
			}
		}
	}
	return def
}

func styleTrue(h *api.Hash, key string) bool {
	if s, ok := style(h); ok {
		if v, ok := get(s, key); ok {
			return isTrue(v)
		}
	}
	return false
}

// drawButton draws a बटन of any kind and runs its handler on taps.
func (r *gioRenderer) drawButton(gtx layout.Context, h *api.Hash, path string) layout.Dimensions {
	cl := r.clickable(path)
	if fn, ok := get(h, keyOn); ok {
		for cl.Clicked(gtx) {
			r.a.handle(fn)
		}
	}
	label := str(h, keyValue)
	icon, hasIcon := iconByName(styleText(h, "प्रतीक"))
	switch styleText(h, "किसिम") {
	case "गोलो":
		return r.roundButton(gtx, h, cl, icon, hasIcon, label)
	case "सूची": // a menu row: icon in a light circle, then the label
		b := material.ButtonLayout(r.th, cl)
		b.Background = color.NRGBA{}
		b.CornerRadius = 14
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return b.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 6, Bottom: 6, Left: 6, Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						d := gtx.Dp(44)
						paint.FillShape(gtx.Ops, color.NRGBA{R: 0xEE, G: 0xF1, B: 0xF5, A: 0xFF},
							clip.Ellipse{Max: image.Pt(d, d)}.Op(gtx.Ops))
						if hasIcon {
							s := gtx.Dp(22)
							off := op.Offset(image.Pt((d-s)/2, (d-s)/2)).Push(gtx.Ops)
							ig := gtx
							ig.Constraints = layout.Exact(image.Pt(s, s))
							icon.Layout(ig, r.th.Palette.Fg)
							off.Pop()
						}
						return layout.Dimensions{Size: image.Pt(d, d)}
					}),
					layout.Rigid(layout.Spacer{Width: 16}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						l := material.Label(r.th, 17, label)
						return l.Layout(gtx)
					}),
				)
			})
		})
	case "हल्का":
		if styleTrue(h, "केवल_प्रतीक") && hasIcon { // icon only; लेबल stays the description
			b := material.ButtonLayout(r.th, cl)
			b.Background = color.NRGBA{}
			b.CornerRadius = 20
			return b.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					s := gtx.Dp(24)
					gtx.Constraints = layout.Exact(image.Pt(s, s))
					c := mutedColor
					if col, ok := parseColor(styleText(h, "रङ")); ok {
						c = col
					}
					return icon.Layout(gtx, c)
				})
			})
		}
		b := material.ButtonLayout(r.th, cl)
		b.Background = color.NRGBA{} // no fill: only the ripple shows a tap
		b.CornerRadius = 10
		gtx.Constraints.Min.X = 0 // as wide as its text, so it lines up like a link
		return b.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 8, Bottom: 8, Left: 6, Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return r.iconLabel(gtx, icon, hasIcon, label, r.accent(), 16)
			})
		})
	default: // मुख्य
		b := material.ButtonLayout(r.th, cl)
		b.CornerRadius = 12
		if styleTrue(h, "पूरा") {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
		}
		return b.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 13, Bottom: 13, Left: 20, Right: 20}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return r.iconLabel(gtx, icon, hasIcon, label, r.th.Palette.ContrastFg, 17)
				})
			})
		})
	}
}

// iconLabel lays out an optional icon followed by a label.
func (r *gioRenderer) iconLabel(gtx layout.Context, icon *widget.Icon, hasIcon bool, label string, c color.NRGBA, size unit.Sp) layout.Dimensions {
	l := material.Label(r.th, size, label)
	l.Color = c
	l.Font.Weight = font.Medium
	if !hasIcon {
		return l.Layout(gtx)
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			s := gtx.Dp(20)
			gtx.Constraints = layout.Exact(image.Pt(s, s))
			return icon.Layout(gtx, c)
		}),
		layout.Rigid(layout.Spacer{Width: 8}.Layout),
		layout.Rigid(l.Layout),
	)
}

// roundButton draws a circle in the accent colour with a white icon, and
// (with शैली घेरा) two soft rings whose size follows the value: a live voice
// meter around a microphone button. The space is fixed, so nothing moves.
func (r *gioRenderer) roundButton(gtx layout.Context, h *api.Hash, cl *widget.Clickable, icon *widget.Icon, hasIcon bool, label string) layout.Dimensions {
	d := gtx.Dp(unit.Dp(styleNum(h, "नाप", 80)))
	ring := styleNum(h, "घेरा", -1)
	box := d
	if ring >= 0 {
		box = d * 8 / 5 // room for the largest ring
	}
	if ring > 1 {
		ring = 1
	}
	size := image.Pt(box, box)
	center := image.Pt(box/2, box/2)
	acc := r.accent()
	if ring >= 0 {
		for i, alpha := range []uint8{0x18, 0x30} {
			grow := float32(d) * (0.12 + 0.18*ring) * float32(2-i)
			rad := int(float32(d)/2 + grow)
			c := acc
			c.A = alpha
			paint.FillShape(gtx.Ops, c, clip.Ellipse{Min: center.Sub(image.Pt(rad, rad)), Max: center.Add(image.Pt(rad, rad))}.Op(gtx.Ops))
		}
	}
	off := op.Offset(image.Pt((box-d)/2, (box-d)/2)).Push(gtx.Ops)
	cgtx := gtx
	cgtx.Constraints = layout.Exact(image.Pt(d, d))
	b := material.ButtonLayout(r.th, cl)
	b.CornerRadius = unit.Dp(float32(d) / 2 / gtx.Metric.PxPerDp)
	b.Layout(cgtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			if styleTrue(h, "घुम्दै") { // busy: a white spinner instead of the icon
				s := d * 2 / 5
				gtx.Constraints = layout.Exact(image.Pt(s, s))
				ld := material.Loader(r.th)
				ld.Color = r.th.Palette.ContrastFg
				return ld.Layout(gtx)
			}
			if !hasIcon {
				l := material.Label(r.th, 16, label)
				l.Color = r.th.Palette.ContrastFg
				return l.Layout(gtx)
			}
			s := d * 9 / 20
			gtx.Constraints = layout.Exact(image.Pt(s, s))
			return icon.Layout(gtx, r.th.Palette.ContrastFg)
		})
	})
	off.Pop()
	return layout.Dimensions{Size: size}
}

// drawIcon draws a प्रतीक.
func (r *gioRenderer) drawIcon(gtx layout.Context, h *api.Hash) layout.Dimensions {
	icon, ok := iconByName(str(h, keyValue))
	if !ok {
		return layout.Dimensions{}
	}
	c := r.th.Palette.Fg
	if col, ok := parseColor(styleText(h, "रङ")); ok {
		c = col
	}
	s := gtx.Dp(unit.Dp(styleNum(h, "नाप", 24)))
	gtx.Constraints = layout.Exact(image.Pt(s, s))
	return icon.Layout(gtx, c)
}

// drawRadio draws a छनोट with {किसिम: "एक"}: one choice of many. A tap
// always means "choose this", so the handler gets सही.
func (r *gioRenderer) drawRadio(gtx layout.Context, h *api.Hash, path string) layout.Dimensions {
	cl := r.clickable(path)
	if fn, ok := get(h, keyOn); ok {
		for cl.Clicked(gtx) {
			r.a.handle(fn, &api.Boolean{Value: true})
		}
	}
	v, _ := get(h, keyText)
	on := isTrue(v)
	name, c := "नछानिएको", mutedColor
	if on {
		name, c = "छानिएको", r.accent()
	}
	icon, _ := iconByName(name)
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return material.Clickable(gtx, cl, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: 10, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					s := gtx.Dp(22)
					gtx.Constraints = layout.Exact(image.Pt(s, s))
					return icon.Layout(gtx, c)
				}),
				layout.Rigid(layout.Spacer{Width: 12}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					l := material.Label(r.th, 17, str(h, keyValue))
					if on {
						l.Font.Weight = font.Medium
					}
					return l.Layout(gtx)
				}),
			)
		})
	})
}

// drawBox draws a बाकस: background, optional 1 dp border (रेखा) and a
// 3 dp left rule (बायाँ_रेखा).
func (r *gioRenderer) drawBox(gtx layout.Context, h *api.Hash, path string) layout.Dimensions {
	if w := styleNum(h, "चौडाइ", 0); w > 0 { // a fixed width (a menu card)
		px := gtx.Dp(unit.Dp(w))
		if px > gtx.Constraints.Max.X {
			px = gtx.Constraints.Max.X
		}
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = px, px
	}
	bg, _ := parseColor(styleText(h, "पृष्ठभूमि"))
	border, hasBorder := parseColor(styleText(h, "रेखा"))
	rule, hasRule := parseColor(styleText(h, "बायाँ_रेखा"))
	pad := styleNum(h, "भित्र", 0)
	radius := styleNum(h, "गोलाइ", 0)
	left := unit.Dp(pad)
	if hasRule {
		left += 3
	}
	return layout.Background{}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			size := gtx.Constraints.Min
			rr := clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(unit.Dp(radius)))
			paint.FillShape(gtx.Ops, bg, rr.Op(gtx.Ops))
			if hasRule {
				paint.FillShape(gtx.Ops, rule, clip.Rect{Max: image.Pt(gtx.Dp(3), size.Y)}.Op())
			}
			if hasBorder {
				paint.FillShape(gtx.Ops, border, clip.Stroke{Path: rr.Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
			}
			return layout.Dimensions{Size: size}
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(pad), Bottom: unit.Dp(pad), Left: left, Right: unit.Dp(pad)}.Layout(gtx, r.child(h, path))
		})
}

// field draws a text field: white, rounded, a light border that turns the
// accent colour while the field has focus.
func (r *gioRenderer) field(gtx layout.Context, ed *widget.Editor, e material.EditorStyle) layout.Dimensions {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	border := lineColor
	width := 1
	if gtx.Focused(ed) {
		border, width = r.accent(), 2
	}
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			size := gtx.Constraints.Min
			rr := clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(12))
			paint.FillShape(gtx.Ops, white, rr.Op(gtx.Ops))
			paint.FillShape(gtx.Ops, border, clip.Stroke{Path: rr.Path(gtx.Ops), Width: float32(gtx.Dp(unit.Dp(width)))}.Op())
			return layout.Dimensions{Size: size}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Inset{Top: 14, Bottom: 14, Left: 16, Right: 16}.Layout(gtx, e.Layout)
		}),
	)
}

// alignEnd right-aligns a label across the full width (पाठ शैली दायाँ).
func alignEnd(gtx layout.Context, l material.LabelStyle) layout.Dimensions {
	l.Alignment = text.End
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return l.Layout(gtx)
}

// tabItems returns a ट्याबहरू node's {नाम, प्रतीक} items and the open index.
func tabItems(h *api.Hash) ([]*api.Hash, int) {
	var out []*api.Hash
	if v, ok := get(h, "वस्तुहरू"); ok {
		if arr, ok := v.(*api.Array); ok {
			for _, e := range arr.Elements {
				if it, ok := e.(*api.Hash); ok {
					out = append(out, it)
				}
			}
		}
	}
	sel := 0
	if v, ok := get(h, keyText); ok {
		if n, ok := v.(*api.Integer); ok {
			sel = int(n.Value)
		}
	}
	return out, sel
}

// drawTabs draws the bottom tab bar: white, a hairline on top, each tab an
// icon over its name; the open tab in the accent colour.
func (r *gioRenderer) drawTabs(gtx layout.Context, h *api.Hash, path string) layout.Dimensions {
	items, sel := tabItems(h)
	fn, _ := get(h, keyOn)
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	children := make([]layout.FlexChild, len(items))
	for i, it := range items {
		i, it := i, it
		cl := r.clickable(path + "/tab" + strconv.Itoa(i))
		for cl.Clicked(gtx) {
			if fn != nil {
				r.a.handle(fn, &api.Integer{Value: int64(i)})
			}
		}
		children[i] = layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			c := mutedColor
			if i == sel {
				c = r.accent()
			}
			return material.Clickable(gtx, cl, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Inset{Top: 8, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							icon, ok := iconByName(styleTextOf(it, "प्रतीक"))
							if !ok {
								return layout.Dimensions{}
							}
							s := gtx.Dp(24)
							gtx.Constraints = layout.Exact(image.Pt(s, s))
							return icon.Layout(gtx, c)
						}),
						layout.Rigid(layout.Spacer{Height: 2}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							l := material.Label(r.th, 13, styleTextOf(it, "नाम"))
							l.Color = c
							l.Alignment = text.Middle // centred under the icon
							if i == sel {
								l.Font.Weight = font.Medium
							}
							return l.Layout(gtx)
						}),
					)
				})
			})
		})
	}
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			size := gtx.Constraints.Min
			paint.FillShape(gtx.Ops, white, clip.Rect{Max: size}.Op())
			paint.FillShape(gtx.Ops, lineColor, clip.Rect{Max: image.Pt(size.X, gtx.Dp(1))}.Op())
			return layout.Dimensions{Size: size}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Flex{}.Layout(gtx, children...)
		}),
	)
}

// styleTextOf reads a text value straight from a शब्दकोश.
func styleTextOf(h *api.Hash, key string) string {
	if v, ok := get(h, key); ok {
		return api.Display(v)
	}
	return ""
}

// sliderValue maps a slider's ०…१ position to its range, rounded to पाइला;
// whole-number ranges and steps give whole numbers.
func sliderValue(h *api.Hash, pos float32) api.Object {
	lo, hi := num(h, "न्यून"), num(h, "अधिक")
	v := lo + pos*(hi-lo)
	step := styleNum(h, "पाइला", 0)
	if step > 0 {
		v = lo + float32(math.Round(float64((v-lo)/step)))*step
	}
	if v < lo {
		v = lo
	} else if v > hi {
		v = hi
	}
	whole := step >= 1 && step == float32(int(step))
	if whole {
		return &api.Integer{Value: int64(math.Round(float64(v)))}
	}
	return &api.Float{Value: math.Round(float64(v)*1000) / 1000}
}

// drawSlider draws a स्लाइडर: controlled by the tree, reporting drags.
func (r *gioRenderer) drawSlider(gtx layout.Context, h *api.Hash, path string) layout.Dimensions {
	f := r.floats[path]
	if f == nil {
		f = new(widget.Float)
		r.floats[path] = f
	}
	lo, hi := num(h, "न्यून"), num(h, "अधिक")
	if !f.Dragging() { // the tree decides, except while the finger is on it
		f.Value = (num(h, keySize) - lo) / (hi - lo)
	}
	if f.Update(gtx) {
		if fn, ok := get(h, keyOn); ok {
			r.a.handle(fn, sliderValue(h, f.Value))
		}
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	s := material.Slider(r.th, f)
	return s.Layout(gtx)
}

// drawLayer draws a थुप्रो: the base, then (if any) a click-catching layer
// for बाहिर_थिच, then the floating child at its मिलान.
func (r *gioRenderer) drawLayer(gtx layout.Context, h *api.Hash, path string) layout.Dimensions {
	kids := children(h)
	if len(kids) != 2 {
		return layout.Dimensions{}
	}
	base, top := kids[0], kids[1]
	align := layout.SW
	switch styleText(h, "मिलान") {
	case "तल_दायाँ":
		align = layout.SE
	case "माथि_बायाँ":
		align = layout.NW
	case "बीच":
		align = layout.Center
	}
	children := []layout.StackChild{
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = gtx.Constraints.Max
			return r.draw(gtx, base, path+"/0")
		}),
	}
	if top != api.Nil {
		if fn, ok := get(styleOrEmpty(h), "बाहिर_थिच"); ok {
			cl := r.clickable(path + "/outside")
			for cl.Clicked(gtx) {
				r.a.handle(fn)
			}
			children = append(children, layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				return cl.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					paint.FillShape(gtx.Ops, color.NRGBA{A: 0x14}, clip.Rect{Max: gtx.Constraints.Min}.Op()) // a faint scrim
					return layout.Dimensions{Size: gtx.Constraints.Min}
				})
			}))
		}
		children = append(children, layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return r.draw(gtx, top, path+"/1")
		}))
	}
	return layout.Stack{Alignment: align}.Layout(gtx, children...)
}

func styleOrEmpty(h *api.Hash) *api.Hash {
	if s, ok := style(h); ok {
		return s
	}
	return api.NewHash()
}
