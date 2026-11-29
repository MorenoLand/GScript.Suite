//go:build !js

package app

import (
	"strings"
	"testing"
)

func TestMCPSettingsTools(t *testing.T) {
	a := New(nil)
	r := a.newMCPRegistry()
	defer a.setCodeScheme("Default")
	text := func(name string, args map[string]any) string {
		return strings.ReplaceAll(mcpText(t, r, name, args), `": `, `":`)
	}
	if got := text("app_list_bundled_files", map[string]any{"kind": "levels"}); !strings.Contains(got, `.nw`) {
		t.Fatalf("bundled %s", got)
	}
	view := mcpCall(t, r, "app_view_image", map[string]any{"image": "pics1.png", "width": 64, "height": 64})
	if view.IsError || len(view.Content) != 2 || view.Content[1].Type != "image" {
		t.Fatalf("view %+v", view.Content[0])
	}
	got := text("app_get_settings", map[string]any{})
	for _, want := range []string{`"playMode":"F4"`, `"play":" "`, `"deselect":"Escape"`, `"undo":"ctrl+z"`, `"HEAD":"head0.png"`, `"font_size":`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
	text("app_update_settings", map[string]any{"color_scheme": "Dracula", "editor": map[string]any{"uiScale": 1.5, "voidColor": "#102030"}, "player": map[string]any{"nick": "Tester", "colors": []any{4.0, nil}},
		"keybinds": map[string]any{"playMode": "F5"}, "gani_editor": map[string]any{"swap_keys": true}, "gani_keybinds": map[string]any{"play": "p", "save": "ctrl+shift+s"}})
	if a.codeScheme != "Dracula" || a.uiScale != 150 || a.voidColor.B != 0x30 || a.player.Nick != "Tester" || a.player.Colors[0] != "red" || a.levelBinding("playMode") != "F5" || !a.swapKeys {
		t.Fatalf("state %s %d %v %+v %s", a.codeScheme, a.uiScale, a.voidColor, a.player, a.levelBinding("playMode"))
	}
	if a.mcpGaniKeybinds()["play"] != "p" || a.mcpGaniKeybinds()["save"] != "ctrl+shift+s" {
		t.Fatalf("gani keys %v", a.mcpGaniKeybinds())
	}
	for _, bad := range []map[string]any{{"editor": map[string]any{"uiScale": "big"}}, {"keybinds": map[string]any{"drawTool": "s"}}, {"gani_editor": map[string]any{"font_size": 13.0}}, {"color_scheme": "Nope"}} {
		if res := mcpCall(t, r, "app_update_settings", bad); !res.IsError {
			t.Fatalf("accepted %v", bad)
		}
	}
	if !mcpNewer("1.2.0", "1.0.9") || mcpNewer("0.1.87", "1.0.0") {
		t.Fatal("version order")
	}
}
