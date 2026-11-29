package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestParticleExportDialogLayout(t *testing.T) {
	a := New(nil)
	a.openUtility(KindParticle, "Particle Emulator")
	a.initParticleExport()
	renderTo(t, a, "particle-export-dialog")
	rects := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := rects[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	d := get("peExpDialog")
	if d.Dx() != 390 || d.Dy() != 370 {
		t.Fatalf("dialog %v", d)
	}
	format := get("dd:peExpFormat")
	if format.Min.X != d.Min.X+140 || format.Min.Y != d.Min.Y+54 || format.Dx() != 235 || format.Dy() != 30 {
		t.Fatalf("format row %v dialog %v", format, d)
	}
	cancel := get("peExpCancel")
	export := get("peExpStart")
	if cancel.Min.Y != d.Min.Y+331 || cancel.Dx() != 57 || export.Dx() != 61 {
		t.Fatalf("buttons cancel %v export %v dialog %v", cancel, export, d)
	}
	if export.Max.X != d.Max.X-15 || export.Min.X != cancel.Max.X+7 {
		t.Fatalf("button alignment cancel %v export %v dialog %v", cancel, export, d)
	}
	a.peBusy = true
	a.peStatus = "Rendering frame 2/4"
	renderTo(t, a, "particle-export-busy")
}
