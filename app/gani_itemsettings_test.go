package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestGaniItemFrameSettingsMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	_, gv, _ := a.activeGani()
	gv.settingsScroll.Offset = 600
	renderToSize(t, a, "gani-item-frame-settings", 1000, 700)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	item, frame := get("ganiItemGroup"), get("ganiFrameGroup")
	ani, hist := get("ganiAniGroup"), get("ganiHistoryGroup")
	if ani.Dx() != 223 || ani.Dy() != 373 || hist.Dx() != 223 || hist.Dy() != 110 {
		t.Fatalf("ani %v history %v", ani, hist)
	}
	if hist.Min.Y != ani.Max.Y+16 || item.Min.Y != hist.Max.Y+16 {
		t.Fatalf("group flow ani %v history %v item %v", ani, hist, item)
	}
	undo, redo, clear := get("ganiHistUndo"), get("ganiHistRedo"), get("ganiHistClear")
	if undo.Min != hist.Min.Add(image.Pt(9, 71)) || undo.Dx() != 66 || undo.Dy() != 30 {
		t.Fatalf("history undo %v history %v", undo, hist)
	}
	if redo.Min != hist.Min.Add(image.Pt(79, 71)) || redo.Dx() != 66 || clear.Min != hist.Min.Add(image.Pt(149, 71)) || clear.Max.X != hist.Max.X-9 {
		t.Fatalf("history redo %v clear %v history %v", redo, clear, hist)
	}
	if item.Dx() != 223 || item.Dy() != 444 {
		t.Fatalf("item group %v", item)
	}
	if frame.Dx() != 223 || frame.Dy() != 261 || frame.Min.X != item.Min.X || frame.Min.Y != item.Max.Y+16 {
		t.Fatalf("frame group %v item %v", frame, item)
	}
	sid := get("ganiItemSpriteID")
	if sid.Min != item.Min.Add(image.Pt(17, 99)) || sid.Max.X != item.Max.X-17 || sid.Dy() != 30 {
		t.Fatalf("sprite id %v item %v", sid, item)
	}
	layer := get("ganiItemLayer")
	if layer.Min != item.Min.Add(image.Pt(17, 163)) || layer.Dy() != 30 {
		t.Fatalf("layer %v item %v", layer, item)
	}
	px, py := get("ganiItemPosX"), get("ganiItemPosY")
	if px.Min != item.Min.Add(image.Pt(17, 325)) || py.Min != item.Min.Add(image.Pt(17, 389)) {
		t.Fatalf("pos %v %v item %v", px, py, item)
	}
	back, fwd := get("ganiItemBack"), get("ganiItemFwd")
	up, left := get("ganiDirUp"), get("ganiDirLeft")
	down, right := get("ganiDirDown"), get("ganiDirRight")
	if back.Min != item.Min.Add(image.Pt(36, 211)) || back.Dx() != 32 || fwd.Min != item.Min.Add(image.Pt(36, 249)) {
		t.Fatalf("reorder %v %v item %v", back, fwd, item)
	}
	if up.Min != item.Min.Add(image.Pt(114, 211)) || left.Min != item.Min.Add(image.Pt(76, 249)) || down.Min != item.Min.Add(image.Pt(114, 249)) || right.Min != item.Min.Add(image.Pt(152, 249)) {
		t.Fatalf("direction pad up %v left %v down %v right %v item %v", up, left, down, right, item)
	}
	fpos, dur := get("ganiFramePosition"), get("ganiFrameDuration")
	if fpos.Min != frame.Min.Add(image.Pt(9, 61)) || fpos.Max.X != frame.Max.X-9 || fpos.Dy() != 30 {
		t.Fatalf("frame position %v frame %v", fpos, frame)
	}
	if dur.Min != frame.Min.Add(image.Pt(9, 125)) || dur.Dy() != 30 {
		t.Fatalf("frame duration %v frame %v", dur, frame)
	}
	add, del, load := get("ganiAddSound"), get("ganiDelSound"), get("ganiLoadSound")
	if add.Min != frame.Min.Add(image.Pt(9, 189)) || add.Dx() != 67 || add.Dy() != 34 || del.Min != frame.Min.Add(image.Pt(78, 189)) || load.Min != frame.Min.Add(image.Pt(147, 189)) || load.Max.X != frame.Max.X-9 {
		t.Fatalf("sound buttons %v %v %v frame %v", add, del, load, frame)
	}
	wright, wleft := get("gani.right"), get("gani.left")
	bar, drop := get("ganiDirectionBar"), get("ganiDirectionDropdown")
	if bar.Min.X != wright.Min.X+1 || bar.Max.X != wright.Max.X-10 || bar.Dy() != 47 {
		t.Fatalf("direction bar %v right %v", bar, wright)
	}
	if drop.Min.X != bar.Min.X+71 || drop.Max.X != bar.Max.X-8 || drop.Dy() != 30 || drop.Dx() != 160 {
		t.Fatalf("direction dropdown %v bar %v", drop, bar)
	}
	tool := get("ganiSpriteToolbar:gsAdd")
	browse := get("ganiSpriteToolbar:gsBrowse")
	if tool.Min != wleft.Min.Add(image.Pt(8, 8)) || tool.Dx() != 32 || browse.Min != wleft.Min.Add(image.Pt(224, 8)) {
		t.Fatalf("sprite toolbar add %v browse %v left %v", tool, browse, wleft)
	}
}

