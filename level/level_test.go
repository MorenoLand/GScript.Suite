package level

import (
	"testing"
)

func TestBundledLevelDecode(t *testing.T) {
	ed, err := OpenBundled("onlinestartlocal.nw")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]int{}
	for _, tile := range ed.Level.Layers[0].Tiles {
		seen[tile]++
	}
	if len(seen) < 5 {
		t.Fatalf("expected varied tiles, got %d", len(seen))
	}
	if ed.Tileset == nil {
		t.Fatal("tileset not loaded")
	}
	cache := ed.Bitmap()
	if cache.Bounds().Dx() != 64*16 || cache.Bounds().Dy() != 64*16 {
		t.Fatalf("bad bitmap bounds %v", cache.Bounds())
	}
	nonGreen := 0
	for y := 0; y < cache.Bounds().Dy(); y += 16 {
		for x := 0; x < cache.Bounds().Dx(); x += 16 {
			r, g, b, _ := cache.At(x+8, y+8).RGBA()
			if r>>8 != 0 || g>>8 != 100 || b>>8 != 0 {
				nonGreen++
			}
		}
	}
	if nonGreen < 100 {
		t.Fatalf("level bitmap looks empty (%d varied pixels)", nonGreen)
	}
}
