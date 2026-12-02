package rup

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"gioui.org/app"

	"ratna/api"
)

// भण्डार (storage): the first platform module (rule 3 in
// docs/ARCHITECTURE.md). It keeps values after the app closes, which matters
// on Android: the system may kill an app in the background at any time, and
// everything in memory is lost.
//
//	भण्डार = "भण्डार" ल्याउ
//	भण्डार.राख("गन्ती", ५)          save (text, numbers, सही/गलत, खाली, lists, शब्दकोश)
//	भण्डार.पढ("गन्ती", ०)           read; the second value is used if nothing was saved
//	भण्डार.हटाउ("गन्ती")            forget
//
// Layer: 1 (plain files through Go), the lowest layer that works. The
// folder comes from Gio's app.DataDir: on Android the app's private folder
// (found through JNI inside Gio), on a computer the user's settings folder.
// Data is one JSON file, written atomically.
const storeModule = "भण्डार"

// AppName names the app's folder on a computer, where all apps share one
// settings folder (on Android every app already has its own). The desktop
// runner sets it from the file name.
var AppName = "app"

// storeDir finds the folder for the data file. Tests replace it.
var storeDir = func() (string, error) {
	dir, err := app.DataDir()
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "android" {
		return dir, nil
	}
	return filepath.Join(dir, "ratna-rup", AppName), nil
}

type store struct {
	mu     sync.Mutex
	loaded bool
	keys   []string // in the order they were first saved
	data   map[string]json.RawMessage
}

var theStore = &store{}

func registerStore() {
	add := func(name string, fn api.Function) { api.RegisterNative(storeModule, name, fn) }

	add("राख", func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, "भण्डार.राख", args, 2, 2); err != nil {
			return err
		}
		key, ok := args[0].(*api.String)
		if !ok {
			return api.NewError(line, "भण्डार.राख को साँचो पाठ हुनुपर्छ, %s होइन", args[0].Type())
		}
		var buf bytes.Buffer
		if err := encode(&buf, args[1]); err != nil {
			return api.NewError(line, "भण्डारमा राख्न सकिएन: %s", err)
		}
		if err := theStore.put(key.Value, buf.Bytes()); err != nil {
			return api.NewError(line, "भण्डार: %s", err)
		}
		return api.Nil
	})

	add("पढ", func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, "भण्डार.पढ", args, 1, 2); err != nil {
			return err
		}
		key, ok := args[0].(*api.String)
		if !ok {
			return api.NewError(line, "भण्डार.पढ को साँचो पाठ हुनुपर्छ, %s होइन", args[0].Type())
		}
		raw, found, err := theStore.get(key.Value)
		if err != nil {
			return api.NewError(line, "भण्डार: %s", err)
		}
		if !found {
			if len(args) == 2 {
				return args[1]
			}
			return api.Nil
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		v, err := decode(dec)
		if err != nil {
			return api.NewError(line, "भण्डारको फाइल बिग्रिएको छ: %s", err)
		}
		return v
	})

	add("हटाउ", func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, "भण्डार.हटाउ", args, 1, 1); err != nil {
			return err
		}
		key, ok := args[0].(*api.String)
		if !ok {
			return api.NewError(line, "भण्डार.हटाउ को साँचो पाठ हुनुपर्छ, %s होइन", args[0].Type())
		}
		if err := theStore.put(key.Value, nil); err != nil {
			return api.NewError(line, "भण्डार: %s", err)
		}
		return api.Nil
	})
}

func (s *store) load() error {
	if s.loaded {
		return nil
	}
	s.data = map[string]json.RawMessage{}
	s.keys = nil
	dir, err := storeDir()
	if err != nil {
		return fmt.Errorf("फोल्डर भेटिएन: %w", err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "भण्डार.json"))
	if os.IsNotExist(err) {
		s.loaded = true
		return nil
	}
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return fmt.Errorf("भण्डार.json बिग्रिएको छ")
	}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return err
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return err
		}
		k := t.(string)
		s.keys = append(s.keys, k)
		s.data[k] = raw
	}
	s.loaded = true
	return nil
}

