package app

import (
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestScriptCompletionAndHover(t *testing.T) {
	a := New(nil)
	a.ref.api = []refFunction{
		{Name: "showimg", Params: []any{"index", "image", "x", "y"}, Scope: "client", Description: "Shows an image on the screen.", Example: "showimg(200, \"door.png\", 30, 30);"},
		{Name: "show", Scope: "client"}, {Name: "setimg", Params: []any{"filename"}}, {Name: "$pref::name", Returns: "string"},
	}
	if got := scriptSuggestions(a.ref.api, "sho"); len(got) != 2 || got[0].Label != "show" || got[0].TextEdit.NewText != "show($0)" || got[1].TextEdit.NewText != "showimg(${1:index}, ${2:image}, ${3:x}, ${4:y})" {
		t.Fatalf("suggestions %+v", got)
	}
	if got := scriptSuggestions(a.ref.api, "$"); len(got) != 1 || got[0].Kind != "variable" || got[0].Description != "→ string" {
		t.Fatalf("variables %+v", got)
	}
	h := newSmokeHarness(t, a)
	ed := a.activeLevel()
	ed.AddObject(levelfmt.Object{Type: levelfmt.ObjNPC, X: 10, Y: 10, Code: "function onCreated() {\n  showimg(1, \"a.png\", 2, 3);\n  \n}\nif (x)\n  say(y)\n"})
	a.openNPCEditor(a.docs[a.active], len(ed.Level.Objects)-1)
	h.frame()
	h.frame()
	m := a.npcModal
	area := ui.DebugRects()["npcEditor"]
	h.now = h.now.Add(time.Second)
	h.click(area[0]+300, area[3]-8)
	h.frame()
	caret, _ := m.editor.ConvertPos(2, 2)
	m.editor.SetCaret(caret, caret)
	h.frame()
	for _, ch := range "sho" {
		start, end := m.editor.Selection()
		h.r.Queue(key.EditEvent{Range: key.Range{Start: start, End: end}, Text: string(ch)}, key.SelectionEvent{Start: start + 1, End: start + 1})
		h.frame()
	}
	h.frame()
	if m.assist == nil || !m.assist.completion.IsActive() {
		t.Fatalf("completion inactive, text %q", m.editor.Text())
	}
	renderTo(t, a, "script-complete")
	h.r.Queue(key.Event{Name: key.NameDownArrow, State: key.Press})
	h.frame()
	h.r.Queue(key.Event{Name: key.NameReturn, State: key.Press})
	h.frame()
	h.frame()
	if got := m.editor.Text(); !strings.Contains(got, "\n  showimg(index, image, x, y)\n") {
		t.Fatalf("confirmed text %q", got)
	}
	_, at := m.editor.ConvertPos(1, 5)
	for _, dx := range []float32{60, 62} {
		h.r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32(area[0])+dx, float32(area[1])+at.Y-4)})
		h.frame()
	}
	for range 4 {
		h.now = h.now.Add(500 * time.Millisecond)
		h.frame()
	}
	if m.assist.hover == nil || m.assist.hover.Name != "showimg" {
		t.Fatalf("hover %+v at %v", m.assist.hover, at)
	}
	renderTo(t, a, "script-hover")
	h.frame()
	test := ui.DebugRects()["npc.npcTest"]
	h.now = h.now.Add(time.Second)
	h.click(test[0]+10, test[1]+10)
	h.frame()
	renderTo(t, a, "script-lint")
	if len(m.out) == 0 || !m.out[len(m.out)-1].Warning {
		t.Fatalf("lint %v", m.out)
	}
	h.now = h.now.Add(time.Second)
	h.click(area[0]+300, area[1]+int(at.Y)+90)
	h.frame()
	h.r.Queue(key.Event{Name: key.NameEscape, State: key.Press})
	h.frame()
	for _, ch := range "sho" {
		start, end := m.editor.Selection()
		h.r.Queue(key.EditEvent{Range: key.Range{Start: start, End: end}, Text: string(ch)}, key.SelectionEvent{Start: start + 1, End: start + 1})
		h.frame()
	}
	h.frame()
	if a.npcModal != m || !m.assist.completion.IsActive() {
		t.Fatalf("completion before escape: dialog %v text %q", a.npcModal == m, m.editor.Text())
	}
	h.r.Queue(key.Event{Name: key.NameEscape, State: key.Press})
	h.frame()
	h.frame()
	if a.npcModal != m || m.assist.completion.IsActive() {
		t.Fatalf("escape: dialog open %v popup %v", a.npcModal == m, m.assist.completion.IsActive())
	}
}
