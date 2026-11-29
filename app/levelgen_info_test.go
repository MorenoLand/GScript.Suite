package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestLevelGenInfoMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	a.openUtility(KindLevelGen, "Level Generator")
	renderToSize(t, a, "levelgen-info", 960, 700)
	a.tool.levelGen.ShowInfo = true
	renderToSize(t, a, "levelgen-info", 960, 700)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	card := get("levelgen.info.card")
	root := get("levelgen.root")
	if card.Dx() != 760 || card.Dy() != 574 || card.Min != image.Pt(root.Min.X+(root.Dx()-760)/2, root.Min.Y+(root.Dy()-574)/2) {
		t.Fatalf("card %v root %v winH %d", card, root, a.winH)
	}
	head := get("levelgen.info.header")
	if head.Min != card.Min.Add(image.Pt(1, 1)) || head.Dy() != 41 || head.Max.X != card.Max.X-1 {
		t.Fatalf("header %v", head)
	}
	body := get("levelgen.info.body")
	if body.Min != image.Pt(card.Min.X+1, head.Max.Y) || body.Max != card.Max.Add(image.Pt(-1, -1)) || body.Dy() != 531 {
		t.Fatalf("body %v card %v", body, card)
	}
	title := get("levelgen.info.title")
	if title.Min.X != head.Min.X+12 || title.Max.X != head.Max.X-80 {
		t.Fatalf("title %v", title)
	}
	closeR := get("levelgen.info.close")
	if closeR.Dx() != 54 || closeR.Dy() != 24 || closeR.Max != image.Pt(head.Max.X-12, head.Min.Y+32) {
		t.Fatalf("close %v head %v", closeR, head)
	}
	img1 := get("levelgen.info.image1")
	if img1.Dx() != 347 || img1.Dy() != 130 || img1.Min.Y != body.Min.Y+14+2*18+12 {
		t.Fatalf("image1 %v body %v", img1, body)
	}
	img2 := get("levelgen.info.image2")
	if img2.Dx() != 390 || img2.Dy() != 132 {
		t.Fatalf("image2 %v", img2)
	}
	table := get("levelgen.info.table")
	if table.Dx() != 720 || table.Dy() != 288 || table.Min.X != body.Min.X+14 {
		t.Fatalf("table %v", table)
	}
	content := get("levelgen.info.content")
	if content.Min != image.Pt(body.Min.X+14, body.Min.Y+14) || content.Dy() <= body.Dy()-28 {
		t.Fatalf("content %v body %v", content, body)
	}
	a.tool.levelGen.InfoScroll = 1 << 20
	renderToSize(t, a, "levelgen-info-scrolled", 960, 700)
	r = ui.DebugRects()
	body = image.Rect(r["levelgen.info.body"][0], r["levelgen.info.body"][1], r["levelgen.info.body"][2], r["levelgen.info.body"][3])
	content = image.Rect(r["levelgen.info.content"][0], r["levelgen.info.content"][1], r["levelgen.info.content"][2], r["levelgen.info.content"][3])
	if content.Max.Y != body.Max.Y-14 || content.Min.Y >= body.Min.Y {
		t.Fatalf("scrolled content %v body %v", content, body)
	}
}
