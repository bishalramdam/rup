package rup

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"ratna/api"
)

// माइक (microphone): record a short sound, for example a voice sample.
//
//	माइक = "माइक" ल्याउ
//	ज = माइक.सुरु("नमुना.wav")    start; ज = {सुरु: सही} or {सुरु: गलत, कारण: "…"}
//	माइक.स्तर()                   loudness now, ०.० … १.० (for a level meter)
//	माइक.सेकेन्ड()                 seconds recorded so far
//	फाइल = माइक.बन्द()            stop; the recorded WAV file's path (or खाली)
//
// (बन्द, not रोक: रोक is the keyword "break".) While recording, the screen
// rebuilds about ten times a second, so a दृश्य that shows स्तर and सेकेन्ड
// moves live.
//
// The recording is WAV: 16-bit mono PCM at 44.1 kHz, which every Android
// phone can record and every API reads. (Android's own Ogg/Opus and AAC
// files were rejected by the voice-clone API as "not valid audio".) Raw
// samples also give the loudness for the meter.
//
// Android: layer 3, android.media.AudioRecord through JNI; the first सुरु
// asks for the microphone permission (mic_android.go). Computers: ffmpeg
// streams raw samples (mic_desktop.go). Headless (ratna-rup --mic FILE):
// FILE is "recorded".
const micModule = "माइक"

const (
	sampleRate = 44100
	maxSeconds = 30 // stop keeping samples after this
)

type recorder interface {
	// Start begins recording to path. If it can't (yet), ok is false and
	// reason says why in Nepali, e.g. that permission was just asked for.
	Start(path string) (ok bool, reason string)
	// Stop ends the recording and returns its file.
	Stop() (string, error)
	Level() float64   // ०…१
	Seconds() float64 // so far
}

// pcmSource is a platform's raw microphone: 16-bit little-endian mono PCM
// at sampleRate. read blocks until some samples arrive.
type pcmSource interface {
	open() (ok bool, reason string) // on the रत्न goroutine
	beginThread()                   // on the reading goroutine, before read
	read(buf []byte) (int, error)
	close() // on the reading goroutine, after the last read
}

// pcmRecorder turns a pcmSource into a recorder: a reading goroutine
// collects samples and tracks the loudness; Stop writes the WAV file.
type pcmRecorder struct {
	src pcmSource

	mu      sync.Mutex
	path    string
	data    []byte
	level   float64
	started time.Time
	done    chan struct{}
	stop    atomic.Bool
}

func (r *pcmRecorder) Start(path string) (bool, string) {
	r.mu.Lock()
	if r.done != nil {
		r.mu.Unlock()
		return false, "रेकर्ड भइरहेको छ"
	}
	r.mu.Unlock()
	if ok, reason := r.src.open(); !ok {
		return false, reason
	}
	r.mu.Lock()
	r.path, r.data, r.level, r.started = path, nil, 0, time.Now()
	r.done = make(chan struct{})
	r.stop.Store(false)
	done := r.done
	r.mu.Unlock()

	go func() {
		defer close(done)
		r.src.beginThread()
		defer r.src.close()
		buf := make([]byte, 4096)
		lastTick := time.Now()
		for !r.stop.Load() {
			n, err := r.src.read(buf)
			if err != nil {
				return
			}
			r.add(buf[:n&^1])
			if time.Since(lastTick) > 90*time.Millisecond { // move the meter
				lastTick = time.Now()
				redraw()
			}
		}
	}()
	return true, ""
}

// add keeps samples (up to maxSeconds) and updates the loudness: the peak
// of this chunk, falling back slowly like a real level meter.
func (r *pcmRecorder) add(chunk []byte) {
	peak := 0.0
	for i := 0; i+1 < len(chunk); i += 2 {
		v := float64(int16(binary.LittleEndian.Uint16(chunk[i:]))) / 32768
		if v < 0 {
			v = -v
		}
		if v > peak {
			peak = v
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.data) < sampleRate*2*maxSeconds {
		r.data = append(r.data, chunk...)
	}
	if peak > r.level {
		r.level = peak
	} else {
		r.level = r.level*0.8 + peak*0.2
	}
}

func (r *pcmRecorder) Stop() (string, error) {
	r.mu.Lock()
	done := r.done
	r.mu.Unlock()
	if done == nil {
		return "", fmt.Errorf("रेकर्ड सुरु भएको थिएन")
	}
	r.stop.Store(true)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.done = nil
	if len(r.data) < sampleRate*2/2 { // under half a second: nothing useful
		return "", fmt.Errorf("धेरै छोटो")
	}
	if err := writeWAV(r.path, r.data); err != nil {
		return "", err
	}
	return r.path, nil
}

func (r *pcmRecorder) Level() float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.done == nil {
		return 0
	}
	return r.level
}

