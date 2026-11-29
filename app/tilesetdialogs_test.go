package app

import (
	"os"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestTilesetDialogs(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	h.frame()
	ed := a.activeLevel()
	click := func(id string) {
		h.frame()
		r, ok := ui.DebugRects()[id]
		if !ok {
			t.Fatalf("missing %s", id)
		}
		h.click(r[0]+(r[2]-r[0])/2, r[1]+(r[3]-r[1])/2)
		h.frame()
	}
	click("tilesetEdit")
	if a.tsDlg == nil || a.tsDlg.order {
		renderTo(t, a, "tiledefs-fail")
		t.Fatalf("definitions not open %v %q", ui.DebugRects()["tilesetEdit"], a.status)
	}
	click("tiledefAdd")
	if a.tsDlg.form == nil {
		t.Fatal("form not open")
	}
	click("tiledefBrowse")
	a.tsDlg.form.filter.Editor.SetText("picso.png")
	h.frame()
	renderTo(t, a, "tiledef-picker")
	click("tiledefPick:0")
	click("tiledefOK")
	if len(ed.Tiledefs) != 1 || ed.Tiledefs[0].Image != "picso.png" || ed.TilesetName != "picso.png" {
		t.Fatalf("definition not applied %+v %s", ed.Tiledefs, ed.TilesetName)
	}
	renderTo(t, a, "tiledefs")
	defs, err := parseTiledefs(marshalTiledefs(ed.Tiledefs))
	if err != nil || len(defs) != 1 || defs[0] != ed.Tiledefs[0] {
		t.Fatalf("round trip %+v %v", defs, err)
	}
	click("tiledefVisible:0")
	if ed.Tiledefs[0].Visible || ed.TilesetName != "pics1.png" {
		t.Fatalf("hide not applied %s", ed.TilesetName)
	}
	click("tiledef:0")
	click("tiledefDelete")
	click("tiledefClose")
	if len(ed.Tiledefs) != 0 || a.tsDlg != nil {
		t.Fatal("definition not removed")
	}
	click("tilesetOrder")
	click("tsOrderDown")
	if a.tilesetNames()[1] != "pics1.png" {
		t.Fatalf("order %v", a.tilesetNames())
	}
	renderTo(t, a, "tileset-order")
	click("tsOrderClose")
	dir, err := os.MkdirTemp("../build", "workdir")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	defer assets.SetWorkspace("")
	a.setWorkingDirectory(dir)
	h.frame()
	if assets.Workspace() != dir || CurrentPath() != dir {
		t.Fatal("working directory not set")
	}
}
