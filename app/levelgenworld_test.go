package app

import (
	"crypto/sha256"
	"encoding/hex"
	"image"
	"math"
	"strings"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func lgHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func TestLevelGenWorldMatchesLive(t *testing.T) {
	g := &levelGenTool{W: 128, H: 128}
	g.Grid = lgFilled(128*128, lgPaletteRGB(0))
	seed := 12345.0
	rnd := func() int {
		seed = math.Floor(seed*1103515245 + 12345)
		seed = float64(int64(seed) & 0x7fffffff)
		return int(int64(seed) >> 16)
	}
	blocks := make([]int, 64)
	for i := range blocks {
		blocks[i] = rnd() % 12
	}
	for y := 0; y < 128; y++ {
		for x := 0; x < 128; x++ {
			g.Grid[y*128+x] = lgPaletteRGB(blocks[(y>>4)*8+(x>>4)])
		}
	}
	sprinkle := []int{4, 8, 9, 5, 10}
	for i := 0; i < 50; i++ {
		x, y := (i*37)%128, (i*53)%128
		g.Grid[y*128+x] = lgPaletteRGB(sprinkle[i%5])
	}
	levels := paintLevelGenWorld(g)
	if len(levels) != 4 {
		t.Fatalf("levels %d", len(levels))
	}
	want := []string{
		"d6c599b4164fc2b152507a787afc0fb83c1ac333c2187b707efd8e41186810b4",
		"57989726c256278f55a84cd0c82ec1ac8ab93b57ebbdaf7df20de11492b65b97",
		"62bfaf334798d47534cf19d4378e294de436bd7daa23b4b5712bed8ed56032d1",
		"5e7d8bb5841c84263ef1cdf5ffb6d06e07cea6430c1a2a2e9653c6a78859032d",
	}
	for i, level := range levels {
		text := lgLevelText(level, nil)
		if len(text) != 9279 {
			t.Fatalf("level %d len %d", i, len(text))
		}
		if got := lgHash(text); got != want[i] {
			t.Fatalf("level %d hash %s want %s", i, got, want[i])
		}
	}
	linked := lgLevelText(levels[0], []string{"LINK test.nw 0 0 1 64 61 playery"})
	if got := lgHash(linked); got != "d798fa400d9edbc2bc4cddc63fa5c8fa524f897d08cd155eb08a3752f8d010a2" {
		t.Fatalf("link hash %s", got)
	}
}

func TestLevelGenGmapAndLinks(t *testing.T) {
	g := &levelGenTool{W: 128, H: 128}
	g.Grid = lgFilled(128*128, lgPaletteRGB(0))
	files, gmap, err := buildLevelGenFiles(g, "myworld_", true)
	if err != nil {
		t.Fatal(err)
	}
	if gmap != "myworld" || len(files) != 5 {
		t.Fatalf("gmap %q files %d", gmap, len(files))
	}
	names := []string{"myworld_a1.nw", "myworld_b1.nw", "myworld_a2.nw", "myworld_b2.nw", "myworld.gmap"}
	for i, f := range files {
		if f.Name != names[i] {
			t.Fatalf("file %d %q want %q", i, f.Name, names[i])
		}
	}
	wantGmap := "GRMAP001\r\nWIDTH 2\r\nHEIGHT 2\r\nLEVELNAMES\r\n\"myworld_a1.nw\",\"myworld_b1.nw\"\r\n\"myworld_a2.nw\",\"myworld_b2.nw\"\r\nLEVELNAMESEND\r\n"
	if files[4].Text != wantGmap {
		t.Fatalf("gmap text %q", files[4].Text)
	}
	links := []string{
		"LINK myworld_b1.nw 63 0 1 64 0 playery",
		"LINK myworld_a2.nw 0 63 64 1 playerx 0",
	}
	for _, want := range links {
		if !strings.Contains(files[0].Text, want+"\n") {
			t.Fatalf("level a1 missing %q", want)
		}
	}
	if !strings.Contains(files[1].Text, "LINK myworld_a1.nw 0 0 1 64 61 playery\n") {
		t.Fatal("level b1 missing left link")
	}
}

func TestLevelGenGenerateModalLayout(t *testing.T) {
	a := New(nil)
	a.openUtility(KindLevelGen, "Level Generator")
	renderToSize(t, a, "levelgen-generate", 960, 700)
	a.openLevelGenGenerate(&a.tool.levelGen)
	if a.tool.levelGen.GenStatus != "32 x 32 map: 1 x 1 levels" {
		t.Fatalf("status %q", a.tool.levelGen.GenStatus)
	}
	renderToSize(t, a, "levelgen-generate", 960, 700)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	root := get("levelgen.root")
	card := get("levelgen.gen.card")
	if card.Dx() != 520 || card.Dy() != 239 || card.Min != image.Pt(root.Min.X+(root.Dx()-520)/2, root.Min.Y+(root.Dy()-239)/2) {
		t.Fatalf("card %v root %v", card, root)
	}
	head := get("levelgen.gen.header")
	if head.Min != card.Min.Add(image.Pt(1, 1)) || head.Dy() != 41 {
		t.Fatalf("header %v card %v", head, card)
	}
	body := get("levelgen.gen.body")
	if body.Min != image.Pt(card.Min.X+1, head.Max.Y) || body.Max != card.Max.Add(image.Pt(-1, -1)) {
		t.Fatalf("body %v", body)
	}
	closeR := get("levelgen.gen.close")
	if closeR.Dx() != 54 || closeR.Dy() != 24 || closeR.Max != image.Pt(head.Max.X-12, head.Min.Y+32) {
		t.Fatalf("close %v", closeR)
	}
	out, pre := get("lgGenOutput"), get("lgGenPrefix")
	if out.Min != image.Pt(body.Min.X+12+98, body.Min.Y+12+3) || out.Dy() != 30 {
		t.Fatalf("output %v", out)
	}
	if pre.Min != image.Pt(body.Min.X+12+98, body.Min.Y+12+36+10+3) || pre.Dx() != 396 {
		t.Fatalf("prefix %v", pre)
	}
	links := get("levelgen.gen.links")
	if links.Min.Y != body.Min.Y+12+36+10+36+10 || links.Dy() != 18 {
		t.Fatalf("links %v", links)
	}
	status := get("levelgen.gen.status")
	if status.Min.Y != links.Max.Y+10 {
		t.Fatalf("status %v links %v", status, links)
	}
	confirm := get("levelgen.gen.confirm")
	if confirm.Max != image.Pt(card.Max.X-13, status.Max.Y+10+24) || confirm.Dy() != 24 {
		t.Fatalf("confirm %v card %v", confirm, card)
	}
	a.runLevelGenGenerate(&a.tool.levelGen, true)
	if a.tool.levelGen.GenStatus != "Map width and height must both be multiples of 64." {
		t.Fatalf("validation %q", a.tool.levelGen.GenStatus)
	}
}
