package app

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

type smokeHarness struct {
	app *App
	r   input.Router
	ops op.Ops
	gtx layout.Context
	now time.Time
}

func newSmokeHarness(t *testing.T, a *App) *smokeHarness {
	t.Helper()
	h := &smokeHarness{app: a, now: time.Now()}
	h.gtx = layout.Context{
		Ops:         &h.ops,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(1280, 800)),
		Source:      h.r.Source(),
		Now:         h.now,
	}
	h.frame()
	return h
}

func (h *smokeHarness) frame() {
	h.ops.Reset()
	h.now = h.now.Add(16 * time.Millisecond)
	h.gtx.Ops = &h.ops
	h.gtx.Now = h.now
	h.app.Layout(h.gtx)
	h.r.Frame(&h.ops)
}

func (h *smokeHarness) click(x, y int) {
	p := f32.Pt(float32(x), float32(y))
	h.r.Queue(
		pointer.Event{Kind: pointer.Move, Position: p},
		pointer.Event{Kind: pointer.Press, Position: p, Buttons: pointer.ButtonPrimary},
		pointer.Event{Kind: pointer.Release, Position: p, Buttons: pointer.ButtonPrimary},
	)
	h.frame()
	h.frame()
}

func TestSmokeOpenButton(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	h.click(101, 57)
	if !a.showDefaults {
		t.Fatal("Open Default button did not open the dialog")
	}
}

func TestSmokeGmapIsPopup(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	// Gmap title-bar button: right utility cluster, fourth from the right before
	// the window controls. x is resolved from the 1280-wide layout.
	h.click(975, 16)
	if !a.showGmap {
		t.Fatal("Gmap generator did not open as a popup")
	}
	if len(a.docs) != 1 || a.docs[0].Kind != KindLevel {
		t.Fatal("Gmap generator must not create a document tab")
	}
}

func TestSmokeTitlebarDragArea(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	act, ok := h.r.ActionAt(f32.Pt(500, 16))
	if !ok || act != system.ActionMove {
		t.Fatalf("title bar action = %v, %v", act, ok)
	}
}

func TestSmokeUtilityTabExists(t *testing.T) {
	a := New(nil)
	a.openUtility(KindSetshape, "Setshape2")
	h := newSmokeHarness(t, a)
	if len(a.docs) != 2 {
		t.Fatalf("expected a utility tab, got %d docs", len(a.docs))
	}
	if a.docs[1].Kind != KindSetshape {
		t.Fatalf("active doc kind %v", a.docs[1].Kind)
	}
	h.frame()
}

func TestSmokeShapesTitlebarTab(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	h.click(936, 16)
	if len(a.docs) != 2 || a.docs[1].Kind != KindSetshape {
		t.Fatalf("setshape did not open a tab: %d docs", len(a.docs))
	}
	if a.docs[1].Title != "Setshape2" {
		t.Fatalf("tab title = %q", a.docs[1].Title)
	}
}

func TestSmokeColorSchemeMenu(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	h.click(319, 57)
	if a.menu != "theme" {
		t.Fatalf("color scheme menu did not open: %q", a.menu)
	}
	h.click(340, 96)
	if a.menu != "" {
		t.Fatalf("menu did not close: %q", a.menu)
	}
}

func TestSmokeSetshapePaint(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	h.click(936, 16)
	if a.docs[a.active].Kind != KindSetshape {
		t.Fatalf("active kind %v", a.docs[a.active].Kind)
	}
	h.click(400, 300)
	painted := 0
	for _, v := range a.tool.setshape.Tiles {
		if v != 0 {
			painted++
		}
	}
	if painted == 0 {
		t.Fatal("setshape grid did not paint")
	}
}
