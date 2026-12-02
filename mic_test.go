package rup

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// memSource is a microphone that plays back fixed PCM, then reports the end.
type memSource struct{ pcm []byte }

func (m *memSource) open() (bool, string) { return true, "" }
func (m *memSource) beginThread()         {}
func (m *memSource) close()               {}
func (m *memSource) read(buf []byte) (int, error) {
	if len(m.pcm) == 0 {
		return 0, io.EOF // the end of the "microphone": the reader stops
	}
	n := copy(buf, m.pcm)
	m.pcm = m.pcm[n:]
	return n, nil
}

var _ = errors.New

// One second of a loud square wave becomes a valid 44.1 kHz WAV file, and
// the meter shows it was loud.
func TestPCMRecorderWritesWAV(t *testing.T) {
	pcm := make([]byte, sampleRate*2)
	for i := 0; i < sampleRate; i++ {
		v := int16(16000)
		if i%100 < 50 {
			v = -16000
		}
		binary.LittleEndian.PutUint16(pcm[2*i:], uint16(v))
	}
	r := &pcmRecorder{src: &memSource{pcm: pcm}}
	path := filepath.Join(t.TempDir(), "n.wav")
	if ok, why := r.Start(path); !ok {
		t.Fatal(why)
	}
	for r.Seconds() < 0.99 {
		time.Sleep(time.Millisecond)
	}
	if lv := r.levelAtStop(); lv < 0.4 {
		t.Errorf("level %.2f for a loud signal", lv)
	}
	got, err := r.Stop()
	if err != nil || got != path {
		t.Fatalf("Stop: %q, %v", got, err)
	}
	b, _ := os.ReadFile(path)
	if string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" || string(b[36:40]) != "data" {
		t.Fatalf("not a WAV header: %q", b[:44])
	}
	if rate := binary.LittleEndian.Uint32(b[24:]); rate != sampleRate {
		t.Errorf("rate %d", rate)
	}
	if n := binary.LittleEndian.Uint32(b[40:]); int(n) != len(b)-44 || n != uint32(sampleRate*2) {
		t.Errorf("data size %d, file %d", n, len(b))
	}
}

func TestPCMRecorderTooShort(t *testing.T) {
	r := &pcmRecorder{src: &memSource{pcm: make([]byte, 1000)}}
	r.Start(filepath.Join(t.TempDir(), "n.wav"))
	for r.Seconds() == 0 {
		time.Sleep(time.Millisecond)
	}
	if _, err := r.Stop(); err == nil {
		t.Fatal("a tiny recording should be refused")
	}
}
