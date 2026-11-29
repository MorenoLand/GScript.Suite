package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestLevelToolbarMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	renderToSize(t, a, "level-toolbar", 1000, 700)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	bar := get("levelbar")
	if bar.Dy() != 39 {
		t.Fatalf("levelbar %v", bar)
	}
	y := bar.Min.Y + 2
	want := []struct {
		id string
		x  int
	}{
		{"toolSelect", 2}, {"toolDraw", 38}, {"toolEraser", 74}, {"toolFill", 110},
		{"editLinks", 157}, {"newLink", 193}, {"editSigns", 240}, {"newSign", 276},
		{"undo", 323}, {"redo", 359}, {"cut", 395}, {"copy", 431}, {"paste", 467}, {"delete", 503}, {"exportNPC", 539},
		{"functions", 586}, {"screenshot", 622}, {"selectionFilter", 669}, {"view", 705}, {"fade", 872},
	}
	for _, w := range want {
		got := get("levelToolbar:" + w.id)
		if got.Min != image.Pt(bar.Min.X+w.x, y) || got.Dx() != 34 || got.Dy() != 34 {
			t.Fatalf("%s %v want (%d,%d) 34x34", w.id, got, bar.Min.X+w.x, y)
		}
	}
	seps := []int{150, 233, 316, 579, 662, 745}
	for i, x := range seps {
		got := get("levelToolbar:sep:" + string(rune('0'+i)))
		if got.Min.X != bar.Min.X+x {
			t.Fatalf("sep %d %v want x %d", i, got, bar.Min.X+x)
		}
	}
	icon := get("levelToolbar:layerIcon")
	input := get("levelToolbar:layerInput")
	up := get("levelToolbar:layerUp")
	down := get("levelToolbar:layerDown")
	if icon.Min != image.Pt(bar.Min.X+752, bar.Min.Y+12) || icon.Dx() != 16 {
		t.Fatalf("layer icon %v", icon)
	}
	if input.Min.X != bar.Min.X+770 || input.Dx() != 44 || up.Min.X != bar.Min.X+814 || down.Min.X != bar.Min.X+842 {
		t.Fatalf("layer controls input %v up %v down %v", input, up, down)
	}
}