// levelAtStop is the last measured level, even after the reader ended.
func (r *pcmRecorder) levelAtStop() float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.level
}

func (r *pcmRecorder) Seconds() float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return float64(len(r.data)) / (sampleRate * 2)
}

// writeWAV writes 16-bit mono PCM samples as a WAV file, atomically.
func writeWAV(path string, pcm []byte) error {
	var h [44]byte
	copy(h[0:], "RIFF")
	binary.LittleEndian.PutUint32(h[4:], uint32(36+len(pcm)))
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)           // fmt chunk size
	binary.LittleEndian.PutUint16(h[20:], 1)            // PCM
	binary.LittleEndian.PutUint16(h[22:], 1)            // mono
	binary.LittleEndian.PutUint32(h[24:], sampleRate)   // samples per second
	binary.LittleEndian.PutUint32(h[28:], sampleRate*2) // bytes per second
	binary.LittleEndian.PutUint16(h[32:], 2)            // bytes per sample
	binary.LittleEndian.PutUint16(h[34:], 16)           // bits per sample
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], uint32(len(pcm)))
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(h[:], pcm...), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// redraw asks the running app to rebuild its screen soon (from any
// goroutine).
func redraw() {
	currentMu.Lock()
	a := current
	currentMu.Unlock()
	if a != nil {
		a.Post(func() { a.dirty = true })
	}
}

var mic recorder = &pcmRecorder{src: newPlatformSource()}

// MicFile, when set, makes the microphone "record" this file: for headless
// runs, where there is no microphone. MicLog gets one line per action.
var (
	MicFile string
	MicLog  func(line string)
)

// fakeRecorder is the headless microphone.
type fakeRecorder struct {
	path    string
	started time.Time
}

func (f *fakeRecorder) Start(path string) (bool, string) {
	if MicFile == "" {
		return false, "माइक छैन: झ्याल बिना चलाउँदा --mic फाइल दिनुहोस्"
	}
	f.path, f.started = path, time.Now()
	MicLog("रेकर्ड सुरु: " + filepath.Base(path))
	return true, ""
}

func (f *fakeRecorder) Stop() (string, error) {
	if f.path == "" {
		return "", fmt.Errorf("रेकर्ड सुरु भएको थिएन")
	}
	src, err := os.Open(MicFile)
	if err != nil {
		return "", err
	}
	defer src.Close()
	dst, err := os.Create(f.path)
	if err != nil {
		return "", err
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		return "", err
	}
	MicLog("रेकर्ड बन्द: " + filepath.Base(f.path) + " (" + filepath.Base(MicFile) + " बाट)")
	p := f.path
	f.path = ""
	return p, nil
}

func (f *fakeRecorder) Level() float64 {
	if f.path == "" {
		return 0
	}
	return 0.5
}

func (f *fakeRecorder) Seconds() float64 {
	if f.path == "" {
		return 0
	}
	return 4 // a typical sample, so meters and timers show something
}

var headlessMic = &fakeRecorder{}

func activeMic() recorder {
	if MicLog != nil { // headless
		return headlessMic
	}
	return mic
}

func registerMic() {
	api.RegisterNative(micModule, "सुरु", func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, "माइक.सुरु", args, 1, 1); err != nil {
			return err
		}
		dir, err := storeDir()
		if err != nil {
			return api.NewError(line, "माइक: फोल्डर भेटिएन: %s", err)
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return api.NewError(line, "माइक: %s", err)
		}
		path := filepath.Join(dir, filepath.Base(api.Display(args[0])))
		ok, reason := activeMic().Start(path)
		out := api.NewHash()
		set(out, "सुरु", &api.Boolean{Value: ok})
		if !ok {
			set(out, "कारण", &api.String{Value: reason})
		}
		return out
	})
	api.RegisterNative(micModule, "बन्द", func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, "माइक.बन्द", args, 0, 0); err != nil {
			return err
		}
		path, err := activeMic().Stop()
		if err != nil {
			return api.Nil // nothing was recording, or it was too short
		}
		return &api.String{Value: path}
	})
	api.RegisterNative(micModule, "स्तर", func(c api.Caller, line int, args ...api.Object) api.Object {
		return &api.Float{Value: activeMic().Level()}
	})
	api.RegisterNative(micModule, "सेकेन्ड", func(c api.Caller, line int, args ...api.Object) api.Object {
		return &api.Integer{Value: int64(activeMic().Seconds())}
	})
}
