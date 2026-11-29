package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/particle"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestParticleVisualTwoColumnLayout(t *testing.T) {
	a := New(nil)
	p := &a.tool.particle
	p.preset = 1
	p.system = particle.New(particle.Presets[1])
	p.zoom = 1
	p.selected = 0
	p.showCode = false
	a.openUtility(KindParticle, "Particle Emulator")
	renderTo(t, a, "particle-visual")
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	emitter := get("peEmitterBox")
	particles := get("peParticleBox")
	mods := get("peModifiers")
	if emitter.Min.Y != particles.Min.Y || emitter.Dy() != 579 || particles.Dy() != 579 {
		t.Fatalf("columns mismatch: emitter=%v particles=%v", emitter, particles)
	}
	if particles.Min.X <= emitter.Max.X {
		t.Fatalf("columns overlap: emitter=%v particles=%v", emitter, particles)
	}
	if mods.Min.Y != emitter.Max.Y+8 {
		t.Fatalf("modifiers not below columns: emitter=%v modifiers=%v", emitter, mods)
	}
	if mods.Min.X != emitter.Min.X || mods.Max.X != particles.Max.X {
		t.Fatalf("modifiers not full width: %v", mods)
	}
	list := get("peModList")
	bar := get("peModBar")
	detail := get("peModDetail")
	if list.Min.X != mods.Min.X+12 || list.Min.Y != mods.Min.Y+36 || list.Dy() != 130 {
		t.Fatalf("modifier list geometry: %v section %v", list, mods)
	}
	if bar.Min.Y != list.Max.Y+8 || bar.Dy() != 28 {
		t.Fatalf("modifier list bar: %v list %v", bar, list)
	}
	if detail.Min.Y != list.Min.Y || detail.Dx() != 180 || detail.Max.X != mods.Max.X-9 {
		t.Fatalf("modifier detail: %v section %v", detail, mods)
	}
	p.visualScroll = 700
	renderTo(t, a, "particle-visual-modifiers")
}
