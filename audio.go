package rup

import (
	"os"
	"sync"
	"time"

	"ratna/api"
)

// आवाज (sound): play an audio file (MP3, WAV, OGG …) saved by जाल.
//
//	आवाज = "आवाज" ल्याउ
//	आवाज.बजाउ(जवाफ.फाइल)     start playing (returns at once)
//	आवाज.बन्द()              stop (not रोक: that is the keyword "break")
//	आवाज.बज्दैछ?()           सही while sound is playing
//	आवाज.प्रगति()            how far it has played, ०.० … १.० (० if unknown)
//
// While sound plays the screen rebuilds about six times a second, and once
// more when it ends, so a दृश्य that reads बज्दैछ? and प्रगति follows the
// sound: a play button can turn into a stop button and back by itself.
//
// Android: layer 3, android.media.MediaPlayer through JNI (audio_android.go):
// the length comes from MediaPlayer.getDuration. Computers: the system's
// command-line player (audio_desktop.go); it ends when the player exits.
// Headless runs record the call instead of playing.
const audioModule = "आवाज"

// player is one platform's sound output. Play starts the file and returns
// its length (० if unknown) and, if the platform can tell, a channel that
// closes when the sound ends.
type player interface {
	Play(path string) (length time.Duration, done <-chan struct{}, err error)
	Stop() error
}

var audio player = newPlatformPlayer()

// AudioLog, if set, replaces playing: the headless runner prints the file
// instead of making noise.
var AudioLog func(line string)

type loggingPlayer struct{}

func (loggingPlayer) Play(path string) (time.Duration, <-chan struct{}, error) {
	AudioLog("बज्यो: " + path)
	done := make(chan struct{})
	close(done) // headless sound ends at once
	return 0, done, nil
}

func (loggingPlayer) Stop() error {
	AudioLog("रोकियो")
	return nil
}

func activePlayer() player {
	if AudioLog != nil {
		return loggingPlayer{}
	}
	return audio
}

// playback tracks the sound that is playing now.
var playback struct {
	mu      sync.Mutex
	gen     int // which Play this is; a newer Play or a Stop ends the older one
	playing bool
	start   time.Time
	length  time.Duration
}

// startTracking follows one Play until it ends, redrawing as it goes.
func startTracking(length time.Duration, done <-chan struct{}) {
	playback.mu.Lock()
	playback.gen++
	gen := playback.gen
	playback.playing, playback.start, playback.length = true, time.Now(), length
	playback.mu.Unlock()

	go func() {
		var timeout <-chan time.Time
		if length > 0 {
			timeout = time.After(length + 150*time.Millisecond)
		}
		if done == nil && length <= 0 {
			timeout = time.After(time.Minute) // nothing tells us: give up eventually
		}
		tick := time.NewTicker(160 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-done:
			case <-timeout:
			case <-tick.C:
				redraw() // move the progress bar
				continue
			}
			break
		}
		playback.mu.Lock()
		if playback.gen == gen {
			playback.playing = false
		}
		playback.mu.Unlock()
		redraw() // the play button comes back
	}()
}

func stopTracking() {
	playback.mu.Lock()
	playback.gen++
	playback.playing = false
	playback.mu.Unlock()
}

func isPlaying() bool {
	playback.mu.Lock()
	defer playback.mu.Unlock()
	return playback.playing
}

func playProgress() float64 {
	playback.mu.Lock()
	defer playback.mu.Unlock()
	if !playback.playing || playback.length <= 0 {
		return 0
	}
	p := float64(time.Since(playback.start)) / float64(playback.length)
	if p > 1 {
		p = 1
	}
	return p
}

func registerAudio() {
	api.RegisterNative(audioModule, "बजाउ", func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, "आवाज.बजाउ", args, 1, 1); err != nil {
			return err
		}
		path := api.Display(args[0])
		if _, err := os.Stat(path); err != nil {
			return api.NewError(line, "आवाज.बजाउ: फाइल भेटिएन: %s", path)
		}
		length, done, err := activePlayer().Play(path)
		if err != nil {
			return api.NewError(line, "आवाज बजाउन सकिएन: %s", err)
		}
		startTracking(length, done)
		return api.Nil
	})
	api.RegisterNative(audioModule, "बन्द", func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, "आवाज.बन्द", args, 0, 0); err != nil {
			return err
		}
		stopTracking()
		if err := activePlayer().Stop(); err != nil {
			return api.NewError(line, "आवाज रोक्न सकिएन: %s", err)
		}
		return api.Nil
	})
	api.RegisterNative(audioModule, "बज्दैछ?", func(c api.Caller, line int, args ...api.Object) api.Object {
		return &api.Boolean{Value: isPlaying()}
	})
	api.RegisterNative(audioModule, "प्रगति", func(c api.Caller, line int, args ...api.Object) api.Object {
		return &api.Float{Value: playProgress()}
	})
}
