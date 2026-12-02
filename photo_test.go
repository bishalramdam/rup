package rup

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"testing"
)

// withOrientation inserts an EXIF APP1 segment with the given orientation
// right after a JPEG's start marker, like a phone camera does.
func withOrientation(jpg []byte, o uint16) []byte {
	tiff := []byte("II*\x00\x08\x00\x00\x00") // little endian, IFD at 8
	ifd := make([]byte, 2+12+4)
	binary.LittleEndian.PutUint16(ifd[0:], 1)      // one entry
	binary.LittleEndian.PutUint16(ifd[2:], 0x0112) // Orientation
	binary.LittleEndian.PutUint16(ifd[4:], 3)      // SHORT
	binary.LittleEndian.PutUint32(ifd[6:], 1)      // count
	binary.LittleEndian.PutUint16(ifd[10:], o)
	payload := append([]byte("Exif\x00\x00"), append(tiff, ifd...)...)
	seg := []byte{0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(seg[2:], uint16(len(payload)+2))
	seg = append(seg, payload...)
	return append(append([]byte{0xFF, 0xD8}, seg...), jpg[2:]...)
}

// A 3000×1000 photo stored sideways (orientation 6) comes out upright and
// at most 1600 px: 533×1600, with the red top-left corner now top-right.
func TestPreparePhoto(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3000, 1000))
	for y := 0; y < 1000; y++ {
		for x := 0; x < 3000; x++ {
			c := color.RGBA{0xEE, 0xEE, 0xEE, 0xFF}
			if x < 300 && y < 300 {
				c = color.RGBA{0xFF, 0, 0, 0xFF}
			}
			src.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	jpeg.Encode(&buf, src, &jpeg.Options{Quality: 90})
	data := withOrientation(buf.Bytes(), 6)
	if o := exifOrientation(data); o != 6 {
		t.Fatalf("orientation %d, want 6", o)
	}
	out, err := preparePhoto(data)
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 533 || b.Dy() != 1600 {
		t.Fatalf("size %v, want 533×1600", b.Size())
	}
	if r, g, _, _ := img.At(520, 10).RGBA(); r>>8 < 0xC0 || g>>8 > 0x60 {
		t.Errorf("the red corner should be at the top right after turning, got r=%d g=%d", r>>8, g>>8)
	}
}

func TestPreparePhotoRejectsNonImages(t *testing.T) {
	if _, err := preparePhoto([]byte("not an image")); err == nil {
		t.Fatal("want an error")
	}
}

// तस्बिर.छान answers through App.Post with a prepared JPEG; डेटा makes a data URL.
func TestPhotoModuleFlow(t *testing.T) {
	freshStore()
	src := image.NewRGBA(image.Rect(0, 0, 2400, 1200))
	var buf bytes.Buffer
	jpeg.Encode(&buf, src, nil)
	in := t.TempDir() + "/in.jpg"
	if err := os.WriteFile(in, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	PhotoFile = in
	defer func() { PhotoFile = "" }()
	h, code := OpenHeadless(`रूप = "रूप" ल्याउ
तस्बिर = "तस्बिर" ल्याउ
अवस्था = {स: "सुरु"}
काम आयो(ज)
  छ?(ज, "फाइल") भने
    डे = तस्बिर.डेटा(ज.फाइल)
    अवस्था.स = "ठीक #{छ?(डे, "data:image/jpeg;base64,")}"
  सकियो
सकियो
काम दृश्य()
  रूप.ठाडो([रूप.बटन("छान", काम() तस्बिर.छान(आयो) सकियो), रूप.पाठ(अवस्था.स)])
सकियो
रूप.चलाउ("t", दृश्य)`, "")
	if code != 0 {
		t.Fatal("program failed")
	}
	h.Tap("छान")
	if got := texts(h.App.tree)[0]; got != "ठीक सही" {
		t.Fatalf("got %q, red screen %q", got, h.Err())
	}
}
