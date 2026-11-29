package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestBuiltInObjectsPanelMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	a.rightTab = 2
	renderToSize(t, a, "level-builtin-panel", 1000, 700)
	r := ui.DebugRects()
	content := rectOf(r, "right.content")
	group := rectOf(r, "builtin.group")
	npc := rectOf(r, "builtin.npcGroup")
	title := rectOf(r, "builtin.npcTitle")
	refresh := rectOf(r, "builtin.npcRefresh")
	table := rectOf(r, "builtin.npcTable")
	if group.Min != content.Min.Add(image.Pt(16, 16)) || group.Dx() != 233 || group.Dy() != 275 {
		t.Fatalf("group %v content %v", group, content)
	}
	if list := rectOf(r, "builtin.npcList"); !list.In(npc) || list.Min.Y != table.Max.Y || list.Dy() != 20 {
		t.Fatalf("npc list %v npc %v", list, npc)
	}
	if npc.Min != image.Pt(group.Min.X, group.Max.Y+8) || npc.Dx() != 233 || npc.Dy() != 89 {
		t.Fatalf("npc group %v group %v", npc, group)
	}
	if title.Min != npc.Min.Add(image.Pt(9, 11)) || title.Dy() != 18 {
		t.Fatalf("npc title %v npc %v", title, npc)
	}
	if refresh.Max.X != npc.Max.X-9 || refresh.Min.Y != npc.Min.Y+9 || refresh.Dx() != 34 || refresh.Dy() != 22 {
		t.Fatalf("npc refresh %v npc %v", refresh, npc)
	}
	if table.Min != npc.Min.Add(image.Pt(10, 36)) || table.Max.X != npc.Max.X-10 || table.Dy() != 23 {
		t.Fatalf("npc table %v npc %v", table, npc)
	}
}
