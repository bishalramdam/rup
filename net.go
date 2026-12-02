package rup

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ratna/api"
)

// जाल (network): HTTP requests that don't freeze the screen. A platform
// module, layer 1 (Go's net/http), the same on Android and computers.
//
//	जाल = "जाल" ल्याउ
//	जाल.पठाउ({ठेगाना: "https://…", शरीर: {…}}, काम(जवाफ) … सकियो)
//
// पठाउ returns at once. The request runs on another goroutine, and the
// answer is handed back through App.Post (rule 2), so काम(जवाफ) runs on the
// रत्न goroutine like any tap handler, and the screen rebuilds after it.
//
// अनुरोध (request) keys:
//
//	ठेगाना   URL (required)
//	विधि     "GET" or "POST" …; default GET, or POST when there is a शरीर
//	टाउको    headers, a शब्दकोश of text
//	शरीर     a शब्दकोश/सूची (sent as JSON) or text
//	फाराम    a multipart form instead of शरीर: {नाम: "text", नमुना: {फाइल: path}};
//	         a value {फाइल: path} uploads that file
//	क्यास    सही (with फाइल): answer the same request from a saved copy.
//	         The request's method, address and body are hashed; a hit
//	         answers at once without the network ({क्यासबाट: सही}); a miss
//	         asks the server and keeps the answer. Headers are not part of
//	         the key, so a new API key still hits. The oldest copies go
//	         beyond maxCached.
//	फाइल     save a successful answer's body to this file in the app's
//	         folder instead of returning it as text (for audio, images)
//
// जवाफ (answer) keys: स्थिति (status, ० if the request failed), शरीर
// (text), डेटा (the body parsed, if it is JSON), फाइल (path, if saved),
// त्रुटि (why the request failed).
const netModule = "जाल"

// netClient has a timeout, so a dead network ends in a त्रुटि, not forever.
var netClient = &http.Client{Timeout: 90 * time.Second}

// inflight counts requests whose answers haven't been posted yet, so the
// headless runner can wait for them.
var inflight atomic.Int64

// NetLog, if set, gets one line per finished request (never the headers,
// which may hold secrets). The headless runner prints it.
var NetLog func(line string)

// current is the running app: answers are posted to it.
var (
	currentMu sync.Mutex
	current   *App
)

func setCurrent(a *App) {
	currentMu.Lock()
	current = a
	currentMu.Unlock()
}

func registerNet() {
	api.RegisterNative(netModule, "पठाउ", func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, "जाल.पठाउ", args, 2, 2); err != nil {
			return err
		}
		req, ok := args[0].(*api.Hash)
		if !ok {
			return api.NewError(line, "जाल.पठाउ को पहिलो मान अनुरोधको शब्दकोश हुनुपर्छ, %s होइन", args[0].Type())
		}
		if err := wantFunc(line, "जाल.पठाउ", args[1]); err != nil {
			return err
		}
		currentMu.Lock()
		a := current
		currentMu.Unlock()
		if a == nil {
			return api.NewError(line, "जाल.पठाउ रूप.चलाउ पछि मात्र (बटन आदिको काम भित्रबाट) बोलाउनुस्")
		}
		r, file, err := buildRequest(req)
		if err != nil {
			return api.NewError(line, "जाल.पठाउ: %s", err)
		}
		dir := ""
		if file != "" {
			d, err := storeDir()
			if err != nil {
				return api.NewError(line, "जाल: फोल्डर भेटिएन: %s", err)
			}
			dir = d
		}
		cached := false
		if v, ok := get(req, "क्यास"); ok && isTrue(v) {
			if file == "" {
				return api.NewError(line, "जाल.पठाउ: क्यास फाइलसँग मात्र मिल्छ ({फाइल: …, क्यास: सही})")
			}
			cached = true
			dir = filepath.Join(dir, "net-cache")
			file = cacheName(r, file)
		}
		fn := args[1]
		inflight.Add(1)
		go func() {
			var answer *api.Hash
			if path := filepath.Join(dir, file); cached && fileExists(path) {
				answer = api.NewHash()
				set(answer, "स्थिति", &api.Integer{Value: 200})
				set(answer, "फाइल", &api.String{Value: path})
				set(answer, "क्यासबाट", &api.Boolean{Value: true})
				os.Chtimes(path, time.Now(), time.Now()) // recently used: pruned last
				if NetLog != nil {
					NetLog(fmt.Sprintf("%s %s → क्यासबाट (%s)", r.Method, r.URL.Host+r.URL.Path, file))
				}
			} else {
				answer = doRequest(r, dir, file)
				if cached {
					set(answer, "क्यासबाट", &api.Boolean{Value: false})
					pruneCache(dir, maxCached)
				}
			}
			a.Post(func() {
				inflight.Add(-1)
				a.handle(fn, answer)
			})
		}()
		return api.Nil
	})
}

