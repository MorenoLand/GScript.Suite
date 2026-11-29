package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestLevelRightPanelMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	a.rightTab = 0
	renderToSize(t, a, "level-right-panel", 1000, 700)
	r := ui.DebugRects()
	right := rectOf(r, "right")
	content, bar := rectOf(r, "right.content"), rectOf(r, "right.bar")
	top, row2 := rectOf(r, "tileset.top"), rectOf(r, "tileset.row2")
	palette, selbar := rectOf(r, "tileset.palette"), rectOf(r, "tileset.selbar")
	combo, typeCombo := rectOf(r, "dd:tilesetCombo"), rectOf(r, "dd:tilesetType")
	for _, tab := range []string{"Tileset", "Tile Objects", "Built-In Objects", "Layers"} {
		t.Logf("rtab %s=%v", tab, rectOf(r, "rtab."+tab))
	}
	t.Logf("right=%v content=%v bar=%v top=%v row2=%v palette=%v selbar=%v combo=%v type=%v", right, content, bar, top, row2, palette, selbar, combo, typeCombo)
	off := right.Min.Y - 122
	wantTabs := map[string][2]int{"Tileset": {124, 185}, "Tile Objects": {186, 274}, "Built-In Objects": {276, 386}, "Layers": {388, 452}}
	for name, want := range wantTabs {
		tr := rectOf(r, "rtab."+name)
		if tr.Min.Y-off != want[0] || tr.Max.Y-off != want[1] {
			t.Fatalf("rtab %s=%v want y %v (offset %d)", name, tr, want, off)
		}
	}
	if right.Dx() != 300 || right.Max.X != 1000 || content.Dx() != 265 || bar.Dx() != 35 {
		t.Fatalf("right=%v content=%v bar=%v", right, content, bar)
	}
	if top.Min.Y != right.Min.Y || top.Dy() != 49 || row2.Min.Y != top.Max.Y || row2.Dy() != 49 {
		t.Fatalf("top=%v row2=%v", top, row2)
	}
	if combo.Min.X != right.Min.X+44 || combo.Max.X != right.Max.X-35-8 || combo.Dy() != 32 {
		t.Fatalf("tileset combo %v right %v", combo, right)
	}
	if typeCombo.Min.X != right.Min.X+8 || typeCombo.Max.X != right.Min.X+149 || typeCombo.Dy() != 32 {
		t.Fatalf("type combo %v right %v", typeCombo, right)
	}
	if palette.Min.Y != row2.Max.Y+4 || palette.Max.Y != selbar.Min.Y-4 || selbar.Dy() != 37 || selbar.Max.Y != right.Max.Y {
		t.Fatalf("palette=%v selbar=%v row2=%v right=%v", palette, selbar, row2, right)
	}
	if prim := rectOf(r, "tileset.previewPrimary"); prim != image.Rect(943, 645, 959, 661) {
		t.Fatalf("tile preview %v want 16x16 at 943,645", prim)
	}
	if sec := rectOf(r, "tileset.previewSecondary"); sec != image.Rect(925, 653, 941, 669) {
		t.Fatalf("secondary tile preview %v want 16x16 at 925,653", sec)
	}
}
