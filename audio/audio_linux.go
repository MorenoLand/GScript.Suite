//go:build linux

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
	players := [][]string{
		{"paplay", name},
		{"aplay", "-q", name},
		{"ffplay", "-nodisp", "-autoexit", "-loglevel", "quiet", name},
	}
	for _, args := range players {
		cmd := exec.Command(args[0], args[1:]...)
		if err := cmd.Start(); err == nil {
			go func() {
				_ = cmd.Wait()
				_ = os.Remove(name)
			}()
			return
		}
	}
	_ = os.Remove(name)
}
