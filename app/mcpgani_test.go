//go:build !js

package app

import (
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMCPGaniTools(t *testing.T) {
	a := New(nil)
	r := a.newMCPRegistry()
	text := func(name string, args map[string]any) string {
		return strings.ReplaceAll(mcpText(t, r, name, args), `": `, `":`)
	}
	picture := func(name, file string, args map[string]any) {
		res := mcpCall(t, r, name, args)
		if res.IsError || len(res.Content) != 2 || res.Content[1].Type != "image" {
			t.Fatalf("%s %+v", name, res.Content[0])
		}
		data, _ := base64.StdEncoding.DecodeString(res.Content[1].Data)
		os.WriteFile("../build/"+file+".png", data, 0o644)
	}
	want := func(got string, parts ...string) {
		for _, part := range parts {
			if !strings.Contains(got, part) {
				t.Fatalf("missing %q in %s", part, got)
			}
		}
	}
	dir, err := os.MkdirTemp("../build", "gani")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	dir, _ = filepath.Abs(dir)
	if res := mcpCall(t, r, "gani_get_info", map[string]any{}); !res.IsError {
		t.Fatal("no animation expected")
	}
	want(text("gani_open", map[string]any{}), "idle.gani")
	want(text("gani_open", map[string]any{"bundled": "walk"}), `"name":"walk.gani"`)
	want(text("gani_new", map[string]any{"name": "wave"}), `"name":"wave.gani"`, `"unsaved":true`)
	want(text("gani_set_sprites", map[string]any{"sprites": []any{map[string]any{"source": "BODY", "x": 0.0, "y": 0.0, "width": 32.0, "height": 32.0}, map[string]any{"source": "head3.png", "x": 0.0, "y": 64.0, "width": 32.0, "height": 32.0, "color": []any{255.0, 0.0, 0.0, 255.0}}}}), `"index":1`, `"source":"head3.png"`)
	placed := map[string]any{"all": []any{map[string]any{"sprite": 0.0, "x": 12.0, "y": 34.0}, map[string]any{"sprite": 1.0, "x": 8.0, "y": 16.0}, map[string]any{"sprite": "head3.png", "x": 8.0, "y": -2.0}}}
	want(text("gani_set_frames", map[string]any{"mode": "replace_all", "frames": []any{map[string]any{"pieces": placed, "duration_ms": 100.0, "sounds": []any{map[string]any{"file": "sword.wav"}}}, map[string]any{"pieces": placed}}}), `"total_frames":2`, `"duration_ms":150`)
	want(text("gani_get_frames", map[string]any{}), `"sprite":"head3.png"`, `"file":"sword.wav"`)
	if res := mcpCall(t, r, "gani_delete_sprites", map[string]any{"indices": []any{0.0, 1.0, 2.0}}); !res.IsError {
		t.Fatal("deleted everything")
	}
	want(text("gani_delete_sprites", map[string]any{"indices": []any{1.0}}), `"placements_removed":8`)
	want(text("gani_undo", map[string]any{}), `"undone":true`, `"sprites":3`)
	want(text("gani_set_properties", map[string]any{"loop": true, "set_back_to": "idle", "defaults": map[string]any{"head": "head5.png"}}), `"loop":true`, `"HEAD":"head5.png"`)
	picture("gani_render", "gani-render", map[string]any{})
	picture("gani_render_sheet", "gani-sheet", map[string]any{})
	gifPath := filepath.Join(dir, "wave.gif")
	want(text("gani_export_gif", map[string]any{"path": gifPath}), `"frames":2`)
	if _, err := exec.LookPath("ffmpeg"); err == nil {
		for _, name := range []string{"wave.webm", "wave.mp4"} {
			want(text("gani_export_video", map[string]any{"path": filepath.Join(dir, name)}), `"frames":2`)
		}
	}
	saved := filepath.Join(dir, "wave.gani")
	want(text("gani_save", map[string]any{"path": saved}), `"saved":"wave.gani"`)
	want(text("gani_open", map[string]any{"path": saved}), `"already_open":true`)
	want(text("gani_get_text", map[string]any{}), "SETBACKTO idle", "head5.png")
	want(text("gani_close", map[string]any{}), `"closed":"wave.gani"`)
	want(text("gani_open", map[string]any{"path": saved}), `"frames":2`)
	want(text("gani_set_view", map[string]any{"frame": 1.0, "direction": "left"}), `"frame":1`, `"direction":"left"`)
	want(text("gani_new", map[string]any{"name": "scene", "movie": true, "frames": 40.0}), `"mode":"movie"`)
	want(text("gani_set_movie", map[string]any{"add": []any{map[string]any{"kind": "CHAR", "name": "Hero"}, map[string]any{"kind": "TEXT", "key": map[string]any{"text": "Hello, world"}}}}), `"added":[0,1]`)
	want(text("gani_set_movie_keys", map[string]any{"keys": []any{map[string]any{"item": "Hero", "frame": 0.0, "ani": "walk", "dx": -60.0, "dy": 0.0, "chat": "On my way"}, map[string]any{"item": "Hero", "frame": 20.0, "ani": "idle", "dx": 40.0, "dy": 0.0, "chat": ""}}}), `"written":2`)
	want(text("gani_get_movie", map[string]any{"frame": 10.0, "item": "Hero"}), `"dx":-10`, `"chat":"On my way"`)
	want(text("gani_get_movie", map[string]any{"frame": 30.0, "item": "Hero"}), `"dx":40`, `"ani":"idle"`)
	picture("gani_render_movie", "gani-movie", map[string]any{"frames": []any{0.0, 10.0, 20.0}})
	want(text("gani_export_gif", map[string]any{"path": filepath.Join(dir, "scene.gif"), "step": 4.0, "background": "#3c8c3c"}), `"frames":10`)
	data, _ := os.ReadFile(filepath.Join(dir, "scene.gif"))
	os.WriteFile("../build/gani-movie.gif", data, 0o644)
	want(text("gani_save", map[string]any{"path": filepath.Join(dir, "scene.gani")}), `"saved":"scene.gani"`)
	want(text("gani_close", map[string]any{}), `"closed"`)
	want(text("gani_open", map[string]any{"path": filepath.Join(dir, "scene.gani")}), `"kind":"char"`, `"keys":2`)
	if res := mcpCall(t, r, "gani_set_mode", map[string]any{"mode": "animation"}); !res.IsError {
		t.Fatal("switched without confirm")
	}
	want(text("gani_set_mode", map[string]any{"mode": "animation", "confirm": true}), `"mode":"animation"`)
	want(text("gani_undo", map[string]any{}), `"undone":true`)
	want(text("gani_open_text", map[string]any{"name": "typed", "text": "GANI0001\nSPRITE 0 SPRITES 0 0 24 12 shadow\nSINGLEDIRECTION\nANI\n0 12 34\n\nANIEND\n"}), `"typed.gani"`)
	want(text("gani_set_text", map[string]any{"text": "GANI0001\nSPRITE 0 SPRITES 0 0 24 12 shadow\nSINGLEDIRECTION\nLOOP\nANI\n0 12 36\n\nANIEND\n"}), `"loop":true`)
	if res := mcpCall(t, r, "gani_set_text", map[string]any{"text": "hello"}); !res.IsError {
		t.Fatal("accepted text")
	}
}
