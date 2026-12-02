package rup

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func filepathJoin(a, b string) string { return filepath.Join(a, b) }

// A fake TTS server: checks the key and the JSON body, answers with "audio".
func fakeTTS(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer good" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(401)
			io.WriteString(w, `{"error":{"code":"bad_key","message":"कुञ्जी मिलेन"}}`)
			return
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["input"] != "नमस्ते" {
			t.Errorf("server got body %v (%v)", body, err)
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		io.WriteString(w, "ID3-fake-mp3")
	}))
}

const ttsApp = `रूप = "रूप" ल्याउ
जाल = "जाल" ल्याउ
आवाज = "आवाज" ल्याउ
अवस्था = {सन्देश: "सुरु"}
काम सुनियो(ज)
  ज.स्थिति == २०० भने
    आवाज.बजाउ(ज.फाइल)
    अवस्था.सन्देश = "ठीक"
    फर्काउ
  सकियो
  अवस्था.सन्देश = "स्थिति #{ज.स्थिति}: #{ज.डेटा.error.message}"
सकियो
काम बोल(कुञ्जी)
  जाल.पठाउ({ठेगाना: "URL", टाउको: {"Authorization": "Bearer " + कुञ्जी},
    शरीर: {input: "नमस्ते"}, फाइल: "boli.mp3"}, सुनियो)
सकियो
काम दृश्य()
  रूप.ठाडो([
    रूप.बटन("ठीक कुञ्जी", काम() बोल("good") सकियो),
    रूप.बटन("गलत कुञ्जी", काम() बोल("bad") सकियो),
    रूप.पाठ(अवस्था.सन्देश)
  ])
सकियो
रूप.चलाउ("t", दृश्य)`

func TestNetAndAudio(t *testing.T) {
	freshStore()
	srv := fakeTTS(t)
	defer srv.Close()
	var played []string
	AudioLog = func(s string) { played = append(played, s) }
	defer func() { AudioLog = nil }()

	h, code := OpenHeadless(strings.Replace(ttsApp, "URL", srv.URL, 1), "")
	if code != 0 {
		t.Fatal("program failed")
	}
	if err := h.Tap("ठीक कुञ्जी"); err != nil {
		t.Fatal(err)
	}
	if got := texts(h.App.tree)[0]; got != "ठीक" {
		t.Fatalf("after a good request: %q, red screen %q", got, h.Err())
	}
	if len(played) != 1 || !strings.HasSuffix(played[0], "boli.mp3") {
		t.Fatalf("played %v", played)
	}
	b, _ := os.ReadFile(filepathOf(played[0]))
	if string(b) != "ID3-fake-mp3" {
		t.Fatalf("saved file holds %q", b)
	}

	if err := h.Tap("गलत कुञ्जी"); err != nil {
		t.Fatal(err)
	}
	if got := texts(h.App.tree)[0]; got != "स्थिति ४०१: कुञ्जी मिलेन" {
		t.Fatalf("after a bad key: %q", got)
	}
}

func filepathOf(logLine string) string { return strings.TrimPrefix(logLine, "बज्यो: ") }

func TestNetFailureIsAnAnswer(t *testing.T) {
	freshStore()
	h, code := OpenHeadless(`रूप = "रूप" ल्याउ
जाल = "जाल" ल्याउ
अवस्था = {स: "सुरु"}
काम दृश्य()
  रूप.ठाडो([
    रूप.बटन("जाऊ", काम() जाल.पठाउ({ठेगाना: "http://127.0.0.1:1/"}, काम(ज) अवस्था.स = "स्थिति #{ज.स्थिति}" सकियो) सकियो),
    रूप.पाठ(अवस्था.स)
  ])
सकियो
रूप.चलाउ("t", दृश्य)`, "")
	if code != 0 {
		t.Fatal("program failed")
	}
	if err := h.Tap("जाऊ"); err != nil {
		t.Fatal(err)
	}
	if got := texts(h.App.tree)[0]; got != "स्थिति ०" {
		t.Fatalf("a dead address should answer with स्थिति ०, got %q", got)
	}
}

