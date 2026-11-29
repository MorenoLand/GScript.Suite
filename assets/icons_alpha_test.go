package assets

import (
	"image/color"
	"image/png"
	"os"
	"testing"
)

func TestIconAlphaCoverage(t *testing.T) {
	col := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	for _, size := range []int{16, 32, 128} {
		for _, name := range []string{"file", "folder-open", "plus", "save"} {
			img := IconTinted(name, size, col)
			if img == nil {
				t.Fatalf("%s@%d nil", name, size)
			}
			opaque := 0
			for y := 0; y < size; y++ {
				for x := 0; x < size; x++ {
					if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
						opaque++
					}
				}
			}
			frac := float64(opaque) / float64(size*size)
			t.Logf("%s@%d opaque=%.2f", name, size, frac)
			if frac > 0.98 {
				t.Fatalf("%s@%d is a solid block", name, size)
			}
			if size == 32 {
				_ = os.MkdirAll("../build/icons32", 0o755)
				f, _ := os.Create("../build/icons32/" + name + ".png")
				if f != nil {
					_ = png.Encode(f, img)
					f.Close()
				}
			}
		}
	}
}
