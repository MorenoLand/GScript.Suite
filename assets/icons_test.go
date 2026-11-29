package assets

import "testing"

func TestIconsRender(t *testing.T) {
	for _, name := range []string{"file", "folder-open", "book", "save", "save-as", "save-all"} {
		img := Icon(name, 32)
		if img == nil {
			t.Fatalf("icon %s did not render", name)
		}
		opaque := false
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
					opaque = true
				}
			}
		}
		if !opaque {
			t.Fatalf("icon %s rendered empty", name)
		}
	}
}
