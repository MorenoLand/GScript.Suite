//go:build !windows && !js && !linux && !darwin

package audio

func play(data []byte, rate float64) {}
