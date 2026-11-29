package app

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestMovieDragDirection(t *testing.T) {
	cases := []struct{ prev, mx, my, want int }{
		{2, 0, 0, 2},
		{2, 1, 1, 2},
		{2, -3, 0, 1},
		{2, 3, 0, 3},
		{2, 0, -3, 0},
		{2, 0, 3, 2},
		{3, 2, 3, 3},
		{0, 4, 1, 3},
	}
	for _, c := range cases {
		if got := movieDragDirection(c.prev, c.mx, c.my); got != c.want {
			t.Fatalf("dir(%d,%d,%d)=%d want %d", c.prev, c.mx, c.my, got, c.want)
		}
	}
}

func (h *smokeHarness) movieDrag(startX, startY, endX, endY int) {
	h.r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32(startX), float32(startY))})
	h.frame()
	h.r.Queue(pointer.Event{Kind: pointer.Press, Position: f32.Pt(float32(startX), float32(startY)), Buttons: pointer.ButtonPrimary})
	h.frame()
	h.r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32((startX+endX)/2), float32((startY+endY)/2)), Buttons: pointer.ButtonPrimary})
	h.frame()
	h.r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32(endX), float32(endY)), Buttons: pointer.ButtonPrimary})
	h.frame()
	h.r.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Pt(float32(endX), float32(endY)), Buttons: pointer.ButtonPrimary})
	h.frame()
}

func TestMovieCanvasDrag(t *testing.T) {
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
	a.movieAddItem(an, gv, "CHAR")
	it := a.movieSelectedItem(an, gv)
	gv.frame = 0
	it.Frames[0] = "visible=true,dx=0,dy=0,layer=1,ani=idle,name=Test"
	h := newSmokeHarness(t, a)
	v, ok := ui.DebugRects()["ganiMovieCanvas"]
	if !ok {
		t.Fatal("movie canvas not marked")
	}
	r := image.Rect(v[0], v[1], v[2], v[3])
	cx, cy := r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2
	undoBefore := len(gv.undo)
	h.movieDrag(cx, cy, cx+40, cy)
	if len(gv.undo) != undoBefore+1 || gv.undoDesc[len(gv.undoDesc)-1] != "Move Movie Item" {
		t.Fatalf("undo entries %d desc %q", len(gv.undo), gv.undoDesc[len(gv.undoDesc)-1])
	}
	state, dx, dy := movieState(it, 0)
	if int(dx) != 40 || int(dy) != 0 {
		t.Fatalf("drag offset %v,%v want 40,0", dx, dy)
	}
	if state["dir"] != "3" {
		t.Fatalf("dir %q want 3", state["dir"])
	}
	if state["ani"] != "walk" {
		t.Fatalf("ani %q want walk", state["ani"])
	}
	if gv.movieDrag {
		t.Fatal("drag still active after release")
	}
	renderTo(t, a, "movie-drag")
	h.click(r.Min.X+5, r.Min.Y+5)
	if gv.movieSel != -1 {
		t.Fatalf("empty canvas click selection %d want -1", gv.movieSel)
	}
}