// maxCached is how many cached answers a जाल cache keeps.
const maxCached = 60

// cacheName is the file name of a request's cached answer: a hash of the
// method, address and body, with the extension of the फाइल asked for.
func cacheName(r *http.Request, file string) string {
	h := sha256.New()
	io.WriteString(h, r.Method+"\n"+r.URL.String()+"\n")
	if r.GetBody != nil {
		if b, err := r.GetBody(); err == nil {
			io.Copy(h, b)
			b.Close()
		}
	}
	return "c-" + hex.EncodeToString(h.Sum(nil))[:32] + filepath.Ext(file)
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Size() > 0
}

// pruneCache removes the least recently used files beyond keep.
func pruneCache(dir string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) <= keep {
		return
	}
	type f struct {
		name string
		t    time.Time
	}
	var files []f
	for _, e := range entries {
		if info, err := e.Info(); err == nil && !e.IsDir() {
			files = append(files, f{e.Name(), info.ModTime()})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].t.Before(files[j].t) })
	for i := 0; i < len(files)-keep; i++ {
		os.Remove(filepath.Join(dir, files[i].name))
	}
}

// registerStream adds जाल.धारा: a request whose answer arrives in pieces
// (Server-Sent Events, as OpenAI-style chat APIs send with "stream": true).
//
//	जाल.धारा(अनुरोध, काम(टुक्रा) … सकियो, काम(जवाफ) … सकियो)
//
// टुक्रा is each `data:` event parsed from JSON (or text if it isn't JSON),
// in order, each on the रत्न goroutine like a tap; the screen rebuilds after
// each. "[DONE]" is not passed on. जवाफ comes last: {स्थिति} on success, or
// {स्थिति, शरीर, डेटा, त्रुटि} as for पठाउ when the server refused.
func registerStream() {
	api.RegisterNative(netModule, "धारा", func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, "जाल.धारा", args, 3, 3); err != nil {
			return err
		}
		req, ok := args[0].(*api.Hash)
		if !ok {
			return api.NewError(line, "जाल.धारा को पहिलो मान अनुरोधको शब्दकोश हुनुपर्छ, %s होइन", args[0].Type())
		}
		if err := wantFunc(line, "जाल.धारा", args[1]); err != nil {
			return err
		}
		if err := wantFunc(line, "जाल.धारा", args[2]); err != nil {
			return err
		}
		currentMu.Lock()
		a := current
		currentMu.Unlock()
		if a == nil {
			return api.NewError(line, "जाल.धारा रूप.चलाउ पछि मात्र (बटन आदिको काम भित्रबाट) बोलाउनुस्")
		}
		r, _, err := buildRequest(req)
		if err != nil {
			return api.NewError(line, "जाल.धारा: %s", err)
		}
		r.Header.Set("Accept", "text/event-stream")
		onPiece, onDone := args[1], args[2]
		inflight.Add(1)
		go func() {
			answer := doStream(r, func(piece api.Object) {
				a.Post(func() { a.handle(onPiece, piece) })
			})
			a.Post(func() {
				inflight.Add(-1)
				a.handle(onDone, answer)
			})
		}()
		return api.Nil
	})
}

