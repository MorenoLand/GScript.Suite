package app

import "testing"

func TestSetshapeHistory(t *testing.T) {
	a := New(nil)
	a.openUtility(KindSetshape, "Setshape2")
	s := &a.tool.setshape
	s.W, s.H = 8, 8
	s.Tiles = make([]int, s.W*s.H)
	seedSetshapeHistory(s)
	s.Tiles[0] = 22
	pushSetshapeHistory(s)
	s.Tiles[1] = 12
	pushSetshapeHistory(s)
	a.undoSetshape()
	if s.Tiles[0] != 22 || s.Tiles[1] != 0 {
		t.Fatalf("undo state %v %v", s.Tiles[0], s.Tiles[1])
	}
	a.redoSetshape()
	if s.Tiles[1] != 12 {
		t.Fatalf("redo state %v", s.Tiles[1])
	}
	a.undoSetshape()
	a.undoSetshape()
	if s.Tiles[0] != 0 {
		t.Fatalf("undo to initial %v", s.Tiles[0])
	}
	s.Zoom = 4
	a.importSetshape(s, "setshape2(2,2,{1,2,3,4});")
	if s.Zoom != 1 || s.W != 64 || s.H != 64 || s.Tiles[0] != 1 {
		t.Fatalf("import %dx%d zoom %g tile %d", s.W, s.H, s.Zoom, s.Tiles[0])
	}
	a.undoSetshape()
	if s.W != 8 || s.H != 8 || s.Tiles[0] != 0 {
		t.Fatalf("import undo %dx%d tile %d", s.W, s.H, s.Tiles[0])
	}
}
