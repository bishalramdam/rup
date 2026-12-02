package rup

import (
	"strings"
	"testing"

	"ratna/api"
)

const styledApp = `रूप = "रूप" ल्याउ
अवस्था = {छान: "क", गन्ती: ०}
काम दृश्य()
  रूप.किनारा(२०, रूप.ठाडो([
    रूप.तेर्सो([रूप.फैलिने(रूप.पाठ("शीर्षक", {आकार: २८, मोटो: सही})), रूप.प्रतीक("कुञ्जी")]),
    रूप.बाकस({पृष्ठभूमि: "#FFFFFF", रेखा: "#E3E7ED", बायाँ_रेखा: "#C8102E", भित्र: १२, गोलाइ: १२}, रूप.पाठ("पढ्ने वाक्य")),
    रूप.पाठ("२३ / १५००", {दायाँ: सही, आकार: १३}),
    रूप.इनपुट("लेख्नुहोस्…", काम(प) १ सकियो, "", {आकार: २०, धेरै_लाइन: सही}),
    रूप.छनोट("क आवाज", अवस्था.छान == "क", काम(म) अवस्था.छान = "क" सकियो, {किसिम: "एक"}),
    रूप.छनोट("ख आवाज", अवस्था.छान == "ख", काम(म) अवस्था.छान = "ख" सकियो, {किसिम: "एक"}),
    रूप.बटन("नयाँ आवाज", काम() १ सकियो, {किसिम: "हल्का", प्रतीक: "थप"}),
    रूप.केन्द्र(रूप.बटन("बोल्नुहोस्", काम() अवस्था.गन्ती += १ सकियो, {किसिम: "गोलो", प्रतीक: "चलाउ", घेरा: ०.६})),
    रूप.बटन("बनाउनुहोस्", काम() १ सकियो, {पूरा: सही, प्रतीक: "ठीक"})
  ]))
सकियो
रूप.चलाउ("t", दृश्य, {रङ: "#C8102E", पृष्ठभूमि: "#F7F8FA", पाठ: "#16202B"})`

func TestStyledWidgets(t *testing.T) {
	h, code := OpenHeadless(styledApp, "")
	if code != 0 {
		t.Fatal("program failed")
	}
	out := h.Outline()
	for _, want := range []string{`बटन "बोल्नुहोस्" [गोलो, चलाउ]`, `बटन "नयाँ आवाज" [हल्का, थप]`, `प्रतीक कुञ्जी`, `छनोट ◉ "क आवाज"`, `छनोट ○ "ख आवाज"`} {
		if !strings.Contains(out, want) {
			t.Errorf("outline lacks %s:\n%s", want, out)
		}
	}
	// a round button is tapped by its label, like any button
	if err := h.Tap("बोल्नुहोस्"); err != nil {
		t.Fatal(err)
	}
	// a radio row chooses; tapping the chosen one keeps it chosen
	h.Tap("ख आवाज")
	h.Tap("ख आवाज")
	if !strings.Contains(h.Outline(), `छनोट ◉ "ख आवाज"`) {
		t.Errorf("radio should stay on ख:\n%s", h.Outline())
	}
	img, err := h.Image()
	if err != nil {
		t.Skip(err)
	}
	crimson, bg := 0, img.RGBAAt(2, 2)
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for x := b.Min.X; x < b.Max.X; x += 2 {
			if c := img.RGBAAt(x, y); c.R > 0xB0 && c.G < 0x30 && c.B < 0x50 {
				crimson++
			}
		}
	}
	if crimson < 500 {
		t.Errorf("expected the crimson accent on screen, found %d pixels", crimson)
	}
	if bg.R != 0xF7 || bg.G != 0xF8 || bg.B != 0xFA {
		t.Errorf("background %v, want #F7F8FA", bg)
	}
}

func TestUnknownIcon(t *testing.T) {
	if code := Run(`रूप = "रूप" ल्याउ
रूप.प्रतीक("नभएको")`, ""); code == 0 {
		t.Fatal("an unknown icon should be an error")
	}
	if code := Run(`रूप = "रूप" ल्याउ
रूप.बटन("x", काम() १ सकियो, {प्रतीक: "नभएको"})`, ""); code == 0 {
		t.Fatal("an unknown icon in a button should be an error")
	}
	if code := Run(`रूप = "रूप" ल्याउ
रूप.बटन("x", काम() १ सकियो, {किसिम: "अनौठो"})`, ""); code == 0 {
		t.Fatal("an unknown button kind should be an error")
	}
}

