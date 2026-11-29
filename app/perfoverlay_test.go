package app

import (
	"testing"
	"time"

	"gioui.org/io/key"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestPerfOverlayChord(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	h.r.Queue(key.Event{Name: "[", Modifiers: key.ModShortcut | key.ModShift, State: key.Press})
	h.frame()
	h.frame()
	a.RecordPresent(2 * time.Millisecond)
	h.frame()
	if _, ok := ui.DebugRects()["perf.panel"]; !ok || !a.perf.open || len(a.perf.samples) < 2 {
		t.Fatalf("overlay open %v samples %d", a.perf.open, len(a.perf.samples))
	}
	renderTo(t, a, "perf-overlay")
	a.perf.toggled = time.Time{}
	h.r.Queue(key.Event{Name: "[", Modifiers: key.ModShortcut | key.ModShift, State: key.Press})
	h.frame()
	if a.perf.open {
		t.Fatal("overlay did not close")
	}
}
