package app

import (
	"testing"

	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestGaniEditScriptDialog(t *testing.T) {
	a := New(nil)
	a.openDocument(&Doc{Kind: KindGani, Title: "a.gani", Gani: gani.New(), GV: newGaniView()})
	h := newSmokeHarness(t, a)
	h.frame()
	r := ui.DebugRects()["ganiScriptButton"]
	h.click((r[0]+r[2])/2, (r[1]+r[3])/2)
	h.frame()
	if a.npcModal == nil || a.npcModal.gani == nil {
		t.Fatal("Edit Script did not open")
	}
	renderTo(t, a, "gani-script")
	a.npcModal.editor.SetText("function onCreated() {}")
	a.saveNPCEditor(a.npcModal)
	if a.npcModal != nil || a.docs[a.active].Gani.Script != "function onCreated() {}" {
		t.Fatal("script not saved")
	}
}

func TestScrollStopsAtContent(t *testing.T) {
	a := New(nil)
	a.showSettings, a.settingsTab = true, 0
	h := newSmokeHarness(t, a)
	h.frame()
	a.settingsGeneralScroll.Offset = 5000
	h.frame()
	h.frame()
	panel, last := ui.DebugRects()["settings.panel.general"], ui.DebugRects()["settings.check:settingsTimelinePreviews"]
	if a.settingsGeneralScroll.Offset != a.settingsGeneralMax || last[3] > panel[3] || a.settingsGeneralMax > 0 && panel[3]-last[3] > 130 {
		t.Fatalf("offset %d max %d last %v panel %v", a.settingsGeneralScroll.Offset, a.settingsGeneralMax, last, panel)
	}
	renderTo(t, a, "settings-scrolled")
}
