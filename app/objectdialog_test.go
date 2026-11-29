package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestObjectDialogMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	ed := a.activeLevel()
	if ed == nil {
		t.Fatal("no level")
	}
	ed.Level.Objects = []levelfmt.Object{
		{Type: levelfmt.ObjLink, X: 5, Y: 5, Width: 1, Height: 1},
		{Type: levelfmt.ObjSign, X: 10, Y: 5},
		{Type: levelfmt.ObjChest, X: 15, Y: 5, ItemName: "greenrupee"},
		{Type: levelfmt.ObjBaddy, X: 20, Y: 5},
	}
	cases := []struct {
		name string
		idx  int
		w, h int
		rels map[string][4]int
	}{
		{"link", 0, 420, 220, map[string][4]int{
			"objectTitle": {2, 2, 416, 34}, "objectFooter": {2, 176, 416, 42},
			"object.field.next": {87, 40, 319, 20}, "object.field.w": {89, 124, 317, 20},
			"object.objSave": {346, 186, 60, 22}, "object.objCancel": {271, 186, 67, 22}, "object.objHelper": {14, 184, 114, 26},
		}},
		{"chest", 2, 380, 134, map[string][4]int{
			"objectTitle": {2, 2, 376, 34}, "objectFooter": {2, 94, 376, 38},
			"dd:objChestItem": {45, 40, 321, 22}, "object.field.sign": {83, 70, 283, 20},
			"object.objSave": {306, 102, 60, 22}, "object.objCancel": {231, 102, 67, 22},
		}},
		{"sign", 1, 500, 276, map[string][4]int{
			"objectTitle": {2, 2, 496, 34}, "objectText": {2, 36, 496, 200}, "objectFooter": {2, 236, 496, 38},
			"object.objSave": {426, 244, 60, 22}, "object.objCancel": {351, 244, 67, 22},
		}},
		{"baddy", 3, 420, 319, map[string][4]int{
			"objectTitle": {2, 2, 416, 40}, "objectFooter": {2, 275, 416, 42},
			"dd:objBaddyType": {132, 126, 222, 22}, "objectPreview": {362, 104, 44, 66},
			"object.field.v0": {132, 178, 274, 20}, "object.field.v1": {132, 206, 274, 20}, "object.field.v2": {132, 242, 274, 20},
			"object.objDelete": {14, 282, 87, 26}, "object.objCancel": {346, 282, 62, 26},
		}},
	}
	rects := map[string][4]int{}
	for _, tc := range cases {
		a.objIndex = tc.idx
		a.objInputs = map[string]*ui.InputState{}
		a.objSignInit = false
		a.dropdownID = ""
		a.showObject = true
		renderToSize(t, a, "object-dialog-"+tc.name, 1000, 700)
		rects = ui.DebugRects()
		v, ok := rects["objectDialog"]
		if !ok {
			t.Fatalf("%s: dialog not drawn", tc.name)
		}
		r := image.Rect(v[0], v[1], v[2], v[3])
		if r.Dx() != tc.w || r.Dy() != tc.h {
			t.Fatalf("%s: dialog %v want %dx%d", tc.name, r, tc.w, tc.h)
		}
		for name, want := range tc.rels {
			gv, ok := rects[name]
			if !ok {
				t.Fatalf("%s: %s missing", tc.name, name)
			}
			rel := image.Rect(gv[0], gv[1], gv[2], gv[3]).Sub(r.Min)
			if abs(rel.Min.X-want[0]) > 2 || abs(rel.Min.Y-want[1]) > 2 || abs(rel.Dx()-want[2]) > 2 || abs(rel.Dy()-want[3]) > 2 {
				t.Fatalf("%s: %s rel %v want %v", tc.name, name, rel, want)
			}
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
