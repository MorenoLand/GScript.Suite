package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestGaniExportDialogLayout(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	a.openGaniExport()
	renderTo(t, a, "gani-export")
	rects := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := rects[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	d := get("geDialog")
	if d.Dx() != 340 || d.Dy() != 384 {
		t.Fatalf("dialog size %v", d)
	}
	format := get("dd:geFormat")
	if format.Min.X != d.Min.X+120 || format.Min.Y != d.Min.Y+52 || format.Dx() != 198 || format.Dy() != 30 {
		t.Fatalf("format row %v dialog %v", format, d)
	}
	if crop := get("geCrop"); crop.Min.Y != d.Min.Y+252 {
		t.Fatalf("crop row %v dialog %v", crop, d)
	}
	cancel := get("geCancel")
	export := get("geExport")
	if cancel.Min.Y != d.Min.Y+340 || cancel.Dx() != 80 || export.Dx() != 84 {
		t.Fatalf("buttons cancel %v export %v dialog %v", cancel, export, d)
	}
	if export.Min.X != cancel.Max.X+10 {
		t.Fatalf("button gap: cancel %v export %v", cancel, export)
	}
}
