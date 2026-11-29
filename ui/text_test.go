package ui

import (
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestMeasureSane(t *testing.T) {
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now()}
	f := FontsDefault()
	for _, s := range []string{"Player", "\u25b6 Play", "GSuite", "Saved Objects", "onlinestartlocal.nw"} {
		p := f.Measure(gtx, s, 12, "chevyray", 1<<20, AlignStart)
		if p.X < 0 || p.X > 300 {
			t.Fatalf("bad width for %q: %d", s, p.X)
		}
	}
}
