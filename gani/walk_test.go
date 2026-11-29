package gani

import (
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

func TestWalkImages(t *testing.T) {
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	a, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("frames=%d order=%d defaults=%v", len(a.Frames), len(a.Order), a.Defaults)
	if len(a.Frames) == 0 {
		t.Fatal("no frames")
	}
	for _, p := range a.Frames[0].Dirs[2] {
		sp := a.ResolvePiece(p)
		if sp == nil {
			t.Errorf("piece %+v has no sprite", p)
			continue
		}
		img := a.ImageFor(sp)
		t.Logf("piece %d %s %dx%d img=%v", sp.Index, sp.Type, sp.Width, sp.Height, img != nil)
		if img == nil && sp.Index != 0 {
			t.Errorf("sprite %d (%s) has no image", sp.Index, sp.Type)
		}
	}
}
