package app

import (
	"testing"

	"gioui.org/io/key"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
)

func TestLevelShortcuts(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	h.frame()
	h.frame()
	ed := a.activeLevel()
	press := func(name key.Name, mods key.Modifiers) {
		h.r.Queue(key.Event{Name: name, Modifiers: mods, State: key.Press})
		h.frame()
	}
	grid, snap := ed.ShowGrid, ed.Snap
	press("D", 0)
	if ed.Tool != level.ToolDraw {
		t.Fatalf("draw tool %v", ed.Tool)
	}
	press("G", 0)
	press("M", 0)
	if ed.ShowGrid == grid || ed.Snap == snap {
		t.Fatalf("grid %v snap %v", ed.ShowGrid, ed.Snap)
	}
	a.assignKeybind("level:drawTool", "q")
	a.assignKeybind("level:undo", "ctrl+u")
	ed.Tool = level.ToolSelect
	press("D", 0)
	if ed.Tool != level.ToolSelect {
		t.Fatal("old draw key still active")
	}
	press("Q", 0)
	if ed.Tool != level.ToolDraw {
		t.Fatal("rebound draw key inactive")
	}
	a.keybindCapture = "level:fillTool"
	h.frame()
	press("J", key.ModShift)
	if got := a.levelBinding("fillTool"); got != "shift+j" {
		t.Fatalf("captured %q", got)
	}
	press("J", key.ModShift)
	if ed.Tool != level.ToolFill {
		t.Fatal("captured key inactive")
	}
	for i := range ed.Level.Layers[0].Tiles {
		ed.Level.Layers[0].Tiles[i] = i % 7 * 22
	}
	ed.Touch()
	ed.AddObject(levelfmt.Object{Type: levelfmt.ObjLink, X: 40, Y: 31, Width: 4, Height: 4, NextLevel: "next.nw"})
	press(key.NameF4, 0)
	if !a.playMode {
		t.Fatal("play mode key")
	}
	h.frame()
	press("1", 0)
	press("2", 0)
	h.frame()
	renderTo(t, a, "play-debug")
	if !a.playMouseTile || !a.playColDebug {
		t.Fatalf("debug %v %v", a.playMouseTile, a.playColDebug)
	}
	press(key.NameF4, 0)
	if a.playMode {
		t.Fatal("play mode exit")
	}
	a.showSettings, a.settingsTab = true, 2
	h.frame()
	renderTo(t, a, "settings-level-keys")
}
