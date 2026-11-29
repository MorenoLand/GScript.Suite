package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

func TestRenderGaniDragIndicator(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	a.ganiGuides = true
	renderToSize(t, a, "gani-guides", 1280, 800)
	an, gv, _ := a.activeGani()
	pieces := an.Frames[gv.frame].Dirs[ganiEffectiveDir(an, gv.dir)]
	if len(pieces) == 0 {
		t.Fatal("no pieces")
	}
	i := len(pieces) - 1
	gv.zoom, gv.pieceSel, gv.pieceDrag = 3, i, true
	gv.pieceStartPos = map[int]image.Point{i: {pieces[i].XOffset, pieces[i].YOffset}}
	pieces[i].XOffset += 70
	pieces[i].YOffset -= 40
	renderToSize(t, a, "gani-drag-indicator", 1280, 800)
}
