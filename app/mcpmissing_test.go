//go:build !js

package app

import (
	"strings"
	"testing"
)

func TestMCPCatalogCovered(t *testing.T) {
	a := New(nil)
	defer a.setCodeScheme("Default")
	r := a.newMCPRegistry()
	if missing := r.Missing(); len(missing) > 0 {
		t.Fatalf("tools without a handler: %v", missing)
	}
	if got := mcpText(t, r, "app_set_custom_css", map[string]any{"example": true}); !strings.Contains(got, "example-theme.css") {
		t.Fatalf("set %s", got)
	}
	if got := mcpText(t, r, "app_get_custom_css", map[string]any{}); !strings.Contains(got, "--canvas-bg") {
		t.Fatal("theme not applied")
	}
	mcpText(t, r, "app_set_custom_css", map[string]any{"css": ""})
	if a.customCSS != "" {
		t.Fatal("theme not removed")
	}
	for _, name := range []string{"remote_status", "remote_call"} {
		if res := mcpCall(t, r, name, map[string]any{"tool": "rc_status"}); !res.IsError {
			t.Fatalf("%s ran without a bridge", name)
		}
	}
	folders := []rcFolder{{"levels/", "*"}, {"levels/", "*.nw"}, {"images/", "*.png"}}
	if got, err := rcDestination("a.nw", folders, ""); err != nil || got != "levels/" {
		t.Fatalf("destination %q %v", got, err)
	}
	if _, err := rcDestination("a.png", folders, "heads"); err == nil {
		t.Fatal("unwritable folder accepted")
	}
	if !rcUnsafe("../x") || !rcUnsafe(`C:\x`) || rcUnsafe("levels/a.nw") {
		t.Fatal("path safety")
	}
}