func TestNetNeedsRunningApp(t *testing.T) {
	setCurrent(nil)
	if Run(`जाल = "जाल" ल्याउ
जाल.पठाउ({ठेगाना: "https://x"}, काम(ज) १ सकियो)`, "") == 0 {
		t.Fatal("पठाउ before चलाउ should be an error")
	}
}

// फाराम sends text fields and files as multipart; छनोट and the headless माइक
// work; समय.आज is an ISO date.
func TestCloneFormFlow(t *testing.T) {
	freshStore()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("not multipart: %v", err)
		}
		f, fh, err := r.FormFile("sample")
		if err != nil {
			t.Fatalf("no sample file: %v", err)
		}
		b, _ := io.ReadAll(f)
		if string(b) != "OggS-fake" || fh.Header.Get("Content-Type") != "audio/ogg" {
			t.Errorf("sample %q, type %q", b, fh.Header.Get("Content-Type"))
		}
		if r.FormValue("consent_signed_by") != "राम" || r.FormValue("consent_date") != "2026-12-02" {
			t.Errorf("fields: %v", r.MultipartForm.Value)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(202)
		io.WriteString(w, `{"id":"voice_1","status":"ready"}`)
	}))
	defer srv.Close()

	sample := filepathJoin(t.TempDir(), "sample.ogg")
	os.WriteFile(sample, []byte("OggS-fake"), 0o600)
	MicFile = sample
	MicLog = func(string) {}
	defer func() { MicFile, MicLog = "", nil }()
	saved := now
	now = func() time.Time { return time.Date(2026, 12, 2, 10, 0, 0, 0, time.Local) }
	defer func() { now = saved }()

	h, code := OpenHeadless(strings.Replace(`रूप = "रूप" ल्याउ
जाल = "जाल" ल्याउ
माइक = "माइक" ल्याउ
समय = "समय" ल्याउ
अवस्था = {नमुना: "", ठीक: गलत, id: "छैन"}
काम पठाउ()
  जाल.पठाउ({ठेगाना: "URL", फाराम: {name: "x", sample: {फाइल: अवस्था.नमुना},
    consent_signed_by: "राम", consent_date: समय.आज()}}, काम(ज) अवस्था.id = ज.डेटा.id सकियो)
सकियो
काम दृश्य()
  रूप.ठाडो([
    रूप.बटन("सुरु", काम() माइक.सुरु("n.ogg") सकियो),
    रूप.बटन("बन्द", काम() अवस्था.नमुना = माइक.बन्द() सकियो),
    रूप.छनोट("अनुमति", अवस्था.ठीक, काम(म) अवस्था.ठीक = म सकियो),
    रूप.बटन("पठाउ", पठाउ),
    रूप.पाठ(अवस्था.id)
  ])
सकियो
रूप.चलाउ("t", दृश्य)`, "URL", srv.URL, 1), "")
	if code != 0 {
		t.Fatal("program failed")
	}
	for _, label := range []string{"सुरु", "बन्द", "अनुमति", "पठाउ"} {
		if err := h.Tap(label); err != nil {
			t.Fatal(err)
		}
	}
	if !strings.Contains(h.Outline(), `छनोट ☑ "अनुमति"`) {
		t.Errorf("the check box should be ticked:\n%s", h.Outline())
	}
	if got := texts(h.App.tree)[0]; got != "voice_1" {
		t.Fatalf("clone id %q, red screen %q", got, h.Err())
	}
}

