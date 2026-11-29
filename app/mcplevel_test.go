//go:build !js

package app

import (
	"encoding/base64"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/level"
)

func TestMCPLevelTools(t *testing.T) {
	made, err := os.MkdirTemp("../build", "mcp-level")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(made)
	dir, err := filepath.Abs(made)
	if err != nil {
		t.Fatal(err)
	}
	a := New(nil)
	a.settingsPath = filepath.Join(dir, "settings.json")
	newSmokeHarness(t, a).frame()
	r := a.newMCPRegistry()
	call := func(name string, args map[string]any, want string) {
		t.Helper()
		if got := mcpText(t, r, name, args); !strings.Contains(got, want) {
			t.Fatalf("%s: want %q in %.900s", name, want, got)
		}
	}
	call("level_new", map[string]any{"name": "town"}, `"name":"town.nw"`)
	call("level_set_tiles", map[string]any{"x": 1, "y": 1, "tiles": [][]any{{1, 2}, {nil, -1}}, "layer": 1}, `"tiles_written":3`)
	call("level_fill_rect", map[string]any{"x": 10, "y": 10, "width": 4, "height": 4, "tile": 5}, `"width":4`)
	call("level_get_tiles", map[string]any{"x": 10, "y": 10, "width": 2, "height": 1}, `[[5,5]]`)
	call("level_copy_region", map[string]any{"x": 10, "y": 10, "width": 2, "height": 2, "to_x": 20, "to_y": 20}, `"objects_copied":0`)
	call("level_list_tile_objects", map[string]any{}, "Standard")
	call("level_place_tile_object", map[string]any{"name": "Tree", "x": 30, "y": 30}, `"placed"`)
	call("level_create_tile_object", map[string]any{"name": "Patch", "x": 10, "y": 10, "width": 2, "height": 2}, `"saved":"Patch"`)
	call("level_export_tile_objects", map[string]any{"path": filepath.Join(dir, "objects.json")}, `"objects":1`)
	call("level_delete_tile_object", map[string]any{"name": "Patch"}, `"deleted":"Patch"`)
	call("level_import_tile_objects", map[string]any{"path": filepath.Join(dir, "objects.json")}, `"imported":1`)
	call("level_get_tile_info", map[string]any{"x": 10, "y": 10}, `"graal_id"`)
	call("level_get_walkability", map[string]any{"x": 0, "y": 0, "width": 8, "height": 2}, `"rows"`)
	call("level_add_npc", map[string]any{"x": 5, "y": 5, "template": "Door"}, `"image":"door.png"`)
	call("level_add_link", map[string]any{"x": 2, "y": 2, "target_level": "house.nw"}, `"target_x":"30"`)
	call("level_add_sign", map[string]any{"x": 3, "y": 8, "text": "hi"}, `"type":"sign"`)
	call("level_add_chest", map[string]any{"x": 8, "y": 8}, `"item":"greenrupee"`)
	call("level_add_baddy", map[string]any{"x": 40, "y": 8, "baddy_type": 2}, `"baddy_type":2`)
	call("level_update_object", map[string]any{"id": "obj_1", "x": 6}, `"x":6`)
	call("level_get_object", map[string]any{"id": "obj_1"}, `"script"`)
	call("level_export_npc", map[string]any{"id": "obj_1", "path": filepath.Join(dir, "door.npc")}, `"image":"door.png"`)
	call("npc_library_list", map[string]any{"folder": dir}, `"name":"door"`)
	call("level_delete_objects", map[string]any{"type": "baddy"}, `"deleted":1`)
	call("level_list_objects", map[string]any{}, `"count":4`)
	call("level_set_layers", map[string]any{"action": "add"}, `"layer":2`)
	call("level_set_tileset", map[string]any{"tileset": "picso.png"}, `"image_size"`)
	call("level_set_tileset", map[string]any{"tileset": "pics1.png"}, `"image_size"`)
	call("level_list_tilesets", map[string]any{}, "zlttp_tiles_lightworld_day.png")
	call("level_set_tiledefs", map[string]any{"action": "add", "image": "picso.png", "kind": "overlay", "x": 16}, `"managed":[{`)
	call("level_get_tiledefs", map[string]any{}, `"overlay"`)
	call("level_set_tiledefs", map[string]any{"action": "clear"}, `"managed":[]`)
	shot := mcpCall(t, r, "level_screenshot", map[string]any{"width": 48, "height": 48})
	if shot.IsError || len(shot.Content) != 2 {
		t.Fatalf("%+v", shot.Content[0])
	}
	if view := mcpCall(t, r, "level_view_tileset", map[string]any{}); view.IsError {
		t.Fatal(view.Content[0].Text)
	}
	call("level_export_image", map[string]any{"path": filepath.Join(dir, "town.png")}, `"saved"`)
	if f, err := os.Open(filepath.Join(dir, "town.png")); err != nil {
		t.Fatal(err)
	} else {
		img, err := png.Decode(f)
		f.Close()
		if err != nil || img.Bounds().Dx() != 1024 {
			t.Fatal(err, img.Bounds())
		}
		if data, err := os.ReadFile(filepath.Join(dir, "town.png")); err == nil {
			_ = os.WriteFile("../build/mcp-level-shot.png", data, 0o644)
		}
	}
	call("level_undo", map[string]any{}, `"undone":1`)
	call("level_save", map[string]any{"path": filepath.Join(dir, "town.nw")}, `"saved":"town.nw"`)
	call("level_close", map[string]any{}, `"closed":"town.nw"`)
	call("level_open", map[string]any{"path": filepath.Join(dir, "town.nw")}, `"unsaved":false`)
	call("level_get_text", map[string]any{}, "GLEVNW01")
	call("level_open", map[string]any{"bundled": "onlinestartlocal"}, `"opened"`)
	call("level_open_text", map[string]any{"name": "copy", "text": "GLEVNW01\n"}, `"name":"copy.nw"`)
	call("level_save_all", map[string]any{}, `"need_path":["copy.nw"]`)
	gmap := "GRMAP001\nWIDTH 2\nHEIGHT 1\nLEVELNAMES\n\"town.nw\",\"missing.nw\"\nLEVELNAMESEND\n"
	if err := os.WriteFile(filepath.Join(dir, "world.gmap"), []byte(gmap), 0o644); err != nil {
		t.Fatal(err)
	}
	call("level_open", map[string]any{"path": filepath.Join(dir, "world.gmap")}, `"missing_members":["missing.nw"]`)
	call("level_get_info", map[string]any{"level": "town"}, `"kind":"gmap member"`)
	call("level_set_tiles", map[string]any{"level": "town", "x": 0, "y": 0, "tiles": [][]any{{77}}}, `"tiles_written":1`)
	call("level_save", map[string]any{"level": "world.gmap"}, `"files":["world.gmap","town.nw"]`)
	saved, err := level.Open(filepath.Join(dir, "town.nw"))
	if err != nil || saved.Level.GetTile(0, 0, 0) != 77 || saved.Level.Width != 64 || len(saved.Level.Objects) == 0 {
		t.Fatal(err)
	}
}

