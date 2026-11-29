package assets

import (
	"image/color"
	"image/png"
	"os"
	"testing"
)

func TestFolderPlus(t *testing.T) {
	for _, n := range []string{"folder-plus", "npc-export"} {
		img := IconTinted(n, 32, color.NRGBA{224, 224, 224, 255})
		if img == nil {
			t.Fatalf("%s nil", n)
		}
		f, _ := os.Create("../build/" + n + ".png")
		png.Encode(f, img)
		f.Close()
	}
}