func TestGaniTimelinePlaybackRow(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	renderToSize(t, a, "gani-timeline-row", 1000, 700)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	tl := get("gani.timeline")
	y := tl.Max.Y - 51 + 9
	want := []struct {
		id string
		x  int
	}{
		{"gPlay", 8}, {"gStop", 44}, {"gNewFrame", 80}, {"gDelFrame", 116},
		{"gCopyFrame", 152}, {"gPasteBefore", 188}, {"gPasteAfter", 224},
		{"gReverse", 260}, {"gUndo", 305}, {"gRedo", 341},
	}
	for _, w := range want {
		got := get("ganiTimelineBtn:" + w.id)
		if got.Min != image.Pt(tl.Min.X+w.x, y) || got.Dx() != 32 || got.Dy() != 32 {
			t.Fatalf("%s %v want (%d,%d) 32x32", w.id, got, tl.Min.X+w.x, y)
		}
	}
	card0, card1 := get("ganiFrameCard:0"), get("ganiFrameCard:1")
	strip := get("ganiTimelineStrip")
	if card0.Min != image.Pt(strip.Min.X+2, strip.Min.Y+21) || card0.Dx() != 72 || card0.Dy() != 110 {
		t.Fatalf("card0 %v strip %v", card0, strip)
	}
	if card1.Min.X != card0.Min.X+75 {
		t.Fatalf("card stride %v %v", card0, card1)
	}
}

func TestGaniSpriteThumbNativeSize(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	renderToSize(t, a, "gani-sprite-thumbs", 1000, 700)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	card := get("gani.sprite:0")
	thumb := get("gani.spriteThumb:0")
	if thumb.Dx() != 24 || thumb.Dy() != 12 {
		t.Fatalf("shadow thumb %v want 24x12", thumb)
	}
	if thumb.Min != card.Min.Add(image.Pt(29, 35)) {
		t.Fatalf("shadow thumb %v card %v", thumb, card)
	}
}

func TestGaniSpritePickerLayout(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	a.active = len(a.docs) - 1
	_, gv, _ := a.activeGani()
	gv.spriteEditScroll.Offset = 1307
	renderToSize(t, a, "gani-sprite-picker", 1000, 700)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	prev, next := get("ganiSpritePrev"), get("ganiSpriteNext")
	caption, picker := get("ganiAttachCaption"), get("ganiSpritePicker")
	if prev.Dx() != 32 || prev.Dy() != 32 || next.Min.X != prev.Max.X+8 {
		t.Fatalf("stepper prev %v next %v", prev, next)
	}
	if caption.Min.Y != prev.Min.Y+64 || caption.Dx() != 259 || caption.Dy() != 16 {
		t.Fatalf("caption %v prev %v", caption, prev)
	}
	if picker.Min.Y != caption.Min.Y+20 || picker.Dx() != 259 || picker.Dy() != 200 {
		t.Fatalf("picker %v caption %v", picker, caption)
	}
	card := get("gani.spritePick:0")
	if card.Min != picker.Min.Add(image.Pt(4, 0)) || card.Dx() != 81 || card.Dy() != 105 {
		t.Fatalf("picker card %v picker %v", card, picker)
	}
}
