//go:build !android

package rup

import (
	"io"
	"os/exec"
	"runtime"
	"strconv"

	"gioui.org/io/event"
)

// ffmpegSource streams the default microphone as raw PCM through ffmpeg:
// avfoundation on macOS, pulse on Linux.
type ffmpegSource struct {
	cmd *exec.Cmd
	out io.ReadCloser
}

func newPlatformSource() pcmSource { return &ffmpegSource{} }

func (s *ffmpegSource) open() (bool, string) {
	if !has("ffmpeg") {
		return false, "यो कम्प्युटरमा रेकर्ड गर्न ffmpeg चाहिन्छ"
	}
	input := []string{"-f", "pulse", "-i", "default"}
	if runtime.GOOS == "darwin" {
		input = []string{"-f", "avfoundation", "-i", ":0"}
	}
	args := append([]string{"-hide_banner", "-loglevel", "error"}, input...)
	args = append(args, "-ac", "1", "-ar", strconv.Itoa(sampleRate), "-f", "s16le", "-")
	cmd := exec.Command("ffmpeg", args...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return false, err.Error()
	}
	if err := cmd.Start(); err != nil {
		return false, "ffmpeg सुरु भएन: " + err.Error()
	}
	s.cmd, s.out = cmd, out
	return true, ""
}

func (s *ffmpegSource) beginThread()                 {}
func (s *ffmpegSource) read(buf []byte) (int, error) { return s.out.Read(buf) }

func (s *ffmpegSource) close() {
	if s.cmd != nil && s.cmd.Process != nil {
		s.cmd.Process.Kill()
		s.cmd.Wait()
	}
	s.cmd, s.out = nil, nil
}

// platformViewEvent handles window events only some platforms have.
func platformViewEvent(e event.Event) {}
