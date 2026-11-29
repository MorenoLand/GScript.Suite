package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestConfirmDialogMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	a.showConfirm = true
	a.confirmClear = true
	a.confirmMsg = "Reset the editor to default state? This will reset zoom, pan, selections, UI layout, and all settings."
	renderToSize(t, a, "confirm-reset-575x736", 575, 736)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	box := get("confirm.box")
	msg := get("confirm.message")
	clearBox := get("confirm.clearBox")
	yes, no := get("confirm.yes"), get("confirm.no")
	if box.Dx() != 400 || box.Dy() != 190 {
		t.Fatalf("confirm box %v", box)
	}
	if msg.Min != box.Min.Add(image.Pt(22, 54)) || msg.Max.X != box.Max.X-22 || msg.Dy() != 38 {
		t.Fatalf("confirm message %v box %v", msg, box)
	}
	if clearBox.Min.Y != box.Min.Y+109 || clearBox.Dx() != 16 {
		t.Fatalf("confirm clear box %v box %v", clearBox, box)
	}
	if yes.Dx() != 60 || yes.Dy() != 26 || yes.Min != box.Min.Add(image.Pt(138, 142)) {
		t.Fatalf("confirm yes %v box %v", yes, box)
	}
	if no.Dx() != 53 || no.Dy() != 26 || no.Min != box.Min.Add(image.Pt(208, 142)) {
		t.Fatalf("confirm no %v box %v", no, box)
	}
}

func TestConfirmDialogWithoutClearRow(t *testing.T) {
	a := New(nil)
	a.showConfirm = true
	a.confirmClear = false
	a.confirmMsg = "Switching to sprite mode will remove all actors. Continue?"
	renderToSize(t, a, "confirm-movie-575x736", 575, 736)
	r := ui.DebugRects()
	box, ok := r["confirm.box"]
	if !ok {
		t.Fatal("confirm box not marked")
	}
	if box[2]-box[0] != 400 || box[3]-box[1] != 172 {
		t.Fatalf("confirm box %v want 400x172", box)
	}
	if _, ok := r["confirm.clearBox"]; ok {
		t.Fatal("clear row drawn without confirmClear")
	}
}
