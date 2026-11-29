//go:build !js

package app

import (
	"strings"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/script"
)

func TestMCPCheckTools(t *testing.T) {
	a := New(nil)
	r := a.newMCPRegistry()
	ed := a.activeLevel()
	ed.AddObject(levelfmt.Object{Type: levelfmt.ObjNPC, X: 10, Y: 10, Code: "if (x { }"})
	ed.AddObject(levelfmt.Object{Type: levelfmt.ObjSign, X: 12, Y: 12})
	ed.AddObject(levelfmt.Object{Type: levelfmt.ObjLink, X: 20, Y: 20, Width: 2, Height: 1, NextLevel: "gone.nw", NextX: "90", NextY: "playery"})
	got := mcpText(t, r, "level_check", map[string]any{})
	for _, want := range []string{`"kind":"level"`, "syntax error", "This sign has no text.", `target_x is 90, outside a level (0-63).`, `The target level \"gone.nw\" does not exist`, "never set", "Fix the errors, then run level_check again."} {
		if !strings.Contains(strings.ReplaceAll(got, `": `, `":`), want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
	if got := mcpText(t, r, "script_check", map[string]any{"code": "if x"}); !strings.Contains(got, "error") {
		t.Fatalf("script_check %s", got)
	}
	if got := mcpText(t, r, "script_format", map[string]any{"code": "//#CLIENTSIDE\nif (a) {b = {1,\n2}; // note\n}", "strip_comments": true, "indent": "4"}); got != "//#CLIENTSIDE\nif (a) {\n    b = { 1, 2 };\n    }" {
		t.Fatalf("script_format %q", got)
	}
	if got := script.StripBlankLines("a  \n\n\tb\n"); got != "a\n\tb" {
		t.Fatalf("blank %q", got)
	}
}
