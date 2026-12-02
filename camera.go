package rup

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"unicode/utf8"

	"ratna/api"
)

// तस्बिर.खिच (camera) and फाइल.छान (any file): two more ways to bring
// something into an app, next to तस्बिर.छान (photo library).
//
//	तस्बिर.खिच(काम(ज) … सकियो)   take a photo with the camera; ज as for छान
//	फाइल = "फाइल" ल्याउ
//	फाइल.छान(काम(ज) … सकियो)      pick any file; ज = {फाइल, किसिम, पाठ?}
//	                               किसिम: "तस्बिर" (prepared like a photo),
//	                               "पाठ" (UTF-8 text, also in ज.पाठ), "अन्य"
//
// Android: the camera is layer 3 through a small Java fragment
// (java/org/ratna/rup/RupCamera.java, built into camera_android.jar);
// files use the same picker as photos. Computers have no camera here: खिच
// answers {त्रुटि}. Headless runs use --image FILE for both.
const fileModule = "फाइल"

// takePhoto runs the platform camera and writes the photo to path; nil
// where there is none. pickAny opens the file picker (window.go sets it).
var (
	takePhoto func(path string) error
	pickAny   func() (io.ReadCloser, error)
)

// errCancelled is what platform pickers return when the user backs out.
var errCancelled = fmt.Errorf("रद्द")

func registerCamera() {
	api.RegisterNative(photoModule, "खिच", asyncPick("तस्बिर.खिच", func(dir string) *api.Hash {
		answer := api.NewHash()
		if PhotoFile != "" {
			return preparedFrom(func() (io.ReadCloser, error) { return os.Open(PhotoFile) }, dir)
		}
		if takePhoto == nil {
			set(answer, "त्रुटि", &api.String{Value: "यहाँ क्यामेरा छैन: तस्बिर छान्नुहोस्"})
			return answer
		}
		raw := filepath.Join(dir, fmt.Sprintf("raw-%d.jpg", time.Now().UnixNano()))
		if err := os.MkdirAll(dir, 0o700); err != nil {
			set(answer, "त्रुटि", &api.String{Value: err.Error()})
			return answer
		}
		defer os.Remove(raw)
		if err := takePhoto(raw); err != nil {
			if err == errCancelled {
				set(answer, "रद्द", &api.Boolean{Value: true})
			} else {
				set(answer, "त्रुटि", &api.String{Value: "क्यामेरा: " + err.Error()})
			}
			return answer
		}
		return preparedFrom(func() (io.ReadCloser, error) { return os.Open(raw) }, dir)
	}))

	api.RegisterNative(fileModule, "छान", asyncPick("फाइल.छान", func(dir string) *api.Hash {
		answer := api.NewHash()
		var r io.ReadCloser
		var err error
		switch {
		case PhotoFile != "":
			r, err = os.Open(PhotoFile)
		case pickAny != nil:
			r, err = pickAny()
		default:
			err = fmt.Errorf("फाइल छान्ने झ्याल छैन")
		}
		if err != nil {
			if isCancel(err) || err == errCancelled {
				set(answer, "रद्द", &api.Boolean{Value: true})
			} else {
				set(answer, "त्रुटि", &api.String{Value: "फाइल खोल्न सकिएन: " + err.Error()})
			}
			return answer
		}
		defer r.Close()
		data, err := io.ReadAll(io.LimitReader(r, 40<<20))
		if err != nil {
			set(answer, "त्रुटि", &api.String{Value: err.Error()})
			return answer
		}
		kind := http.DetectContentType(data)
		switch {
		case bytes.HasPrefix([]byte(kind), []byte("image/")):
			return preparedFrom(func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(data)), nil }, dir)
		case utf8.Valid(data) && len(data) > 0 && !bytes.Contains(data, []byte{0}):
			text := string(data)
			if len([]rune(text)) > 20000 {
				text = string([]rune(text)[:20000]) // a model's context is limited
			}
			path := filepath.Join(dir, fmt.Sprintf("file-%d.txt", time.Now().UnixNano()))
			os.MkdirAll(dir, 0o700)
			os.WriteFile(path, []byte(text), 0o600)
			set(answer, "फाइल", &api.String{Value: path})
			set(answer, "किसिम", &api.String{Value: "पाठ"})
			set(answer, "पाठ", &api.String{Value: text})
		default:
			set(answer, "किसिम", &api.String{Value: "अन्य"})
			set(answer, "त्रुटि", &api.String{Value: "यो फाइल (" + kind + ") अहिले पढ्न मिल्दैन: तस्बिर वा पाठ फाइल छान्नुहोस्"})
		}
		return answer
	}))
}

// preparedFrom reads a photo from open, prepares it like तस्बिर.छान does,
// and answers {फाइल, किसिम: "तस्बिर"} or {त्रुटि}.
func preparedFrom(open func() (io.ReadCloser, error), dir string) *api.Hash {
	answer := func() *api.Hash {
		r, err := open()
		if err != nil {
			h := api.NewHash()
			set(h, "त्रुटि", &api.String{Value: err.Error()})
			return h
		}
		return prepareReader(r, dir)
	}()
	if _, ok := get(answer, "फाइल"); ok {
		set(answer, "किसिम", &api.String{Value: "तस्बिर"})
	}
	return answer
}

// asyncPick makes a native that runs work on its own goroutine (pickers
// and cameras block) and answers the रत्न function through App.Post.
func asyncPick(name string, work func(dir string) *api.Hash) api.Function {
	return func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, name, args, 1, 1); err != nil {
			return err
		}
		if err := wantFunc(line, name, args[0]); err != nil {
			return err
		}
		currentMu.Lock()
		a := current
		currentMu.Unlock()
		if a == nil {
			return api.NewError(line, "%s रूप.चलाउ पछि मात्र (बटन आदिको काम भित्रबाट) बोलाउनुस्", name)
		}
		dir, err := storeDir()
		if err != nil {
			return api.NewError(line, "%s: फोल्डर भेटिएन: %s", name, err)
		}
		fn := args[0]
		inflight.Add(1)
		go func() {
			answer := work(filepath.Join(dir, "photos"))
			a.Post(func() {
				inflight.Add(-1)
				a.handle(fn, answer)
			})
		}()
		return api.Nil
	}
}
