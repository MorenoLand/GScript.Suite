package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func tilePromptRect(t *testing.T, name string) image.Rectangle {
	t.Helper()
	v, ok := ui.DebugRects()[name]
	if !ok {
		t.Fatalf("%s not marked", name)
	}
	return image.Rect(v[0], v[1], v[2], v[3])
}

func TestTileObjectPromptGeometry(t *testing.T) {
	a := New(nil)
	a.tileDlg = tileDlgNewGroup
	renderTo(t, a, "tile-prompt-new-group")
	box := tilePromptRect(t, "tile.prompt")
	if box.Dx() != 260 || box.Dy() != 108 {
		t.Fatalf("new group box %v", box)
	}
	title := tilePromptRect(t, "tile.prompt.title")
	input := tilePromptRect(t, "tile.prompt.input")
	ok := tilePromptRect(t, "tile.prompt.ok")
	cancel := tilePromptRect(t, "tile.prompt.cancel")
	if title.Min.Sub(box.Min) != image.Pt(19, 15) || title.Dy() != 20 {
		t.Fatalf("title %v box %v", title, box)
	}
	if input.Min.Sub(box.Min) != image.Pt(19, 35) || input.Dx() != 222 || input.Dy() != 24 {
		t.Fatalf("input %v box %v", input, box)
	}
	if ok.Dx() != 40 || ok.Dy() != 24 || ok.Max.X != box.Max.X-19 || ok.Min.Y != box.Min.Y+69 {
		t.Fatalf("ok %v box %v", ok, box)
	}
	if cancel.Dx() != 61 || cancel.Dy() != 24 || cancel.Max.X != ok.Min.X-8 {
		t.Fatalf("cancel %v ok %v", cancel, ok)
	}
	a.tileDlg = tileDlgDeleteGroup
	a.tileGroups = []string{"Default"}
	a.tileGroup = 0
	renderTo(t, a, "tile-prompt-delete-group")
	box = tilePromptRect(t, "tile.prompt")
	if box.Dx() != 280 || box.Dy() != 109 {
		t.Fatalf("delete group box %v", box)
	}
	title = tilePromptRect(t, "tile.prompt.title")
	ok = tilePromptRect(t, "tile.prompt.ok")
	if title.Min.Sub(box.Min) != image.Pt(21, 17) || title.Dy() != 19 {
		t.Fatalf("delete title %v box %v", title, box)
	}
	if ok.Dx() != 61 || ok.Dy() != 24 || ok.Max.X != box.Max.X-21 || ok.Min.Y != box.Min.Y+68 {
		t.Fatalf("delete ok %v box %v", ok, box)
	}
}
