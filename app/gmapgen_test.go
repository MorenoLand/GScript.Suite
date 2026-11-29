package app

import (
	"strings"
	"testing"
)

func TestGmapFilesMatchReference(t *testing.T) {
	g := &gmapGenTool{W: "2", H: "2", CX: "2", CY: "1", Name: "mymap", Tileset: "picso.png", Links: true, Numbered: true}
	files, prefix, err := gmapFiles(g)
	if err != nil || prefix != "mymap" || len(files) != 5 {
		t.Fatalf("%v %q %d", err, prefix, len(files))
	}
	want := "GRMAP001\nWIDTH 2\nHEIGHT 2\nTILESET picso.png\nLEVELNAMES\n\"mymap_00-00.nw\",\"mymap_00-00.nw\"\n\"mymap_00-01.nw\",\"mymap_00-01.nw\"\nLEVELNAMESEND\n"
	if files[4].name != "mymap.gmap" || files[4].content != want {
		t.Fatalf("gmap %q", files[4].content)
	}
	first := files[0].content
	if !strings.HasPrefix(first, "GLEVNW01\nBOARD 0 0 64 0 f/f/") || !strings.HasSuffix(first, "TILESET picso.png\nLINK mymap_00-00.nw 63 0 1 64 0 playery\nLINK mymap_00-01.nw 0 63 64 1 playerx 0\n") {
		t.Fatalf("level %q", first[len(first)-200:])
	}
	g.Numbered, g.Terrain, g.Seed, g.Height, g.Chaos, g.LevH, g.LevChaos = false, true, "7", "4", "0.6", "0", "0.6"
	files, _, err = gmapFiles(g)
	if err != nil || files[0].name != "mymap_aa-aa.nw" || files[3].name != "mymap_ab-ab.nw" {
		t.Fatalf("lettered %v %q", err, files[0].name)
	}
	if !strings.Contains(files[0].content, "TILESET picso.png 5\n") || !strings.Contains(files[4].content, "GENSEED 7\n") || !strings.Contains(files[4].content, "RANDOMSEEDSEND\n") {
		t.Fatalf("terrain %q", files[4].content)
	}
	if _, _, err := gmapFiles(&gmapGenTool{W: "2", H: "2", CX: "1", CY: "1"}); err == nil {
		t.Fatal("empty prefix accepted")
	}
}

func TestRenderGmapTerrainDialog(t *testing.T) {
	a := New(nil)
	a.showGmap = true
	a.tool.gmapGen.Terrain = true
	renderToSize(t, a, "gmap-dialog-terrain", 960, 700)
}
