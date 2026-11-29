package app

import (
	"image"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestAttachmentInputFocusGate(t *testing.T) {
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
	gv.selected = 102
	sp := an.Sprites[102]
	sp.Attached = []gani.Attach{{Index: 12}}
	gv.spriteAttachSel = 0
	stale := &ui.InputState{}
	stale.SetText("999")
	gv.inputs["atx0"] = stale
	gv.spriteEditScroll.Offset = 1200
	w, err := headless.NewWindow(1200, 1600)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Release()
	for frame := 0; frame < 3; frame++ {
		var ops op.Ops
		gtx := layout.Context{
			Ops:         &ops,
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(1200, 1600)),
			Now:         time.Now().Add(time.Duration(frame) * 50 * time.Millisecond),
		}
		a.Layout(gtx)
		if err := w.Frame(&ops); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := ui.DebugRects()["atx0"]; !ok {
		t.Fatal("attachment X input was not rendered")
	}
	if sp.Attached[0].Offset.X != 0 || sp.Attached[0].Offset.Y != 0 {
		t.Fatalf("stale attachment text applied without focus: %v", sp.Attached[0].Offset)
	}
}
