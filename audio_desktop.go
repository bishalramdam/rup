//go:build !android

package rup

import (
	"errors"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// desktopPlayer plays sound with the computer's command-line player:
// afplay on macOS, ffplay or paplay elsewhere. The sound ends when the
// player exits; ffprobe, if present, gives the length for the progress bar.
type desktopPlayer struct {
	mu  sync.Mutex
	cmd *exec.Cmd
}

func newPlatformPlayer() player { return &desktopPlayer{} }

func (p *desktopPlayer) Play(path string) (time.Duration, <-chan struct{}, error) {
	p.Stop()
	var cmd *exec.Cmd
	switch {
	case runtime.GOOS == "darwin":
		cmd = exec.Command("afplay", path)
	case has("ffplay"):
		cmd = exec.Command("ffplay", "-nodisp", "-autoexit", "-loglevel", "quiet", path)
	case has("paplay"):
		cmd = exec.Command("paplay", path)
	default:
		return 0, nil, errors.New("यो कम्प्युटरमा आवाज बजाउने प्रोग्राम (afplay, ffplay, paplay) भेटिएन")
	}
	if err := cmd.Start(); err != nil {
		return 0, nil, err
	}
	p.mu.Lock()
	p.cmd = cmd
	p.mu.Unlock()
	done := make(chan struct{})
	go func() { cmd.Wait(); close(done) }()
	return probeLength(path), done, nil
}

func (p *desktopPlayer) Stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cmd != nil && p.cmd.Process != nil {
		p.cmd.Process.Kill()
	}
	p.cmd = nil
	return nil
}

// probeLength asks ffprobe for a file's length; 0 if it can't.
func probeLength(path string) time.Duration {
	if !has("ffprobe") {
		return 0
	}
	out, err := exec.Command("ffprobe", "-v", "quiet", "-show_entries", "format=duration", "-of", "csv=p=0", path).Output()
	if err != nil {
		return 0
	}
	sec, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	if err != nil {
		return 0
	}
	return time.Duration(sec * float64(time.Second))
}

func has(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