func TestMCPWorldAndPlayTools(t *testing.T) {
	made, err := os.MkdirTemp("../build", "mcp-world")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(made)
	dir, err := filepath.Abs(made)
	if err != nil {
		t.Fatal(err)
	}
	a := New(nil)
	a.settingsPath = filepath.Join(dir, "settings.json")
	newSmokeHarness(t, a).frame()
	r := a.newMCPRegistry()
	defer assets.SetWorkspace("")
	call := func(name string, args map[string]any, want string) {
		t.Helper()
		if got := mcpText(t, r, name, args); !strings.Contains(got, want) {
			t.Fatalf("%s: want %q in %.900s", name, want, got)
		}
	}
	call("world_terrain_legend", map[string]any{}, `"mountains"`)
	call("gmap_new", map[string]any{"name": "flat", "columns": 2, "rows": 2, "folder": dir, "edge_links": true}, `"saved":true`)
	call("gmap_set_terrain", map[string]any{"seed": 7, "controls": []map[string]any{{"x": 1, "y": 1, "height": 3}}, "spots": []map[string]any{{"x": 8, "y": 8, "height": 2}}}, `"corner_heights"`)
	call("level_undo", map[string]any{}, `"undone":1`)
	result := mcpCall(t, r, "world_generate", map[string]any{"name": "land", "columns": 2, "rows": 1, "shapes": []map[string]any{{"terrain": "water", "shape": "ellipse", "x": 20, "y": 20, "width": 30, "height": 24}}})
	if result.IsError || len(result.Content) != 2 {
		t.Fatalf("%+v", result.Content[0])
	}
	if data, err := base64.StdEncoding.DecodeString(result.Content[1].Data); err == nil {
		_ = os.WriteFile("../build/mcp-world-shot.png", data, 0o644)
	}
	call("gmap_from_levels", map[string]any{"name": "again", "folder": dir, "levels": [][]string{{"flat_a1.nw", "flat_b1.nw"}}}, `"opened"`)
	call("workspace_set_directory", map[string]any{"path": dir}, `"levels":6`)
	call("workspace_find_files", map[string]any{"query": "flat_a", "kind": "level"}, `"matches":2`)
	call("level_new", map[string]any{"name": "walk"}, `"walk.nw"`)
	call("level_add_sign", map[string]any{"x": 14, "y": 10, "text": "a\nb\nc\nd"}, `"sign"`)
	call("level_add_link", map[string]any{"x": 20, "y": 10, "width": 2, "height": 4, "target_level": "flat_b1.nw", "target_x": "5", "target_y": "5"}, `"link"`)
	call("play_start", map[string]any{"x": 10, "y": 11}, `"playing":true`)
	call("play_move", map[string]any{"direction": "right", "tiles": 3}, `"moved":{"x":3,"y":0}`)
	call("play_move", map[string]any{"direction": "right", "tiles": 12}, `"warped_from":"walk.nw"`)
	call("play_get_state", map[string]any{}, `flat_b1`)
	call("play_move", map[string]any{"say": "setnick Tester"}, `"nick":"Tester"`)
	call("play_stop", map[string]any{}, `"playing":false`)
}
