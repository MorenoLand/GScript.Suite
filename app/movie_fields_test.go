package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestMovieFieldOffsets(t *testing.T) {
	for _, kind := range []string{"TEXT", "SOUND"} {
		a := New(nil)
		data, err := assets.Read("ganis/walk.gani")
		if err != nil {
			t.Fatal(err)
		}
		if err := a.openGani("walk.gani", data, ""); err != nil {
			t.Fatal(err)
		}
		a.active = len(a.docs) - 1
		an, gv, _ := a.activeGani()
		an.Movie = true
		an.FrameCount = 100
		a.movieAddItem(an, gv, kind)
		gv.movieScroll.Offset = 700
		renderTo(t, a, "render-movie-"+kind)
		rects := ui.DebugRects()
		get := func(name string) image.Rectangle {
			v, ok := rects[name]
			if !ok {
				t.Fatalf("%s: %s not marked", kind, name)
			}
			return image.Rect(v[0], v[1], v[2], v[3])
		}
		group := get("gmGroup")
		rel := func(name string) int { return get(name).Min.Y - group.Min.Y }
		if want := map[string]int{"TEXT": 1039, "SOUND": 785}[kind]; group.Dy() != want {
			t.Fatalf("%s: group height %d", kind, group.Dy())
		}
		if kind == "TEXT" {
			if got := rel("gmLabel:text"); got != 679 {
				t.Errorf("TEXT text label offset %d, want 679", got)
			}
			if got := rel("gmText"); got != 700 {
				t.Errorf("TEXT text offset %d, want 700", got)
			}
			for _, name := range []string{"gmLabel:font", "gmLabel:color"} {
				if got := rel(name); got != 738 {
					t.Errorf("TEXT %s offset %d, want 738", name, got)
				}
			}
			for _, name := range []string{"gm:font", "gm:color"} {
				if got := rel(name); got != 756 {
					t.Errorf("TEXT %s offset %d, want 756", name, got)
				}
			}
			if got := rel("gmLabel:zoom"); got != 806 {
				t.Errorf("TEXT zoom label offset %d, want 806", got)
			}
			if got := rel("gm:zoom"); got != 824 {
				t.Errorf("TEXT zoom offset %d, want 824", got)
			}
			if got := rel("gmFlag:bold"); got != 874 {
				t.Errorf("TEXT bold offset %d, want 874", got)
			}
			if got := rel("gmFlag:wordwrap"); got != 966 {
				t.Errorf("TEXT wrap offset %d, want 966", got)
			}
			if got := rel("gmDefaults"); got != 1000 {
				t.Errorf("TEXT defaults offset %d, want 1000", got)
			}
		} else {
			if got := rel("gmLabel:file"); got != 679 {
				t.Errorf("SOUND file label offset %d, want 679", got)
			}
			if got := rel("gmSoundFile"); got != 700 {
				t.Errorf("SOUND file offset %d, want 700", got)
			}
			if got := rel("gmDefaults"); got != 746 {
				t.Errorf("SOUND defaults offset %d, want 746", got)
			}
		}
		gv.movieDefaultsOpen, gv.movieScroll.Offset = true, 650
		renderTo(t, a, "render-movie-defaults")
		rects = ui.DebugRects()
		if got, ok := rects["gmLook:head"]; !ok || got[1] < get("gmDefaults").Max.Y {
			t.Errorf("%s: appearance table missing", kind)
		}
	}
}
