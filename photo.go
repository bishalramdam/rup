package rup

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // decode PNG too
	"io"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // and WebP (common on Android)

	"ratna/api"
)

// तस्बिर (photo): let the user pick a photo, and prepare it for an API.
//
//	तस्बिर = "तस्बिर" ल्याउ
//	तस्बिर.छान(काम(ज) … सकियो)   open the phone's photo picker (returns at once);
//	                              ज = {फाइल: path} | {रद्द: सही} | {त्रुटि: "…"}
//	तस्बिर.डेटा(फाइल)              "data:image/jpeg;base64,…" for JSON APIs
//
// The picked photo is turned upright (phones store the rotation in EXIF),
// made at most maxSide pixels on its long side, and saved as JPEG in the
// app's folder: big enough to read text, small enough to send.
//
// Android: layer 3, the system photo picker through gioui.org/x/explorer
// (which ships its own Java). Computers: a file dialog. Headless
// (ratna-rup --image FILE): FILE is "picked".
const (
	photoModule = "तस्बिर"
	maxSide     = 1600
)

// PhotoFile, when set, is "picked" instead of opening a picker (headless).
var PhotoFile string

// pickImage opens the platform's picker; window.go sets it while a window
// is open. It blocks until the user picks or cancels.
var pickImage func() (io.ReadCloser, error)

func registerPhoto() {
	api.RegisterNative(photoModule, "छान", func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, "तस्बिर.छान", args, 1, 1); err != nil {
			return err
		}
		if err := wantFunc(line, "तस्बिर.छान", args[0]); err != nil {
			return err
		}
		currentMu.Lock()
		a := current
		currentMu.Unlock()
		if a == nil {
			return api.NewError(line, "तस्बिर.छान रूप.चलाउ पछि मात्र (बटन आदिको काम भित्रबाट) बोलाउनुस्")
		}
		dir, err := storeDir()
		if err != nil {
			return api.NewError(line, "तस्बिर: फोल्डर भेटिएन: %s", err)
		}
		fn := args[0]
		inflight.Add(1)
		go func() { // the picker blocks until the user decides: never on the रत्न goroutine
			answer := pickAndPrepare(filepath.Join(dir, "photos"))
			a.Post(func() {
				inflight.Add(-1)
				a.handle(fn, answer)
			})
		}()
		return api.Nil
	})
	api.RegisterNative(photoModule, "डेटा", func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, "तस्बिर.डेटा", args, 1, 1); err != nil {
			return err
		}
		b, err := os.ReadFile(api.Display(args[0]))
		if err != nil {
			return api.NewError(line, "तस्बिर.डेटा: फाइल पढ्न सकिएन: %s", api.Display(args[0]))
		}
		return &api.String{Value: "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(b)}
	})
}

// pickAndPrepare picks a photo and saves the prepared JPEG; it builds the
// जवाफ from Go values only (it runs on its own goroutine).
func pickAndPrepare(dir string) *api.Hash {
	answer := api.NewHash()
	put := func(k string, v api.Object) { answer.Set(&api.String{Value: k}, v) }
	var r io.ReadCloser
	var err error
	switch {
	case PhotoFile != "":
		r, err = os.Open(PhotoFile)
	case pickImage != nil:
		r, err = pickImage()
	default:
		err = fmt.Errorf("तस्बिर छान्ने झ्याल छैन")
	}
	if err != nil {
		if isCancel(err) {
			put("रद्द", &api.Boolean{Value: true})
		} else {
			put("त्रुटि", &api.String{Value: "तस्बिर खोल्न सकिएन: " + err.Error()})
		}
		return answer
	}
	return prepareReader(r, dir)
}

// prepareReader reads a photo, prepares it (upright, at most maxSide) and
// saves it as JPEG in dir: {फाइल} or {त्रुटि}.
func prepareReader(r io.ReadCloser, dir string) *api.Hash {
	answer := api.NewHash()
	put := func(k string, v api.Object) { answer.Set(&api.String{Value: k}, v) }
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, 40<<20))
	if err != nil {
		put("त्रुटि", &api.String{Value: "तस्बिर पढ्न सकिएन: " + err.Error()})
		return answer
	}
	out, err := preparePhoto(data)
	if err != nil {
		put("त्रुटि", &api.String{Value: "यो फाइल तस्बिर होइन, वा बुझिएन (JPEG, PNG, WebP चाहिन्छ)"})
		return answer
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		put("त्रुटि", &api.String{Value: err.Error()})
		return answer
	}
	path := filepath.Join(dir, fmt.Sprintf("IMG-%d.jpg", time.Now().UnixNano()))
	if err := os.WriteFile(path, out, 0o600); err != nil {
		put("त्रुटि", &api.String{Value: err.Error()})
		return answer
	}
	put("फाइल", &api.String{Value: path})
	return answer
}

// preparePhoto decodes a photo, turns it upright, scales it down to at
// most maxSide pixels, and encodes it as JPEG.
func preparePhoto(data []byte) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	img = orient(img, exifOrientation(data))
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w > maxSide || h > maxSide {
		if w >= h {
			h, w = h*maxSide/w, maxSide
		} else {
			w, h = w*maxSide/h, maxSide
		}
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
		img = dst
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// exifOrientation reads the EXIF orientation tag (1–8) of a JPEG; 1 if
// there is none.
func exifOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	i := 2
	for i+4 <= len(data) {
		if data[i] != 0xFF {
			return 1
		}
		marker := data[i+1]
		size := int(binary.BigEndian.Uint16(data[i+2:]))
		if marker == 0xDA || size < 2 || i+2+size > len(data) {
			return 1 // image data starts: no EXIF before it
		}
		seg := data[i+4 : i+2+size]
		if marker == 0xE1 && len(seg) > 14 && string(seg[:6]) == "Exif\x00\x00" {
			return tiffOrientation(seg[6:])
		}
		i += 2 + size
	}
	return 1
}

func tiffOrientation(t []byte) int {
	var bo binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return 1
	}
	off := int(bo.Uint32(t[4:]))
	if off+2 > len(t) {
		return 1
	}
	n := int(bo.Uint16(t[off:]))
	for k := 0; k < n; k++ {
		e := off + 2 + 12*k
		if e+12 > len(t) {
			return 1
		}
		if bo.Uint16(t[e:]) == 0x0112 { // Orientation
			v := int(bo.Uint16(t[e+8:]))
			if v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}

// orient turns an image upright for the common EXIF orientations: 3 (180°),
// 6 (90° clockwise) and 8 (90° anticlockwise). Mirrored ones are rare from
// cameras and are left as they are.
func orient(src image.Image, o int) image.Image {
	if o != 3 && o != 6 && o != 8 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	var dst *image.RGBA
	if o == 3 {
		dst = image.NewRGBA(image.Rect(0, 0, w, h))
	} else {
		dst = image.NewRGBA(image.Rect(0, 0, h, w))
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := src.At(b.Min.X+x, b.Min.Y+y)
			switch o {
			case 3:
				dst.Set(w-1-x, h-1-y, c)
			case 6:
				dst.Set(h-1-y, x, c)
			case 8:
				dst.Set(y, w-1-x, c)
			}
		}
	}
	return dst
}
