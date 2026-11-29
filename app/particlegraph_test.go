package app

import (
	"strings"
	"testing"

	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestParticleNodeGraph(t *testing.T) {
	a := New(nil)
	a.openUtility(KindParticle, "Particle Emulator")
	h := newSmokeHarness(t, a)
	h.frame()
	p := &a.tool.particle
	p.showCode, p.nodeGraph = false, true
	h.frame()
	h.frame()
	button := func(name string) {
		r := ui.DebugRects()[name]
		h.click((r[0]+r[2])/2, (r[1]+r[3])/2)
		h.frame()
	}
	particles, modifiers := len(p.system.Config.Particles), len(p.system.Config.Modifiers)
	button("peGraphAddParticle")
	button("peGraphAddModifier")
	button("peGraphAddValue")
	g := p.graph
	if len(p.system.Config.Particles) != particles+1 || len(p.system.Config.Modifiers) != modifiers+1 || len(g.Values) != 1 {
		t.Fatalf("added %d %d %d", len(p.system.Config.Particles), len(p.system.Config.Modifiers), len(g.Values))
	}
	if !strings.Contains(p.code.Text(), "g4_particle_spark.png") {
		t.Fatal("code not updated")
	}
	canvas := ui.DebugRects()["peGraphCanvas"]
	screen := func(x, y int) (int, int) {
		return canvas[0] + int(float64(x)*g.Zoom+g.Pan.X), canvas[1] + int(float64(y)*g.Zoom+g.Pan.Y)
	}
	nodes := g.nodes(&p.system.Config)
	x, y := screen(nodes[0].box.Min.X+60, nodes[0].box.Min.Y+50)
	before := g.Positions["emitter"]
	h.dragButton(x, y, x+40, y+30, pointer.ButtonPrimary)
	h.frame()
	if after := g.Positions["emitter"]; after.X != before.X+40 || after.Y != before.Y+30 {
		t.Fatalf("moved %v to %v", before, after)
	}
	a.stepParticleGraph(-1)
	if g.Positions["emitter"] != before {
		t.Fatal("undo did not restore the position")
	}
	a.stepParticleGraph(1)
	nodes = g.nodes(&p.system.Config)
	value, target := nodes[len(nodes)-1], nodes[1]
	fx, fy := screen(value.port("out", false).X, value.port("out", false).Y)
	tx, ty := screen(target.port("speed", true).X, target.port("speed", true).Y)
	g.Values[value.id] = graphValue{"Value", 7}
	h.dragButton(fx, fy, tx, ty, pointer.ButtonPrimary)
	h.frame()
	if p.system.Config.Particles[0].Speed != 7 || g.Links["particle-0:speed"] == nil {
		t.Fatalf("link speed %v %v", p.system.Config.Particles[0].Speed, g.Links["particle-0:speed"])
	}
	g.editing = "particle-0"
	h.frame()
	renderTo(t, a, "particle-graph")
}
