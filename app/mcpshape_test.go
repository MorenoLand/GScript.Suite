//go:build !js

package app

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMCPShapeAndParticleTools(t *testing.T) {
	a := New(nil)
	r := a.newMCPRegistry()
	text := func(name string, args map[string]any) string {
		return strings.ReplaceAll(mcpText(t, r, name, args), `": `, `":`)
	}
	generated := text("setshape_generate", map[string]any{"rows": []any{[]any{22.0, "water"}, []any{0.0, 22.0}}, "style": "gs2"})
	if !strings.Contains(generated, "setshape2(2,2,{") {
		t.Fatalf("generate %s", generated)
	}
	if got := text("setshape_get", map[string]any{"style": "gs1"}); !strings.Contains(got, "setshape2 2,2,{") {
		t.Fatalf("get %s", got)
	}
	if got := text("setshape_parse", map[string]any{"code": "setshape2(1,2,{22,0});"}); !strings.Contains(got, `"height":2`) {
		t.Fatalf("parse %s", got)
	}
	if got := text("setshape_setimgpart", map[string]any{"image": "a.png", "x": 1.0, "y": 2.0, "width": 3.0, "height": 4.0}); !strings.Contains(got, `setimgpart(\"a.png\", 1, 2, 3, 4);`) {
		t.Fatalf("imgpart %s", got)
	}
	preset := text("particle_load_preset", map[string]any{"preset": "default smoke"})
	if !strings.Contains(preset, "g4_particle_smoke.png") {
		t.Fatalf("preset %s", preset)
	}
	render := mcpCall(t, r, "particle_render", map[string]any{"seconds": 1.0, "snapshots": 3.0, "size": 128.0})
	if render.IsError || len(render.Content) != 2 || strings.Contains(render.Content[0].Text, `"peak_particles": 0`) || strings.Contains(render.Content[0].Text, "missing_images") {
		t.Fatalf("render %+v", render.Content[0])
	}
	sheet, _ := base64.StdEncoding.DecodeString(render.Content[1].Data)
	os.WriteFile("../build/particle-sheet.png", sheet, 0o644)
	h := newSmokeHarness(t, a)
	for range 90 {
		h.now = h.now.Add(time.Second / 30)
		h.frame()
	}
	renderTo(t, a, "particle-preview")
	dir, err := os.MkdirTemp("../build", "particle")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	dir, _ = filepath.Abs(dir)
	for _, name := range []string{"effect.gif", "effect.png"} {
		got := text("particle_export", map[string]any{"path": filepath.Join(dir, name), "seconds": 0.5, "fps": 10.0, "width": 320.0, "height": 240.0})
		if info, err := os.Stat(filepath.Join(dir, name)); err != nil || info.Size() < 100 {
			t.Fatalf("export %s %v", got, err)
		}
	}
}
