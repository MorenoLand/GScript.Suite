package app

import (
	"testing"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestLevelLayoutMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	renderToSize(t, a, "level-layout-live", 1000, 700)
	r := ui.DebugRects()
	toolbar, tabs, bar := rectOf(r, "toolbar"), rectOf(r, "tabs"), rectOf(r, "levelbar")
	canvas, controls := rectOf(r, "canvas"), rectOf(r, "level.controls")
	status := rectOf(r, "statusbar")
	t.Logf("toolbar=%v tabs=%v levelbar=%v canvas=%v controls=%v status=%v", toolbar, tabs, bar, canvas, controls, status)
	if toolbar.Dx() != 1000 || toolbar.Dy() != 51 {
		t.Fatalf("toolbar %v want 1000x51", toolbar)
	}
	if tabs.Dy() != 32 || tabs.Min.Y != toolbar.Max.Y {
		t.Fatalf("tabs %v toolbar %v", tabs, toolbar)
	}
	if bar.Dy() != 39 || bar.Min.Y != tabs.Max.Y {
		t.Fatalf("levelbar %v tabs %v", bar, tabs)
	}
	if canvas.Min.Y != bar.Max.Y+1 || canvas.Min.X != 254 || canvas.Max.X != 696 {
		t.Fatalf("canvas %v levelbar %v", canvas, bar)
	}
	if controls.Dy() != 31 || controls.Min.Y != canvas.Max.Y || controls.Max.X != canvas.Max.X {
		t.Fatalf("controls %v canvas %v", controls, canvas)
	}
	if gap := rectOf(r, "level.controlsGap"); !gap.Empty() {
		t.Fatalf("unexpected controls gap %v", gap)
	}
	if status.Dy() != 24 || status.Max.Y != 700 || controls.Max.Y != status.Min.Y {
		t.Fatalf("status %v controls %v", status, controls)
	}
}

func TestLevelGridEdgeScreenshot(t *testing.T) {
	a := New(nil)
	ed := a.activeLevel()
	ed.ShowGrid = true
	ed.Zoom = 1
	ed.CenterPending = false
	ed.PanX = -800
	ed.PanY = -700
	renderTo(t, a, "level-grid-edge")
	r := ui.DebugRects()
	canvas := rectOf(r, "canvas")
	rightX := canvas.Min.X + ed.PanX + ed.Level.Width*16*ed.Zoom
	t.Logf("canvas=%v right edge=%d pan=%d,%d", canvas, rightX, ed.PanX, ed.PanY)
	if rightX <= canvas.Min.X || rightX >= canvas.Max.X {
		t.Fatalf("edge not visible at %d in %v", rightX, canvas)
	}
}
