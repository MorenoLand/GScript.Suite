package app

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestTileObjectsPanelMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	a.ensureTileObjects()
	a.rightTab = 1
	a.tileGroup = indexOfString(a.tileGroups, "Standard")
	a.tileObjName = "Bush"
	renderToSize(t, a, "tile-objects-panel", 1000, 700)
	r := ui.DebugRects()
	content := rectOf(r, "right.content")
	off := content.Min.Y - 122
	type wantRect struct {
		name string
		r    image.Rectangle
	}
	wants := []wantRect{
		{"tile.group.label", image.Rect(708, 130+off, 957, 148+off)},
		{"tile.group", image.Rect(708, 152+off, 881, 182+off)},
		{"tile.groupAdd", image.Rect(885, 152+off, 919, 182+off)},
		{"tile.groupDelete", image.Rect(923, 152+off, 957, 182+off)},
		{"tile.object.label", image.Rect(708, 188+off, 957, 206+off)},
		{"tile.object", image.Rect(708, 210+off, 881, 242+off)},
		{"tile.objectAdd", image.Rect(885, 210+off, 919, 242+off)},
		{"tile.objectDelete", image.Rect(923, 210+off, 957, 242+off)},
		{"tile.preview", image.Rect(708, 248+off, 957, 374+off)},
		{"tile.previewArt", image.Rect(769, 248+off, 895, 374+off)},
		{"tile.useStamp", image.Rect(708, 380+off, 957, 402+off)},
		{"tile.export", image.Rect(708, 408+off, 831, 434+off)},
		{"tile.import", image.Rect(835, 408+off, 957, 434+off)},
	}
	for _, w := range wants {
		got := rectOf(r, w.name)
		if got != w.r {
			t.Fatalf("%s=%v want %v", w.name, got, w.r)
		}
	}
}

func TestTileObjectStamp(t *testing.T) {
	a := New(nil)
	ed := a.activeLevel()
	a.ensureTileObjects()
	a.tileGroup = indexOfString(a.tileGroups, "Standard")
	a.tileObjName = "Bush"
	a.useTileObjectStamp(ed)
	clip := a.clipboard
	if !a.pasteActive || clip == nil || clip.w != 2 || clip.h != 2 {
		t.Fatalf("stamp paste=%v clip=%+v", a.pasteActive, clip)
	}
	want := []int{2, 3, 130, 131}
	for i, v := range want {
		if clip.layers[0][i] != v {
			t.Fatalf("stamp tiles %v want %v", clip.layers[0], want)
		}
	}
}

func TestTileObjectGroupsAndPersistence(t *testing.T) {
	dir := filepath.Join("..", "build", "tileobjs-store")
	_ = os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	a := New(nil)
	a.settingsPath = filepath.Join(dir, "settings.json")
	a.ensureTileObjects()
	ed := a.activeLevel()
	ed.Paint(1, 1, 5)
	ed.Paint(2, 1, 7)
	a.selection = level.Selection{Active: true, X1: 1, Y1: 1, X2: 2, Y2: 1}
	a.tileGroup = 0
	a.tileObjName = ""
	a.addTileGroup("Temp")
	a.addTileObjectFromSelection("TestRow")
	if obj := a.tileObjs["Temp"]["TestRow"]; obj == nil || obj.Width != 2 || obj.Height != 1 || obj.Tiles[0][0] != 5 || obj.Tiles[0][1] != 7 {
		t.Fatalf("saved object %+v", obj)
	}
	if _, err := os.Stat(filepath.Join(dir, "tileobjects.json")); err != nil {
		t.Fatalf("store not written: %v", err)
	}
	b := New(nil)
	b.settingsPath = filepath.Join(dir, "settings.json")
	b.ensureTileObjects()
	if idx := indexOfString(b.tileGroups, "Temp"); idx == 0 {
		t.Fatalf("Temp group missing: %v", b.tileGroups)
	}
	if obj := b.tileObjs["Temp"]["TestRow"]; obj == nil || obj.Tiles[0][1] != 7 {
		t.Fatalf("reloaded object %+v", obj)
	}
	b.tileGroup = indexOfString(b.tileGroups, "Temp")
	b.tileObjName = "TestRow"
	b.deleteTileObject()
	if b.tileObjs["Temp"]["TestRow"] != nil {
		t.Fatal("object delete failed")
	}
	b.deleteTileGroup()
	if indexOfString(b.tileGroups, "Temp") != 0 || b.tileGroups[0] == "Temp" {
		t.Fatalf("group delete failed: %v", b.tileGroups)
	}
	b.tileGroup = indexOfString(b.tileGroups, "Standard")
	b.tileObjName = "Bush"
	b.deleteTileObject()
	if b.tileObjs["Standard"]["Bush"] == nil {
		t.Fatal("builtin object was deleted")
	}
}

func TestTileObjectsImportJSON(t *testing.T) {
	a := New(nil)
	a.ensureTileObjects()
	data, _ := json.Marshal(map[string]level.TileObjectGroup{
		"Custom": {"Box": {Width: 1, Height: 1, Tiles: [][]int{{42}}}},
	})
	a.mergeTileObjectsJSON(data)
	if obj := a.tileObjs["Custom"]["Box"]; obj == nil || obj.Tiles[0][0] != 42 {
		t.Fatalf("imported %+v groups %v", obj, a.tileGroups)
	}
	if a.tileGroups[a.tileGroup] != "Custom" || a.tileObjName != "Box" {
		t.Fatalf("selection %v/%q", a.tileGroups[a.tileGroup], a.tileObjName)
	}
}
