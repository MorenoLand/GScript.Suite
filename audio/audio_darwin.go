//go:build darwin

package audio

import (
	"os"
	"os/exec"
)

func play(data []byte, rate float64) {
	f, err := os.CreateTemp("", "gsuite2-*.wav")
	if err != nil {
		return
	}
	name := f.Name()
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(name)
		return
	}
	f.Close()
	go func() {
		cmd := exec.Command("afplay", name)
		_ = cmd.Run()
		_ = os.Remove(name)
	}()
}
