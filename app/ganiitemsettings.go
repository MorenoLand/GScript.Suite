package app

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

// drawGaniItemFrameSettings reproduces the old canvas item and frame groups at
// their measured offsets (Item 444px, Frame Settings 261px).
func (a *App) drawGaniItemFrameSettings(c *ui.Context, r image.Rectangle, an *gani.Animation, gv *ganiView, y int) (bottom int) {
	gx0 := r.Min.X + 9
	gx1 := r.Max.X - 18
	box := func(title string, height int) image.Rectangle {
		br := image.Rect(gx0, y, gx1, y+height)
		ui.Fill(c.Ops(), br, c.Th.Panel)
		ui.Stroke(c.Ops(), br, 1, c.Th.Border)
		c.Text(image.Rect(br.Min.X+9, br.Min.Y+7, br.Max.X-8, br.Min.Y+25), title, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		y = br.Max.Y + 16
		return br
	}
	item := box("Item", 444)
	ui.MarkRect("ganiItemGroup", item)
	dir := gv.dir
	if dir < 0 || dir > 3 {
		dir = 2
	}
	var pieces []gani.Piece
	if gv.frame >= 0 && gv.frame < len(an.Frames) {
		pieces = an.Frames[gv.frame].Dirs[dir]
	}
	var pc *gani.Piece
	if gv.pieceSel >= 0 && gv.pieceSel < len(pieces) {
		pc = &pieces[gv.pieceSel]
	}
	var names []string
	for i := range pieces {
		idx := pieces[i].SpriteIndex
		sp := an.Sprites[idx]
		label := strconv.Itoa(idx)
		if sp != nil && sp.Comment != "" {
			label += ": " + sp.Comment
		}
		names = append(names, label)
	}
	// Item combo. The reference combo always begins with a "(none)" entry.
	comboR := image.Rect(item.Min.X+9, item.Min.Y+35, item.Max.X-9, item.Min.Y+65)
	comboNames := append([]string{"(none)"}, names...)
	sel := 0
	if gv.pieceSel >= 0 && gv.pieceSel < len(names) {
		sel = gv.pieceSel + 1
	}
	a.dropdownButton(c, "ganiItemCombo", comboR, comboNames[sel], comboNames, sel, func(i int) {
		if i == 0 {
			gv.pieceSel = -1
			gv.pieceSelSet = map[int]bool{}
			gv.inputs = map[string]*ui.InputState{}
			return
		}
		i--
		if i >= 0 && i < len(pieces) {
			gv.pieceSel = i
			gv.pieceSelSet = map[int]bool{i: true}
			gv.selected = pieces[i].SpriteIndex
			gv.inputs = map[string]*ui.InputState{}
		}
	})

	label := func(text string, yy int) {
		c.Text(image.Rect(item.Min.X+17, yy, item.Max.X-17, yy+18), text, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	}
	field := func(yy int, value string) *ui.InputState {
		inR := image.Rect(item.Min.X+17, yy, item.Max.X-17, yy+30)
		ui.Sunken(c.Ops(), inR, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
		return a.input("ganiItemField")
	}
	label("Sprite ID:", item.Min.Y+73)
	idR := image.Rect(item.Min.X+17, item.Min.Y+99, item.Max.X-17, item.Min.Y+129)
	ui.MarkRect("ganiItemSpriteID", idR)
	ui.Sunken(c.Ops(), idR, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
	sid := ""
	if len(names) > 0 {
		sid = strconv.Itoa(pieces[clamp(gv.pieceSel, 0, len(pieces)-1)].SpriteIndex)
	}
	c.TextMid(image.Rect(idR.Min.X+7, idR.Min.Y, idR.Max.X-7, idR.Max.Y), sid, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)

	label("Layer:", item.Min.Y+137)
	layR := image.Rect(item.Min.X+17, item.Min.Y+163, item.Max.X-17, item.Min.Y+193)
	ui.MarkRect("ganiItemLayer", layR)
	ui.Sunken(c.Ops(), layR, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
	lay := ""
	if pc != nil {
		lay = strconv.Itoa(gv.pieceSel)
	}
	c.Text(image.Rect(layR.Min.X+7, layR.Min.Y, layR.Max.X-7, layR.Max.Y), lay, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)

	// Layer reorder and direction buttons at the reference offsets.
	bs := 32
	backR := image.Rect(item.Min.X+36, item.Min.Y+211, item.Min.X+36+bs, item.Min.Y+211+bs)
	fwdR := image.Rect(item.Min.X+36, item.Min.Y+249, item.Min.X+36+bs, item.Min.Y+249+bs)
	ui.MarkRect("ganiItemBack", backR)
	ui.MarkRect("ganiItemFwd", fwdR)
	if c.Button(a.bs("ganiItemBack"), backR, "L-", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 1, Tooltip: "Move Backward"}) {
		if gv.pieceSel > 0 && gv.pieceSel < len(pieces) {
			a.ganiSnapshot(an, gv)
			pieces[gv.pieceSel], pieces[gv.pieceSel-1] = pieces[gv.pieceSel-1], pieces[gv.pieceSel]
			gv.pieceSel--
			a.markGaniDirty(a.docs[a.active])
		}
	}
	if c.Button(a.bs("ganiItemFwd"), fwdR, "L+", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 1, Tooltip: "Move Forward"}) {
		if gv.pieceSel >= 0 && gv.pieceSel < len(pieces)-1 {
			a.ganiSnapshot(an, gv)
			pieces[gv.pieceSel], pieces[gv.pieceSel+1] = pieces[gv.pieceSel+1], pieces[gv.pieceSel]
			gv.pieceSel++
			a.markGaniDirty(a.docs[a.active])
		}
	}
	dirBtn := func(id string, x, yy int, text string, d int) {
		r := image.Rect(item.Min.X+x, item.Min.Y+211+yy, item.Min.X+x+bs, item.Min.Y+211+yy+bs)
		ui.MarkRect(id, r)
		if c.Button(a.bs(id), r, text, ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 1}) {
			gv.dir = d
			gv.pieceSel = -1
		}
	}
	dirBtn("ganiDirUp", 114, 0, "\u25b2", 0)
	dirBtn("ganiDirLeft", 76, 38, "\u25c0", 1)
	dirBtn("ganiDirDown", 114, 38, "\u25bc", 2)
	dirBtn("ganiDirRight", 152, 38, "\u25b6", 3)

	label("Pos X:", item.Min.Y+299)
	px := ""
	if pc != nil {
		px = strconv.Itoa(pc.XOffset)
	}
	pxR := image.Rect(item.Min.X+17, item.Min.Y+325, item.Max.X-17, item.Min.Y+355)
	ui.MarkRect("ganiItemPosX", pxR)
	ui.Sunken(c.Ops(), pxR, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
	pxInput := ganiInput(gv, "itemPosX", px)
	if v, _ := c.Input(pxInput, image.Rect(pxR.Min.X+6, pxR.Min.Y, pxR.Max.X-30, pxR.Max.Y), "", ""); pc != nil && c.Gtx.Focused(&pxInput.Editor) {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n != pc.XOffset {
			pc.XOffset = n
			a.markGaniDirty(a.docs[a.active])
		}
	}
	a.ganiSpinner(c, "itemPosX", pxR, func() {
		if pc != nil {
			pc.XOffset++
			ganiInput(gv, "itemPosX", strconv.Itoa(pc.XOffset)).SetText(strconv.Itoa(pc.XOffset))
			a.markGaniDirty(a.docs[a.active])
		}
	}, func() {
		if pc != nil {
			pc.XOffset--
			ganiInput(gv, "itemPosX", strconv.Itoa(pc.XOffset)).SetText(strconv.Itoa(pc.XOffset))
			a.markGaniDirty(a.docs[a.active])
		}
	})
	label("Pos Y:", item.Min.Y+363)
	py := ""
	if pc != nil {
		py = strconv.Itoa(pc.YOffset)
	}
	pyR := image.Rect(item.Min.X+17, item.Min.Y+389, item.Max.X-17, item.Min.Y+419)
	ui.MarkRect("ganiItemPosY", pyR)
	ui.Sunken(c.Ops(), pyR, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
	pyInput := ganiInput(gv, "itemPosY", py)
	if v, _ := c.Input(pyInput, image.Rect(pyR.Min.X+6, pyR.Min.Y, pyR.Max.X-30, pyR.Max.Y), "", ""); pc != nil && c.Gtx.Focused(&pyInput.Editor) {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n != pc.YOffset {
			pc.YOffset = n
			a.markGaniDirty(a.docs[a.active])
		}
	}
	a.ganiSpinner(c, "itemPosY", pyR, func() {
		if pc != nil {
			pc.YOffset++
			ganiInput(gv, "itemPosY", strconv.Itoa(pc.YOffset)).SetText(strconv.Itoa(pc.YOffset))
			a.markGaniDirty(a.docs[a.active])
		}
	}, func() {
		if pc != nil {
			pc.YOffset--
			ganiInput(gv, "itemPosY", strconv.Itoa(pc.YOffset)).SetText(strconv.Itoa(pc.YOffset))
			a.markGaniDirty(a.docs[a.active])
		}
	})
	_ = field

	// Frame settings.
	frame := box("Frame Settings", 261)
	ui.MarkRect("ganiFrameGroup", frame)
	labelF := func(text string, yy int) {
		c.Text(image.Rect(frame.Min.X+9, yy, frame.Max.X-9, yy+18), text, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	}
	labelF("Position:", frame.Min.Y+35)
	fposR := image.Rect(frame.Min.X+9, frame.Min.Y+61, frame.Max.X-9, frame.Min.Y+91)
	ui.MarkRect("ganiFramePosition", fposR)
	ui.Sunken(c.Ops(), fposR, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
	dur := 0
	if gv.frame >= 0 && gv.frame < len(an.Frames) {
		dur = an.Frames[gv.frame].Duration
	}
	if gv.frameFieldFrame != gv.frame {
		ganiInput(gv, "framePosition", strconv.Itoa(gv.frame)).SetText(strconv.Itoa(gv.frame))
		ganiInput(gv, "frameDuration", strconv.Itoa(dur)).SetText(strconv.Itoa(dur))
		gv.frameFieldFrame = gv.frame
	}
	fposInput := ganiInput(gv, "framePosition", strconv.Itoa(gv.frame))
	fpos, _ := c.Input(fposInput, image.Rect(fposR.Min.X+6, fposR.Min.Y, fposR.Max.X-30, fposR.Max.Y), "", "")
	if v, err := strconv.Atoi(strings.TrimSpace(fpos)); err == nil && len(an.Frames) > 0 && c.Gtx.Focused(&fposInput.Editor) {
		gv.frame = clamp(v, 0, len(an.Frames)-1)
	}
	a.ganiSpinner(c, "framePosition", fposR, func() {
		if len(an.Frames) > 0 {
			gv.frame = clamp(gv.frame+1, 0, len(an.Frames)-1)
			gv.frameFieldFrame = -1
		}
	}, func() {
		if len(an.Frames) > 0 {
			gv.frame = clamp(gv.frame-1, 0, len(an.Frames)-1)
			gv.frameFieldFrame = -1
		}
	})
	labelF("Duration (MS):", frame.Min.Y+99)
	durR := image.Rect(frame.Min.X+9, frame.Min.Y+125, frame.Max.X-9, frame.Min.Y+155)
	ui.MarkRect("ganiFrameDuration", durR)
	ui.Sunken(c.Ops(), durR, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
	durInput := ganiInput(gv, "frameDuration", strconv.Itoa(dur))
	dstr, _ := c.Input(durInput, image.Rect(durR.Min.X+6, durR.Min.Y, durR.Max.X-30, durR.Max.Y), "", "")
	if v, err := strconv.Atoi(strings.TrimSpace(dstr)); err == nil && v > 0 && gv.frame >= 0 && gv.frame < len(an.Frames) && v != an.Frames[gv.frame].Duration && c.Gtx.Focused(&durInput.Editor) {
		an.Frames[gv.frame].Duration = v
		a.markGaniDirty(a.docs[a.active])
	}
	a.ganiSpinner(c, "frameDuration", durR, func() {
		if gv.frame >= 0 && gv.frame < len(an.Frames) {
			an.Frames[gv.frame].Duration++
			ganiInput(gv, "frameDuration", strconv.Itoa(an.Frames[gv.frame].Duration)).SetText(strconv.Itoa(an.Frames[gv.frame].Duration))
			a.markGaniDirty(a.docs[a.active])
		}
	}, func() {
		if gv.frame >= 0 && gv.frame < len(an.Frames) && an.Frames[gv.frame].Duration > 1 {
			an.Frames[gv.frame].Duration--
			ganiInput(gv, "frameDuration", strconv.Itoa(an.Frames[gv.frame].Duration)).SetText(strconv.Itoa(an.Frames[gv.frame].Duration))
			a.markGaniDirty(a.docs[a.active])
		}
	})
	labelF("Sounds:", frame.Min.Y+163)
	bw := 67
	sy := frame.Min.Y + 189
	addR := image.Rect(frame.Min.X+9, sy, frame.Min.X+9+bw, sy+34)
	delR := image.Rect(frame.Min.X+78, sy, frame.Min.X+78+bw, sy+34)
	loadR := image.Rect(frame.Min.X+147, sy, frame.Min.X+147+bw, sy+34)
	ui.MarkRect("ganiAddSound", addR)
	ui.MarkRect("ganiDelSound", delR)
	ui.MarkRect("ganiLoadSound", loadR)
	if c.Button(a.bs("ganiAddSound"), addR, "", ui.ButtonOptions{Kind: ui.ButtonSmall, Icon: a.icon("plus", iconWhite), IconSize: 14, Tooltip: "Add Sound"}) {
		if gv.frame >= 0 && gv.frame < len(an.Frames) {
			a.ganiSnapshot(an, gv)
			an.Frames[gv.frame].Sounds = append(an.Frames[gv.frame].Sounds, gani.Sound{FileName: "new", XOffset: 24, YOffset: 32})
			gv.soundSel = len(an.Frames[gv.frame].Sounds) - 1
			gv.inputs = map[string]*ui.InputState{}
			a.markGaniDirty(a.docs[a.active])
		}
	}
	if c.Button(a.bs("ganiDelSound"), delR, "", ui.ButtonOptions{Kind: ui.ButtonSmall, Icon: a.icon("minus", iconWhite), IconSize: 14, Tooltip: "Delete Sound"}) {
		if gv.frame >= 0 && gv.frame < len(an.Frames) {
			sounds := an.Frames[gv.frame].Sounds
			if len(sounds) > 0 {
				a.ganiSnapshot(an, gv)
				idx := gv.soundSel
				if idx < 0 || idx >= len(sounds) {
					idx = len(sounds) - 1
				}
				an.Frames[gv.frame].Sounds = append(sounds[:idx], sounds[idx+1:]...)
				gv.soundSel = clamp(gv.soundSel, 0, max(0, len(an.Frames[gv.frame].Sounds)-1))
				gv.inputs = map[string]*ui.InputState{}
				a.markGaniDirty(a.docs[a.active])
			}
		}
	}
	if c.Button(a.bs("ganiLoadSound"), loadR, "", ui.ButtonOptions{Kind: ui.ButtonSmall, Icon: a.icon("folder-open", iconWhite), IconSize: 14, Tooltip: "Load Sound"}) {
		a.status = "Load a sound into sounds/ and type its name below"
	}
	fy := frame.Min.Y + 231
	defer func() { bottom = max(y, fy+54) }()
	if gv.frame >= 0 && gv.frame < len(an.Frames) {
		sounds := an.Frames[gv.frame].Sounds
		rows := min(1, len(sounds))
		for i := 0; i < rows; i++ {
			rrow := image.Rect(frame.Min.X+9, fy+i*20, frame.Max.X-9, fy+i*20+19)
			ui.Fill(c.Ops(), rrow, c.Th.PanelDark)
			ui.Stroke(c.Ops(), rrow, 1, c.Th.Border)
			c.Text(image.Rect(rrow.Min.X+4, rrow.Min.Y, rrow.Max.X-4, rrow.Max.Y), sounds[i].FileName, c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
			si, sreg := a.area(fmt.Sprintf("ganiSound:%d", i)).Update(c.Gtx, rrow, pointer.CursorPointer)
			sreg()
			if si.Clicked {
				gv.soundSel = i
				gv.inputs = map[string]*ui.InputState{}
			}
		}
		fy += rows*20 + 4
		if gv.soundSel >= 0 && gv.soundSel < len(sounds) {
			snd := &sounds[gv.soundSel]
			c.Text(image.Rect(frame.Min.X+9, fy, frame.Max.X-9, fy+18), "File:", c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
			fn, _ := c.Input(ganiInput(gv, "soundFile", snd.FileName), image.Rect(frame.Min.X+9, fy+18, frame.Max.X-9, fy+38), "", "")
			if strings.TrimSpace(fn) != snd.FileName {
				snd.FileName = strings.TrimSpace(fn)
				a.markGaniDirty(a.docs[a.active])
			}
			fy += 44
			c.Text(image.Rect(frame.Min.X+9, fy, frame.Min.X+49, fy+18), "X:", c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
			sx, _ := c.Input(ganiInput(gv, "soundX", fmt.Sprintf("%g", snd.XOffset)), image.Rect(frame.Min.X+30, fy+18, frame.Min.X+96, fy+38), "", "")
			if v, err := strconv.ParseFloat(strings.TrimSpace(sx), 64); err == nil && v != snd.XOffset {
				snd.XOffset = v
				a.markGaniDirty(a.docs[a.active])
			}
			c.Text(image.Rect(frame.Min.X+104, fy, frame.Min.X+144, fy+18), "Y:", c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
			syy, _ := c.Input(ganiInput(gv, "soundY", fmt.Sprintf("%g", snd.YOffset)), image.Rect(frame.Min.X+126, fy+18, frame.Max.X-9, fy+38), "", "")
			if v, err := strconv.ParseFloat(strings.TrimSpace(syy), 64); err == nil && v != snd.YOffset {
				snd.YOffset = v
				a.markGaniDirty(a.docs[a.active])
			}
		}
	}
	return
}

// ganiSpinner draws the small up/down arrows used by the reference numeric
// fields and wires them to the supplied step callbacks.
func (a *App) ganiSpinner(c *ui.Context, id string, r image.Rectangle, up, down func()) {
	upR := image.Rect(r.Max.X-28, r.Min.Y+3, r.Max.X-10, r.Min.Y+14)
	dnR := image.Rect(r.Max.X-28, r.Max.Y-14, r.Max.X-10, r.Max.Y-3)
	uiInfo, uiReg := a.area(id+"Up").Update(c.Gtx, upR, pointer.CursorPointer)
	uiReg()
	c.TextMid(upR, "\u25b2", 7, c.Th.TextDim, ui.AlignCenter)
	if uiInfo.Clicked {
		up()
	}
	diInfo, diReg := a.area(id+"Down").Update(c.Gtx, dnR, pointer.CursorPointer)
	diReg()
	c.TextMid(dnR, "\u25bc", 7, c.Th.TextDim, ui.AlignCenter)
	if diInfo.Clicked {
		down()
	}
}
