package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestMainToolbarMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	renderToSize(t, a, "main-toolbar", 960, 700)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	bar := get("toolbar")
	if bar.Dx() != 960 || bar.Dy() != 51 {
		t.Fatalf("toolbar %v", bar)
	}
	y := bar.Min.Y + 8
	want := []struct {
		id string
		x  int
	}{
		{"new", 8}, {"open", 46}, {"openDefault", 84}, {"save", 122}, {"saveAs", 160}, {"saveAll", 198},
		{"workingDir", 249}, {"colorScheme", 300}, {"closeAll", 415}, {"reset", 453},
		{"settings", 504},
	}
	for _, w := range want {
		got := get("mainToolbar:" + w.id)
		if got.Min != image.Pt(bar.Min.X+w.x, y) || got.Dx() != 34 || got.Dy() != 34 {
			t.Fatalf("%s %v want (%d,%d) 34x34", w.id, got, bar.Min.X+w.x, y)
		}
	}
	bg := get("mainToolbar:bg")
	if bg.Min != image.Pt(bar.Min.X+334, bar.Min.Y+8) || bg.Dx() != 60 || bg.Dy() != 32 {
		t.Fatalf("background swatch %v", bg)
	}
	player, play := get("mainToolbar:player"), get("mainToolbar:play")
	if player.Min != image.Pt(bar.Min.X+804, y) || player.Dx() != 79 {
		t.Fatalf("player %v", player)
	}
	if play.Min != image.Pt(bar.Min.X+887, y) || play.Dx() != 65 {
		t.Fatalf("play %v", play)
	}
	if _, ok := r["mainToolbar:about"]; ok {
		t.Fatal("about drawn in the native toolbar")
	}
	utils := []struct {
		id string
		x  int
	}{{"tbParticle", 519}, {"tbLevelGen", 558}, {"tbShapes", 597}, {"tbGmap", 636}, {"tbBeautify", 675}, {"tbReference", 706}, {"tbAbout", 781}}
	for _, u := range utils {
		if got := get("titlebar:" + u.id); got.Min != image.Pt(u.x, 0) {
			t.Fatalf("%s %v want x %d", u.id, got, u.x)
		}
	}
}

func TestSetshapeToolbarOmitsLevelSwatch(t *testing.T) {
	a := New(nil)
	a.openUtility(KindSetshape, "Setshape2")
	renderToSize(t, a, "setshape-toolbar", 960, 700)
	r := ui.DebugRects()
	if _, ok := r["mainToolbar:bg"]; ok {
		t.Fatal("level background swatch drawn for Setshape")
	}
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	bar := get("toolbar")
	if got := get("mainToolbar:closeAll"); got.Min.X != bar.Min.X+351 {
		t.Fatalf("close all %v", got)
	}
	if got := get("mainToolbar:settings"); got.Min.X != bar.Min.X+440 {
		t.Fatalf("settings %v", got)
	}
	if got := get("titlebar:tbParticle"); got.Min.X != 519 {
		t.Fatalf("particle %v", got)
	}
}