// doStream reads a Server-Sent Events answer and emits each data event.
func doStream(r *http.Request, emit func(api.Object)) *api.Hash {
	answer := api.NewHash()
	put := func(k string, v api.Object) { answer.Set(&api.String{Value: k}, v) }
	client := &http.Client{Timeout: 5 * time.Minute} // long answers stream slowly
	res, err := client.Do(r)
	if err != nil {
		put("स्थिति", &api.Integer{Value: 0})
		put("त्रुटि", &api.String{Value: "जडान भएन: " + err.Error()})
		return answer
	}
	defer res.Body.Close()
	put("स्थिति", &api.Integer{Value: int64(res.StatusCode)})
	if res.StatusCode < 200 || res.StatusCode > 299 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		put("शरीर", &api.String{Value: string(b)})
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.UseNumber()
		if v, err := decode(dec); err == nil {
			put("डेटा", v)
		}
		put("त्रुटि", &api.String{Value: fmt.Sprintf("सर्भरले स्थिति %d फर्कायो", res.StatusCode)})
		if NetLog != nil {
			NetLog(fmt.Sprintf("%s %s → %d (धारा)", r.Method, r.URL.Host+r.URL.Path, res.StatusCode))
		}
		return answer
	}
	sc := bufio.NewScanner(res.Body)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	pieces := 0
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data:") {
			continue // comments, event names, blank separators
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" || data == "[DONE]" {
			continue
		}
		dec := json.NewDecoder(strings.NewReader(data))
		dec.UseNumber()
		v, err := decode(dec)
		if err != nil {
			v = &api.String{Value: data}
		}
		pieces++
		emit(v)
	}
	if err := sc.Err(); err != nil {
		put("त्रुटि", &api.String{Value: "धारा बीचमै टुट्यो: " + err.Error()})
	}
	if NetLog != nil {
		NetLog(fmt.Sprintf("%s %s → %d (धारा, %d टुक्रा)", r.Method, r.URL.Host+r.URL.Path, res.StatusCode, pieces))
	}
	return answer
}

// buildRequest turns the रत्न अनुरोध into an http.Request (on the रत्न
// goroutine: it reads रत्न values).
func buildRequest(req *api.Hash) (*http.Request, string, error) {
	url := ""
	if v, ok := get(req, "ठेगाना"); ok {
		url = api.Display(v)
	}
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		return nil, "", fmt.Errorf("ठेगाना http:// वा https:// बाट सुरु हुनुपर्छ")
	}
	var body io.Reader
	contentType := ""
	if v, ok := get(req, "शरीर"); ok {
		switch v.(type) {
		case *api.Hash, *api.Array:
			var buf bytes.Buffer
			if err := encode(&buf, v); err != nil {
				return nil, "", fmt.Errorf("शरीर JSON मा बदल्न सकिएन: %s", err)
			}
			body, contentType = &buf, "application/json"
		default:
			body, contentType = strings.NewReader(api.Display(v)), "text/plain; charset=utf-8"
		}
	}
	if v, ok := get(req, "फाराम"); ok {
		form, ok := v.(*api.Hash)
		if !ok {
			return nil, "", fmt.Errorf("फाराम शब्दकोश हुनुपर्छ")
		}
		buf, ct, err := multipartBody(form)
		if err != nil {
			return nil, "", err
		}
		body, contentType = buf, ct
	}
	method := "GET"
	if body != nil {
		method = "POST"
	}
	if v, ok := get(req, "विधि"); ok {
		method = strings.ToUpper(api.Display(v))
	}
	r, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, "", err
	}
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	if v, ok := get(req, "टाउको"); ok {
		h, ok := v.(*api.Hash)
		if !ok {
			return nil, "", fmt.Errorf("टाउको शब्दकोश हुनुपर्छ")
		}
		for _, k := range h.Order {
			p := h.Pairs[k]
			r.Header.Set(api.Display(p.Key), api.Display(p.Value))
		}
	}
	file := ""
	if v, ok := get(req, "फाइल"); ok {
		file = filepath.Base(api.Display(v)) // a name, never a path elsewhere
	}
	return r, file, nil
}

