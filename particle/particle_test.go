package particle

import "testing"

func TestEmitterLifecycle(t *testing.T) {
	s := New(Presets[0])
	for i := 0; i < 20; i++ {
		s.Update(0.05)
	}
	if len(s.Particles) == 0 {
		t.Fatal("emitter produced no particles")
	}
	s.Emit = false
	for i := 0; i < 200; i++ {
		s.Update(0.05)
	}
	if len(s.Particles) != 0 {
		t.Fatalf("particles did not expire: %d", len(s.Particles))
	}
}

func TestParseSource(t *testing.T) {
	cfg := Presets[1]
	src := Source(cfg)
	back := Parse(src)
	if back.DelayMin != cfg.DelayMin || back.NrofParticles != cfg.NrofParticles {
		t.Fatalf("parse mismatch: %+v", back)
	}
	if len(back.Particles) == 0 || back.Particles[0].Image != cfg.Particles[0].Image {
		t.Fatalf("particle parse mismatch: %+v", back.Particles)
	}
	if len(back.Modifiers) != len(cfg.Modifiers) {
		t.Fatalf("modifier count %d != %d", len(back.Modifiers), len(cfg.Modifiers))
	}
	if back.Modifiers[0].Attribute != cfg.Modifiers[0].Attribute {
		t.Fatalf("modifier mismatch: %+v", back.Modifiers[0])
	}
}
