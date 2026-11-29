package particle

import "testing"

func TestParseScripts(t *testing.T) {
	cfg := Parse("onCreated() {\n with (findimg(200)) {\n  x = 30;\n  y = 20 + 2;\n  emitter.delaymin = 0.05;\n  emitter.delaymax = 0.05;\n  emitter.nrofparticles = 4;\n  emitter.particle.image = \"g4_particle_spark.png\";\n  emitter.particle.lifetime = 2;\n  emitter.addlocalmodifier(\"once\", 0, 0, \"angle\", \"replace\", 0, pi*2);\n }\n}")
	if len(cfg.Emitters) != 1 || cfg.Particles[0].Image != "g4_particle_spark.png" || *cfg.Emitters[0].Y != 22 || cfg.Emitters[0].Modifiers[0].MaxVal < 6.28 {
		t.Fatalf("findimg %+v", cfg)
	}
	s := New(cfg)
	for range 30 {
		s.Step(1.0 / 30)
	}
	if s.Count() == 0 {
		t.Fatal("no particles from findimg emitter")
	}
	cfg = Parse("with (emitter) {\n delaymin = 0.1;\n delaymax = 0.1;\n nrofparticles = 2;\n with (particles[0]) {\n  image = \"smoke.png\";\n  speed = random(1, 2);\n  movementvector = {1, 0, 0};\n }\n}\nshowimg(1, \"light4.png\", 3, 4);\nchangeimgzoom(1, 2);")
	if cfg.Particles[0].Image != "smoke.png" || cfg.Particles[0].Speed < 1 || !cfg.Particles[0].HasMove[0] || cfg.NrofParticles != 2 || len(cfg.Statics) != 1 || cfg.Statics[0].Zoom != 2 {
		t.Fatalf("with %+v", cfg)
	}
	if v, ok := evaluate("-2^2 + max(1, 3) * (4 - 1)", env{}); !ok || v != 13 {
		t.Fatalf("evaluate %v %v", v, ok)
	}
	for _, preset := range Presets {
		back := Parse(Source(preset))
		if got, want := back.Particles[0], preset.Particles[0]; got.Mode != want.Mode || got.Image != want.Image || got.Alpha != want.Alpha || len(back.Modifiers) != len(preset.Modifiers) || back.Layer != preset.Layer || back.Offset != preset.Offset {
			t.Fatalf("%s %+v", preset.Name, back.Particles[0])
		}
	}
}