// The same request is answered from the cache; a different body asks again.
func TestNetCache(t *testing.T) {
	freshStore()
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		io.WriteString(w, "mp3-"+r.URL.Path)
	}))
	defer srv.Close()
	h, code := OpenHeadless(strings.Replace(`रूप = "रूप" ल्याउ
जाल = "जाल" ल्याउ
अवस्था = {स: "सुरु", पाठ: "क"}
काम जाऊ()
  जाल.पठाउ({ठेगाना: "URL", शरीर: {input: अवस्था.पाठ}, फाइल: "a.mp3", क्यास: सही},
    काम(ज) अवस्था.स = "#{ज.स्थिति} #{ज.क्यासबाट}" सकियो)
सकियो
काम दृश्य()
  रूप.ठाडो([रूप.बटन("जाऊ", जाऊ), रूप.बटन("बदल", काम() अवस्था.पाठ = "ख" सकियो), रूप.पाठ(अवस्था.स)])
सकियो
रूप.चलाउ("t", दृश्य)`, "URL", srv.URL, 1), "")
	if code != 0 {
		t.Fatal("program failed")
	}
	steps := []struct {
		tap, want string
		hits      int
	}{
		{"जाऊ", "२०० गलत", 1}, // miss: asks the server
		{"जाऊ", "२०० सही", 1}, // hit: no request
		{"बदल", "२०० सही", 1},
		{"जाऊ", "२०० गलत", 2}, // a different body: a miss
	}
	for _, s := range steps {
		h.Tap(s.tap)
		if got := texts(h.App.tree)[0]; got != s.want || hits != s.hits {
			t.Fatalf("after %s: %q with %d server hits, want %q with %d", s.tap, got, hits, s.want, s.hits)
		}
	}
}

// बज्दैछ? follows the sound: true while it plays, false once it ends.
func TestPlaybackTracking(t *testing.T) {
	startTracking(200*time.Millisecond, nil)
	if !isPlaying() {
		t.Fatal("should be playing")
	}
	time.Sleep(450 * time.Millisecond)
	if isPlaying() {
		t.Fatal("should have ended after its length")
	}
	done := make(chan struct{})
	startTracking(0, done)
	close(done) // the player says it ended
	time.Sleep(50 * time.Millisecond)
	if isPlaying() {
		t.Fatal("should end when the player says so")
	}
	startTracking(time.Hour, nil)
	stopTracking()
	if isPlaying() {
		t.Fatal("बन्द should end it at once")
	}
}

// जाल.धारा passes each SSE data event in order, skips [DONE], then जवाफ.
func TestNetStream(t *testing.T) {
	freshStore()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(403)
			io.WriteString(w, `{"error":{"message":"model_access_not_approved"}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fl := w.(http.Flusher)
		for _, piece := range []string{"नमस्", "ते, ", "संसार"} {
			io.WriteString(w, `data: {"choices":[{"delta":{"content":"`+piece+`"}}]}`+"\n\n")
			fl.Flush()
			time.Sleep(20 * time.Millisecond)
		}
		io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	h, code := OpenHeadless(strings.ReplaceAll(`रूप = "रूप" ल्याउ
जाल = "जाल" ल्याउ
अवस्था = {पाठ: "", अन्त्य: "", गन्ती: ०}
काम जाऊ(बाटो)
  अवस्था.पाठ = ""
  जाल.धारा({ठेगाना: "URL" + बाटो, शरीर: {stream: सही}},
    काम(ट)
      अवस्था.गन्ती += १
      अवस्था.पाठ = अवस्था.पाठ + ट.choices[०].delta.content
    सकियो,
    काम(ज) अवस्था.अन्त्य = "#{ज.स्थिति}" सकियो)
सकियो
काम दृश्य()
  रूप.ठाडो([रूप.बटन("ठीक", काम() जाऊ("/ok") सकियो), रूप.बटन("गलत", काम() जाऊ("/bad") सकियो),
    रूप.पाठ(अवस्था.पाठ), रूप.पाठ(अवस्था.अन्त्य), रूप.पाठ(अवस्था.गन्ती)])
सकियो
रूप.चलाउ("t", दृश्य)`, "URL", srv.URL), "")
	if code != 0 {
		t.Fatal("program failed")
	}
	h.Tap("ठीक")
	if got := strings.Join(texts(h.App.tree), "|"); got != "नमस्ते, संसार|२००|३" {
		t.Fatalf("stream: %q (red screen %q)", got, h.Err())
	}
	h.Tap("गलत")
	if got := strings.Join(texts(h.App.tree), "|"); got != "|४०३|३" {
		t.Fatalf("refused stream: %q", got)
	}
}
