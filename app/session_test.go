//go:build !js

package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/particle"
)

func TestSessionRestore(t *testing.T) {
	dir, err := os.MkdirTemp("../build", "session")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	a := New(nil)
	a.settingsPath = filepath.Join(dir, "settings.json")
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.docs[0].Level.Level.SetTile(0, 3, 4, 77)
	a.docs[0].Level.Dirty = true
	a.openUtility(KindParticle, "Particle Emulator")
	a.active, a.playMode = 0, true
	p := &a.tool.particle
	p.system, p.zoom, p.panX = particle.New(particle.Presets[0]), 2.5, 12
	p.setCode("function onCreated() {}")
	a.SaveSession()
	b := New(nil)
	b.settingsPath = a.settingsPath
	b.restoreSession()
	if q := &b.tool.particle; q.system == nil || q.zoom != 2.5 || q.panX != 12 || q.code == nil || q.code.Text() != "function onCreated() {}" || len(q.system.Config.Particles) != len(particle.Presets[0].Particles) {
		t.Fatal("particle editor not restored")
	}
	if len(b.docs) != 3 || b.active != 0 || !b.resumePlay {
		t.Fatalf("restored %d active %d play %v", len(b.docs), b.active, b.resumePlay)
	}
	e := b.docs[0].Level
	if e.Level.GetTile(0, 3, 4) != 77 || !e.Dirty || e.Path != "" || e.Name != a.docs[0].Level.Name {
		t.Fatalf("level %d %v %q %q", e.Level.GetTile(0, 3, 4), e.Dirty, e.Path, e.Name)
	}
	if b.docs[1].Kind != KindGani || len(b.docs[1].Gani.Frames) != len(a.docs[1].Gani.Frames) || b.docs[2].Kind != KindParticle {
		t.Fatal("tabs differ")
	}
	renderTo(t, b, "session-play")
	if !b.playMode || b.resumePlay {
		t.Fatal("play mode not resumed")
	}
}
