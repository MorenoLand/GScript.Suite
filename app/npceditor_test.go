package app

import (
	"image"
	"testing"

	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func rectOf(m map[string][4]int, name string) image.Rectangle {
	v, ok := m[name]
	if !ok {
		return image.Rectangle{}
	}
	return image.Rect(v[0], v[1], v[2], v[3])
}

func TestNPCEditorModalMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	d := a.docs[a.active]
	d.Level.Level.Objects = []levelfmt.Object{{Type: levelfmt.ObjNPC, X: 5, Y: 5, Image: "npc.png", Code: "function onCreated() {\n}\n"}}
	a.openNPCEditor(d, 0)
	if a.npcModal == nil {
		t.Fatal("modal not open")
	}
	renderToSize(t, a, "npc-editor-modal", 1000, 700)
	rects := ui.DebugRects()
	r := rectOf(rects, "npcDialog")
	if r.Dx() != 680 || r.Dy() < 280 {
		t.Fatalf("dialog %v want 680x>=280", r)
	}
	title, editor, footer := rectOf(rects, "npcTitle"), rectOf(rects, "npcEditor"), rectOf(rects, "npcFooter")
	if title.Min.X != r.Min.X+2 || title.Dx() != r.Dx()-4 || title.Dy() != 34 {
		t.Fatalf("title %v in %v", title, r)
	}
	if editor.Min.Y != title.Max.Y || editor.Max.Y != footer.Min.Y || editor.Dx() != r.Dx()-4 {
		t.Fatalf("editor %v title %v footer %v", editor, title, footer)
	}
	if footer.Dy() != 41 || footer.Max.Y != r.Max.Y-2 {
		t.Fatalf("footer %v in %v", footer, r)
	}
	test, cancel, save := rectOf(rects, "npc.npcTest"), rectOf(rects, "npc.npcCancel"), rectOf(rects, "npc.npcSave")
	if test.Min.X != r.Min.X+14 || test.Min.Y != footer.Min.Y+8 || test.Dx() != 69 || test.Dy() != 25 {
		t.Fatalf("test button %v", test)
	}
	if save.Max.X != r.Max.X-14 || save.Min.Y != footer.Min.Y+8 || save.Dx() != 60 || save.Dy() != 25 {
		t.Fatalf("save button %v", save)
	}
	if cancel.Max.X != save.Min.X-8 || cancel.Dx() != 67 || cancel.Dy() != 25 {
		t.Fatalf("cancel button %v save %v", cancel, save)
	}
}

func TestNPCEditorDragAndResize(t *testing.T) {
	a := New(nil)
	d := a.docs[a.active]
	d.Level.Level.Objects = []levelfmt.Object{{Type: levelfmt.ObjNPC, X: 5, Y: 5, Image: "npc.png"}}
	h := newSmokeHarness(t, a)
	a.openNPCEditor(d, 0)
	h.frame()
	h.frame()
	rect := func(name string) image.Rectangle { return rectOf(ui.DebugRects(), name) }
	before := rect("npcDialog")
	at := rect("npcTitle").Min.Add(image.Pt(100, 17))
	h.dragButton(at.X, at.Y, at.X+30, at.Y+20, pointer.ButtonPrimary)
	h.frame()
	h.frame()
	moved := rect("npcDialog")
	if moved.Min.Sub(before.Min) != image.Pt(30, 20) {
		t.Fatalf("moved %v to %v", before, moved)
	}
	grip := rect("npcResize").Min.Add(image.Pt(7, 7))
	h.dragButton(grip.X, grip.Y, grip.X+41, grip.Y+33, pointer.ButtonPrimary)
	h.frame()
	h.frame()
	if sized := rect("npcDialog"); sized.Min != moved.Min || sized.Size() != moved.Size().Add(image.Pt(41, 33)) {
		t.Fatalf("resized %v to %v", moved, sized)
	}
}

func TestNPCEditorSave(t *testing.T) {
	a := New(nil)
	d := a.docs[a.active]
	d.Level.Level.Objects = []levelfmt.Object{{Type: levelfmt.ObjNPC, X: 5, Y: 5, Image: "npc.png", Code: "old"}}
	a.openNPCEditor(d, 0)
	a.npcModal.editor.SetText("function onCreated() { say2(\"hi\"); }")
	a.npcModal.imageText = " npc2.png "
	a.saveNPCEditor(a.npcModal)
	o := d.Level.Level.Objects[0]
	if o.Code != "function onCreated() { say2(\"hi\"); }" || o.Image != "npc2.png" {
		t.Fatalf("saved code %q image %q", o.Code, o.Image)
	}
	if a.npcModal != nil || !d.Level.Dirty {
		t.Fatalf("modal %v dirty %v", a.npcModal != nil, d.Level.Dirty)
	}
}

func TestScriptLint(t *testing.T) {
	if got := lintScript("function f() {\n  return (1 + 2);\n}"); len(got) != 0 {
		t.Fatalf("valid flagged: %v", got)
	}
	if got := lintScript("function f() {\n  return (1;\n}"); len(got) == 0 {
		t.Fatal("unbalanced paren not flagged")
	}
	if got := lintScript("var s = 'abc;"); len(got) == 0 {
		t.Fatal("unterminated string not flagged")
	}
	if got := lintScript("// {\nvar x = 1;"); len(got) != 0 {
		t.Fatalf("comment flagged: %v", got)
	}
}
