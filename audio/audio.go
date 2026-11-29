// Package audio plays embedded WAV sounds using the host platform.
package audio

import (
	"path"
	"strings"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

// Play plays a sound from the embedded sounds directory. Missing sounds are
// ignored.
func Play(name string) {
	PlayRate(name, 1)
}

// PlayRate plays a sound with a playback rate. Platforms that cannot change the
// rate ignore it.
func PlayRate(name string, rate float64) {
	if name == "" {
		return
	}
	if !strings.Contains(name, ".") {
		name += ".wav"
	}
	candidates := []string{name, "sounds/" + name}
	if !strings.HasPrefix(name, "sounds/") {
		candidates = append(candidates, "sounds/"+path.Base(name))
	}
	for _, cand := range candidates {
		if data, err := assets.Read(cand); err == nil && len(data) > 0 {
			play(data, rate)
			return
		}
	}
}
