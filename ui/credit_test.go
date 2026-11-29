package ui

import (
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"testing"
	"time"
)

func TestCreditWidths(t *testing.T) {
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now()}
	f := FontsDefault()
	for _, sz := range []unit.Sp{11, 10, 9, 8} {
		p := f.Measure(gtx, "Original C++ TilesEditor by ", sz, "chevyray", 1<<20, AlignStart)
		t.Logf("size %v width %d", sz, p.X)
	}
}