func (s *store) get(key string) (json.RawMessage, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.load(); err != nil {
		return nil, false, err
	}
	raw, ok := s.data[key]
	return raw, ok, nil
}

// put saves value under key (nil = delete) and writes the file.
func (s *store) put(key string, value []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.load(); err != nil {
		return err
	}
	if _, had := s.data[key]; !had && value != nil {
		s.keys = append(s.keys, key)
	}
	if value == nil {
		delete(s.data, key)
		for i, k := range s.keys {
			if k == key {
				s.keys = append(s.keys[:i], s.keys[i+1:]...)
				break
			}
		}
	} else {
		s.data[key] = value
	}

	var buf bytes.Buffer
	buf.WriteString("{\n")
	for i, k := range s.keys {
		kb, _ := json.Marshal(k)
		fmt.Fprintf(&buf, "  %s: %s", kb, s.data[k])
		if i < len(s.keys)-1 {
			buf.WriteString(",")
		}
		buf.WriteString("\n")
	}
	buf.WriteString("}\n")

	dir, err := storeDir()
	if err != nil {
		return fmt.Errorf("फोल्डर भेटिएन: %w", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp := filepath.Join(dir, "भण्डार.json.tmp")
	if err := os.WriteFile(tmp, buf.Bytes(), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "भण्डार.json")) // all or nothing
}

// encode writes a रत्न value as JSON, keeping a शब्दकोश's key order.
func encode(buf *bytes.Buffer, o api.Object) error {
	switch v := o.(type) {
	case *api.String:
		b, _ := json.Marshal(v.Value)
		buf.Write(b)
	case *api.Integer:
		buf.WriteString(strconv.FormatInt(v.Value, 10))
	case *api.Float:
		s := strconv.FormatFloat(v.Value, 'g', -1, 64)
		if !strings.ContainsAny(s, ".eEn") { // keep 2.0 a दशमलव when read back
			s += ".0"
		}
		buf.WriteString(s)
	case *api.Boolean:
		buf.WriteString(strconv.FormatBool(v.Value))
	case *api.Array:
		buf.WriteByte('[')
		for i, e := range v.Elements {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := encode(buf, e); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
	case *api.Hash:
		buf.WriteByte('{')
		for i, k := range v.Order {
			pair := v.Pairs[k]
			key, ok := pair.Key.(*api.String)
			if !ok {
				return fmt.Errorf("शब्दकोशका साँचा पाठ हुनुपर्छ, %s होइन", pair.Key.Type())
			}
			if i > 0 {
				buf.WriteByte(',')
			}
			kb, _ := json.Marshal(key.Value)
			buf.Write(kb)
			buf.WriteByte(':')
			if err := encode(buf, pair.Value); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
	default:
		if o == api.Nil {
			buf.WriteString("null")
			return nil
		}
		return fmt.Errorf("%s राख्न मिल्दैन", o.Type())
	}
	return nil
}

// decode reads one JSON value back into रत्न values, in key order.
func decode(dec *json.Decoder) (api.Object, error) {
	t, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch v := t.(type) {
	case json.Delim:
		switch v {
		case '[':
			arr := &api.Array{}
			for dec.More() {
				e, err := decode(dec)
				if err != nil {
					return nil, err
				}
				arr.Elements = append(arr.Elements, e)
			}
			_, err := dec.Token() // ]
			return arr, err
		case '{':
			h := api.NewHash()
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				e, err := decode(dec)
				if err != nil {
					return nil, err
				}
				h.Set(&api.String{Value: kt.(string)}, e)
			}
			_, err := dec.Token() // }
			return h, err
		}
	case string:
		return &api.String{Value: v}, nil
	case bool:
		return &api.Boolean{Value: v}, nil
	case nil:
		return api.Nil, nil
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return &api.Integer{Value: i}, nil
		}
		f, err := v.Float64()
		return &api.Float{Value: f}, err
	}
	return nil, fmt.Errorf("अनपेक्षित %v", t)
}
