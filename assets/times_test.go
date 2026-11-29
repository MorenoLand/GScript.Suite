package assets

import (
	"image/color"
	"testing"
)

func TestTimesAlpha(t *testing.T) {
	img := IconTinted("times", 32, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	opaque := 0
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				opaque++
			}
		}
	}
	t.Logf("times opaque=%d/1024", opaque)
}