// audioTypes are the media types of common audio files, which the system's
// table may not know (Android has no mime.types file).
var audioTypes = map[string]string{
	".ogg": "audio/ogg", ".opus": "audio/ogg", ".wav": "audio/wav",
	".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".flac": "audio/flac",
}

// multipartBody encodes a फाराम: text fields, and files given as {फाइल: path}.
func multipartBody(form *api.Hash) (*bytes.Buffer, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, k := range form.Order {
		p := form.Pairs[k]
		name := api.Display(p.Key)
		if fh, ok := p.Value.(*api.Hash); ok {
			fv, ok := get(fh, "फाइल")
			if !ok {
				return nil, "", fmt.Errorf("फाराम.%s: फाइल चाहिन्छ ({फाइल: …})", name)
			}
			path := api.Display(fv)
			data, err := os.ReadFile(path)
			if err != nil {
				return nil, "", fmt.Errorf("फाराम.%s: फाइल पढ्न सकिएन: %s", name, path)
			}
			ct := audioTypes[strings.ToLower(filepath.Ext(path))]
			if ct == "" {
				ct = mime.TypeByExtension(filepath.Ext(path))
			}
			if ct == "" {
				ct = "application/octet-stream"
			}
			h := make(map[string][]string)
			h["Content-Disposition"] = []string{fmt.Sprintf(`form-data; name=%q; filename=%q`, name, filepath.Base(path))}
			h["Content-Type"] = []string{ct}
			part, err := w.CreatePart(h)
			if err != nil {
				return nil, "", err
			}
			part.Write(data)
			continue
		}
		if err := w.WriteField(name, api.Display(p.Value)); err != nil {
			return nil, "", err
		}
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return &buf, w.FormDataContentType(), nil
}

// doRequest runs on its own goroutine. It builds the जवाफ from Go values
// only; the शब्दकोश is new and not shared until it is posted.
func doRequest(r *http.Request, dir, file string) *api.Hash {
	answer := api.NewHash()
	put := func(k string, v api.Object) { answer.Set(&api.String{Value: k}, v) }
	logLine := func(s string) {
		if NetLog != nil {
			NetLog(fmt.Sprintf("%s %s → %s", r.Method, r.URL.Host+r.URL.Path, s))
		}
	}
	res, err := netClient.Do(r)
	if err != nil {
		put("स्थिति", &api.Integer{Value: 0})
		put("त्रुटि", &api.String{Value: "जडान भएन: " + err.Error()})
		logLine("त्रुटि")
		return answer
	}
	defer res.Body.Close()
	put("स्थिति", &api.Integer{Value: int64(res.StatusCode)})
	ok := res.StatusCode >= 200 && res.StatusCode < 300

	if file != "" && ok {
		path := filepath.Join(dir, file)
		if err := saveBody(res.Body, path); err != nil {
			put("त्रुटि", &api.String{Value: "फाइल लेख्न सकिएन: " + err.Error()})
			logLine("फाइल त्रुटि")
			return answer
		}
		put("फाइल", &api.String{Value: path})
		logLine(fmt.Sprintf("%d, फाइल %s", res.StatusCode, file))
		return answer
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		put("त्रुटि", &api.String{Value: "जवाफ पढ्न सकिएन: " + err.Error()})
		return answer
	}
	put("शरीर", &api.String{Value: string(b)})
	if strings.Contains(res.Header.Get("Content-Type"), "json") {
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.UseNumber()
		if v, err := decode(dec); err == nil {
			put("डेटा", v)
		}
	}
	if !ok {
		put("त्रुटि", &api.String{Value: fmt.Sprintf("सर्भरले स्थिति %d फर्कायो", res.StatusCode)})
	}
	logLine(fmt.Sprint(res.StatusCode))
	return answer
}

// saveBody writes the body to path atomically, so a player never reads a
// half-written file.
func saveBody(body io.Reader, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, io.LimitReader(body, 64<<20)); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
