package app

import (
	"image/color"
	"math"
	"testing"
)

func TestParticleViewportRenderAndZoom(t *testing.T) {
	a := New(nil)
	a.openUtility(KindParticle, "Particle Emulator")
	renderToSize(t, a, "particle-view-first", 1280, 800)
	p := &a.tool.particle
	p.panX, p.panY = -300, -330
	for range 90 {
		p.system.Update(1.0 / 30)
	}
	renderToSize(t, a, "particle-view", 1280, 800)
	if len(p.system.Particles) == 0 {
		t.Fatal("no particles")
	}
	p.panX, p.panY, p.zoom = 0, 0, 1
	p.zoomAt(100, 50, -1)
	if math.Abs(p.zoom-1.1) > 1e-9 || math.Abs(p.panX+10) > 1e-9 || math.Abs(p.panY+5) > 1e-9 {
		t.Fatalf("zoom %v pan %v %v", p.zoom, p.panX, p.panY)
	}
	p.zoomAt(0, 0, 100)
	if p.zoom != 0.1 {
		t.Fatalf("clamp %v", p.zoom)
	}
	a.openColorDialog("Canvas Background", color.NRGBA{G: 0x64, A: 255}, func(col color.NRGBA) { p.bg = col })
	renderToSize(t, a, "color-dialog", 1280, 800)
	if got := hsvToRGB(a.colorDlg.h, a.colorDlg.s, a.colorDlg.v); got != (color.NRGBA{G: 0x64, A: 255}) {
		t.Fatalf("hsv round trip %v", got)
	}
}