func TestTabs(t *testing.T) {
	h, code := OpenHeadless(`रूप = "रूप" ल्याउ
अवस्था = {ट्याब: ०}
काम दृश्य()
  रूप.ठाडो([
    रूप.फैलिने(रूप.पाठ("खुला: #{अवस्था.ट्याब}")),
    रूप.ट्याबहरू([{नाम: "क", प्रतीक: "आवाज"}, {नाम: "ख", प्रतीक: "किताब"}, {नाम: "ग", प्रतीक: "बोली"}],
      अवस्था.ट्याब, काम(क्र) अवस्था.ट्याब = क्र सकियो)
  ])
सकियो
रूप.चलाउ("t", दृश्य, {रङ: "#C8102E"})`, "")
	if code != 0 {
		t.Fatal("program failed")
	}
	if err := h.Tap("ख"); err != nil {
		t.Fatal(err)
	}
	out := h.Outline()
	if !strings.Contains(out, "ट्याबहरू [क, *ख, ग]") || !strings.Contains(out, `पाठ "खुला: १"`) {
		t.Fatalf("after tapping ख:\n%s", out)
	}
	if _, err := h.Image(); err != nil {
		t.Skip(err)
	}
}

func TestSlider(t *testing.T) {
	h, code := OpenHeadless(`रूप = "रूप" ल्याउ
अवस्था = {ता: ०.७}
काम दृश्य()
  रूप.ठाडो([रूप.स्लाइडर(अवस्था.ता, ०, २, काम(न) अवस्था.ता = न सकियो, {पाइला: ०.१}), रूप.पाठ(अवस्था.ता)])
सकियो
रूप.चलाउ("t", दृश्य)`, "")
	if code != 0 {
		t.Fatal("program failed")
	}
	if !strings.Contains(h.Outline(), "स्लाइडर ०.७ (० … २)") {
		t.Fatalf("outline:\n%s", h.Outline())
	}
	_, node := findKind(h.App.tree, kSlider, "r")
	// a drag to 61.3 % of the way: 1.226 rounds to the 0.1 step 1.2
	if v := api.Display(sliderValue(node, 0.613)); v != "१.२" {
		t.Fatalf("value %s, want १.२", v)
	}
	if v := sliderValue(node, 2); api.Display(v) != "२" && api.Display(v) != "२.०" {
		t.Fatalf("clamped value %s", api.Display(v))
	}
}

// A थुप्रो floats its second child; a tap outside it calls बाहिर_थिच.
func TestLayerOutsideTap(t *testing.T) {
	h, code := OpenHeadless(`रूप = "रूप" ल्याउ
अवस्था = {खुला: सही}
काम दृश्य()
  माथि = खाली
  अवस्था.खुला भने माथि = रूप.बाकस({चौडाइ: २००, पृष्ठभूमि: "#FFFFFF", रेखा: "#E3E7ED"}, रूप.बटन("क्यामेरा", काम() १ सकियो, {किसिम: "सूची", प्रतीक: "क्यामेरा"})) सकियो
  रूप.थुप्रो(रूप.पाठ("आधार"), माथि, {बाहिर_थिच: काम() अवस्था.खुला = गलत सकियो})
सकियो
रूप.चलाउ("t", दृश्य)`, "")
	if code != 0 {
		t.Fatal("program failed")
	}
	if !strings.Contains(h.Outline(), `बटन "क्यामेरा" [सूची, क्यामेरा]`) {
		t.Fatalf("menu should float:\n%s", h.Outline())
	}
	path, _ := findKind(h.App.tree, kLayer, "r")
	h.Frame()
	h.r.clicks[path+"/outside"].Click()
	h.Frame()
	if strings.Contains(h.Outline(), "क्यामेरा") {
		t.Fatalf("a tap outside should close it:\n%s", h.Outline())
	}
}
