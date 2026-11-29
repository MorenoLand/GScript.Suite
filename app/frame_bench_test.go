package app

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func BenchmarkLevelFrame(b *testing.B) {
	a := New(nil)
	var ops op.Ops
	var r input.Router
	now := time.Now()
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(1600, 900)), Source: r.Source()}
	b.ReportAllocs()
	for b.Loop() {
		ops.Reset()
		now = now.Add(16 * time.Millisecond)
		gtx.Now = now
		a.Layout(gtx)
		r.Frame(&ops)
	}
}
