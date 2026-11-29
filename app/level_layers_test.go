package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestLayersPanelMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	a.rightTab = 3
	renderToSize(t, a, "level-layers-panel", 1000, 700)
	r := ui.DebugRects()
	content := rectOf(r, "right.content")
	toolbar := rectOf(r, "layers.toolbar")
	add := rectOf(r, "layers.add")
	del := rectOf(r, "layers.delete")
	list := rectOf(r, "layers.list")
	row := rectOf(r, "layers.row:0")
	vis := rectOf(r, "layers.vis:0")
	thumb := rectOf(r, "layers.thumb:0")
	label := rectOf(r, "layers.label:0")
	up, down := rectOf(r, "layers.up:0"), rectOf(r, "layers.down:0")
	if toolbar.Min.Y != content.Min.Y || toolbar.Dy() != 35 || list.Min.Y != toolbar.Max.Y {
		t.Fatalf("toolbar %v list %v content %v", toolbar, list, content)
	}
	if add.Min != toolbar.Min.Add(image.Pt(6, 5)) || add.Dx() != 44 || add.Dy() != 24 {
		t.Fatalf("add %v toolbar %v", add, toolbar)
	}
	if del.Min != toolbar.Min.Add(image.Pt(54, 5)) || del.Dx() != 59 || del.Dy() != 24 {
		t.Fatalf("delete %v toolbar %v", del, toolbar)
	}
	if row.Min != list.Min.Add(image.Pt(4, 4)) || row.Dx() != list.Dx()-8 || row.Dy() != 78 {
		t.Fatalf("row %v list %v", row, list)
	}
	if vis.Min != row.Min.Add(image.Pt(7, 33)) || vis.Dx() != 13 || vis.Dy() != 13 {
		t.Fatalf("vis %v row %v", vis, row)
	}
	if thumb.Min != row.Min.Add(image.Pt(26, 6)) || thumb.Dx() != 66 || thumb.Dy() != 66 {
		t.Fatalf("thumb %v row %v", thumb, row)
	}
	if label.Min.X != thumb.Max.X+6 || label.Max.X != row.Max.X-35 {
		t.Fatalf("label %v thumb %v row %v", label, thumb, row)
	}
	if up.Min != row.Min.Add(image.Pt(row.Dx()-29, 18)) || up.Dx() != 22 || up.Dy() != 20 {
		t.Fatalf("up %v row %v", up, row)
	}
	if down.Min != row.Min.Add(image.Pt(row.Dx()-29, 40)) || down.Dx() != 22 || down.Dy() != 20 {
		t.Fatalf("down %v row %v", down, row)
	}
}
