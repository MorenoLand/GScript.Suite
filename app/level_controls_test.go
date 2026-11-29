package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestLevelCanvasControlsMatchLiveDOM(t *testing.T) {
	a := New(nil)
	renderToSize(t, a, "level-canvas-controls", 960, 700)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	row := get("level.controls")
	y := row.Min.Y + 7
	w := get("level.control:brushW")
	up := get("level.control:brushWUp")
	dn := get("level.control:brushWDown")
	if w.Min != image.Pt(row.Min.X+53, y) || w.Dx() != 29 || w.Dy() != 18 {
		t.Fatalf("width input %v row %v", w, row)
	}
	if up.Min != image.Pt(row.Min.X+90, row.Min.Y+5) || up.Dx() != 30 || up.Dy() != 22 {
		t.Fatalf("width up %v", up)
	}
	if dn.Min != image.Pt(row.Min.X+128, row.Min.Y+5) || dn.Dx() != 30 {
		t.Fatalf("width down %v", dn)
	}
	h := get("level.control:brushH")
	hup := get("level.control:brushHUp")
	hdn := get("level.control:brushHDown")
	if h.Min != image.Pt(row.Min.X+226, y) || h.Dx() != 29 {
		t.Fatalf("height input %v", h)
	}
	if hup.Min != image.Pt(row.Min.X+263, row.Min.Y+5) || hdn.Min != image.Pt(row.Min.X+301, row.Min.Y+5) {
		t.Fatalf("height steppers up %v down %v", hup, hdn)
	}
	zoom, label := get("level.control:zoom"), get("level.control:zoomLabel")
	if zoom.Min != image.Pt(row.Min.X+367, row.Min.Y+12) || zoom.Dx() != 129 || zoom.Dy() != 8 {
		t.Fatalf("zoom slider %v row %v", zoom, row)
	}
	if label.Min != image.Pt(row.Min.X+505, y) || label.Dx() != 15 {
		t.Fatalf("zoom label %v", label)
	}
	status := get("statusbar")
	if status.Dy() != 24 {
		t.Fatalf("status bar %v", status)
	}
	var parts [4]image.Rectangle
	for i := 0; i < 4; i++ {
		parts[i] = get("status.part:" + string(rune('0'+i)))
		if parts[i].Min.Y != status.Min.Y+3 || parts[i].Dy() != 18 {
			t.Fatalf("status part %d %v status %v", i, parts[i], status)
		}
	}
	if parts[0].Min.X != status.Min.X+8 {
		t.Fatalf("status first part %v", parts[0])
	}
	for i := 1; i < 4; i++ {
		if parts[i].Min.X != parts[i-1].Max.X+16 {
			t.Fatalf("status gap %d %v %v", i, parts[i-1], parts[i])
		}
	}
}
