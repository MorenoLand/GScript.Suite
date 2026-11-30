package app

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"gioui.org/io/pointer"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

const (
	linkNew = iota
	linkExisting
	linkPin
)

type linkPickState struct {
	owner       *Doc
	objIndex    int
	originLevel string
	drag        bool
	sx, sy      int
	ex, ey      int
	cx, cy      int
	confirm     bool
	kind        int
	nextLevel   string
	nextX       string
	nextY       string
	sizeW       int
	sizeH       int
	levelIn     ui.InputState
	xIn         ui.InputState
	yIn         ui.InputState
	panelOff    image.Point
	bannerRect  image.Rectangle
	panelRect   image.Rectangle
}

func (a *App) beginLinkHelper() {
	if a.linkPick != nil || a.active < 0 || a.active >= len(a.docs) {
		return
	}
	ed := a.activeLevel()
	if ed == nil || a.objIndex < 0 || a.objIndex >= len(ed.Level.Objects) {
		return
	}
	if ed.Level.Objects[a.objIndex].Type != levelfmt.ObjLink {
		return
	}
	a.linkPick = &linkPickState{owner: a.docs[a.active], objIndex: a.objIndex, originLevel: ed.Name}
	a.showObject = false
	a.status = "Link Helper: drag tiles or click a link to set the destination"
}

func (a *App) restoreLinkDialog(lp *linkPickState) {
	if lp == nil || lp.owner == nil || lp.objIndex < 0 || lp.objIndex >= len(lp.owner.Level.Level.Objects) {
		return
	}
	if a.active < 0 || a.active >= len(a.docs) || a.docs[a.active] != lp.owner {
		return
	}
	a.objIndex = lp.objIndex
	a.objInputs = map[string]*ui.InputState{}
	a.objSignInit = false
	a.dropdownID = ""
	a.showObject = true
}

func (a *App) cancelLinkPick(restore bool) {
	lp := a.linkPick
	a.linkPick = nil
	if restore {
		a.restoreLinkDialog(lp)
	}
}

func (a *App) showLinkConfirm(kind int, nextLevel, nextX, nextY string, w, h int) {
	lp := a.linkPick
	if lp == nil {
		return
	}
	lp.confirm = true
	lp.drag = false
	lp.kind = kind
	lp.nextLevel = nextLevel
	lp.nextX = nextX
	lp.nextY = nextY
	lp.sizeW = w
	lp.sizeH = h
	lp.levelIn = ui.InputState{}
	lp.xIn = ui.InputState{}
	lp.yIn = ui.InputState{}
	lp.panelOff = image.Point{}
}

func (a *App) acceptLinkPick() {
	lp := a.linkPick
	if lp == nil || !lp.confirm || lp.owner == nil || lp.owner.Level == nil {
		return
	}
	if lp.objIndex < 0 || lp.objIndex >= len(lp.owner.Level.Level.Objects) {
		a.linkPick = nil
		return
	}
	o := &lp.owner.Level.Level.Objects[lp.objIndex]
	o.NextLevel = strings.TrimSpace(lp.nextLevel)
	o.NextX = strings.TrimSpace(lp.nextX)
	o.NextY = strings.TrimSpace(lp.nextY)
	lp.owner.Level.Dirty = true
	lp.owner.Level.Touch()
	a.status = "Link destination set"
	a.linkPick = nil
	a.restoreLinkDialog(lp)
}

func (a *App) pinLinkDestination() {
	lp := a.linkPick
	if lp == nil {
		return
	}
	tx := int(a.playX / 16)
	ty := int(a.playY / 16)
	name := lp.originLevel
	if a.playingLevel != nil && a.playingLevel.Name != "" {
		name = a.playingLevel.Name
	}
	a.showLinkConfirm(linkPin, name, strconv.Itoa(tx), strconv.Itoa(ty), 1, 1)
}

func (a *App) linkObjectAt(ed *level.Editor, tx, ty int) int {
	for i, o := range ed.Level.Objects {
		if o.Type != levelfmt.ObjLink {
			continue
		}
		w, h := o.Width, o.Height
		if w == 0 {
			w = 2
		}
		if h == 0 {
			h = 2
		}
		if tx >= int(o.X) && tx < int(o.X)+w && ty >= int(o.Y) && ty < int(o.Y)+h {
			return i
		}
	}
	return -1
}

func (a *App) handleLinkPickCanvas(ed *level.Editor, canvas image.Rectangle, info ui.ClickInfo) {
	lp := a.linkPick
	if lp == nil || a.active < 0 || a.active >= len(a.docs) || lp.owner != a.docs[a.active] {
		return
	}
	abs := info.Position.Add(canvas.Min)
	if abs.In(lp.bannerRect) || abs.In(lp.panelRect) {
		return
	}
	if info.Started && info.Button == pointer.ButtonPrimary {
		lp.confirm = false
		tx, ty, ok := ed.SelectedTileCoords(info.Position.X, info.Position.Y)
		if !ok {
			return
		}
		if idx := a.linkObjectAt(ed, tx, ty); idx >= 0 {
			o := ed.Level.Objects[idx]
			w, h := o.Width, o.Height
			if w == 0 {
				w = 2
			}
			if h == 0 {
				h = 2
			}
			x, y := o.NextX, o.NextY
			if x == "" {
				x = "0"
			}
			if y == "" {
				y = "0"
			}
			a.showLinkConfirm(linkExisting, o.NextLevel, x, y, w, h)
			return
		}
		lp.drag = true
		lp.sx, lp.sy, lp.ex, lp.ey = tx, ty, tx, ty
		lp.cx, lp.cy = info.Position.X, info.Position.Y
	}
	if !lp.drag {
		return
	}
	if info.Dragging || info.Released {
		if tx, ty, ok := ed.SelectedTileCoords(info.Position.X, info.Position.Y); ok {
			lp.ex, lp.ey = tx, ty
		}
		lp.cx, lp.cy = info.Position.X, info.Position.Y
	}
	if info.Released {
		x1, y1 := min(lp.sx, lp.ex), min(lp.sy, lp.ey)
		x2, y2 := max(lp.sx, lp.ex), max(lp.sy, lp.ey)
		lp.drag = false
		a.showLinkConfirm(linkNew, ed.Name, strconv.Itoa(x1), strconv.Itoa(y1), x2-x1+1, y2-y1+1)
	}
}

func (a *App) drawLinkDrag(c *ui.Context, canvas image.Rectangle, ed *level.Editor, lp *linkPickState) {
	cell := level.Scaled(16, ed.Scale())
	x1 := canvas.Min.X + min(lp.sx, lp.ex)*cell + ed.PanX
	y1 := canvas.Min.Y + min(lp.sy, lp.ey)*cell + ed.PanY
	x2 := canvas.Min.X + (max(lp.sx, lp.ex)+1)*cell + ed.PanX
	y2 := canvas.Min.Y + (max(lp.sy, lp.ey)+1)*cell + ed.PanY
	r := image.Rect(x1, y1, x2, y2)
	ui.MarkRect("link.dragRect", r)
	ui.Fill(c.Ops(), r, color.NRGBA{R: 255, G: 220, A: 46})
	ui.Stroke(c.Ops(), r, 2, color.NRGBA{R: 255, G: 220, A: 242})
	label := strconv.Itoa(min(lp.sx, lp.ex)) + "," + strconv.Itoa(min(lp.sy, lp.ey)) + " → " + strconv.Itoa(max(lp.sx, lp.ex)) + "," + strconv.Itoa(max(lp.sy, lp.ey))
	lr := image.Rect(canvas.Min.X+lp.cx+14, canvas.Min.Y+lp.cy-24, canvas.Min.X+lp.cx+220, canvas.Min.Y+lp.cy-10)
	c.Text(image.Rect(lr.Min.X+1, lr.Min.Y+1, lr.Max.X+1, lr.Max.Y+1), label, 12, color.NRGBA{A: 153}, ui.AlignStart)
	c.Text(lr, label, 12, color.NRGBA{R: 255, G: 215, A: 255}, ui.AlignStart)
}

func (a *App) drawLinkHelper(c *ui.Context, window image.Rectangle) {
	lp := a.linkPick
	if lp == nil {
		return
	}
	if lp.owner == nil || a.active < 0 || a.active >= len(a.docs) || a.docs[a.active] != lp.owner {
		a.linkPick = nil
		return
	}
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	banner := image.Rect(window.Min.X, window.Max.Y-dp(59), window.Max.X, window.Max.Y)
	lp.bannerRect = banner
	ui.MarkRect("linkBanner", banner)
	ui.Fill(c.Ops(), banner, color.NRGBA{R: 20, G: 20, B: 20, A: 235})
	ui.Fill(c.Ops(), image.Rect(banner.Min.X, banner.Min.Y, banner.Max.X, banner.Min.Y+2), color.NRGBA{R: 255, G: 215, A: 255})
	binfo, breg := a.area("linkBannerBlock").Update(c.Gtx, banner, pointer.CursorDefault)
	breg()
	_ = binfo
	cy := banner.Min.Y + 2 + dp(10)
	ch := dp(37)
	if ic := a.icon("link", color.NRGBA{R: 255, G: 215, A: 255}); ic != nil {
		ui.DrawImage(c.Ops(), ic, image.Rect(banner.Min.X+dp(18), cy+dp(10), banner.Min.X+dp(34), cy+dp(26)), true)
	}
	cancelR := image.Rect(banner.Max.X-dp(18)-dp(67), cy+(ch-dp(22))/2, banner.Max.X-dp(18), cy+(ch-dp(22))/2+dp(22))
	playR := image.Rect(cancelR.Min.X-dp(14)-dp(93), cy, cancelR.Min.X-dp(14), cy+dp(37))
	fromText := "From: " + lp.originLevel
	fromW := c.Fonts.Measure(c.Gtx, fromText, 12, "chevyray", 1<<20, ui.AlignStart).X
	fromX := playR.Min.X - dp(14) - fromW
	if fromX < banner.Min.X+dp(300) {
		fromX = banner.Min.X + dp(300)
	}
	c.TextMid(image.Rect(fromX, cy, fromX+fromW, cy+ch), fromText, 12, color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 255}, ui.AlignStart)
	textX := banner.Min.X + dp(48)
	textW := fromX - dp(14) - textX
	lines := c.Fonts.WrapFast(c.Gtx, "Link Helper — drag tiles or click a link to set destination. Or enter play mode and press Space to pin your position.", 12, "chevyray", textW)
	if len(lines) > 2 {
		lines = lines[:2]
	}
	ty := cy + (ch-len(lines)*18)/2
	for _, line := range lines {
		c.Text(image.Rect(textX, ty, textX+textW, ty+18), line, 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, ui.AlignStart)
		ty += 18
	}
	btn := func(id, label string, br image.Rectangle, bg, fg, border color.NRGBA, ic image.Image) bool {
		ui.MarkRect("link.banner."+id, br)
		info, reg := a.area(id).Update(c.Gtx, br, pointer.CursorPointer)
		if info.Hover {
			bg = color.NRGBA{R: uint8(min(255, int(bg.R)+16)), G: uint8(min(255, int(bg.G)+16)), B: uint8(min(255, int(bg.B)+16)), A: 255}
		}
		ui.Bevel(c.Ops(), br, bg, border, info.Pressed && info.Hover)
		if ic != nil {
			tw := c.Fonts.Measure(c.Gtx, label, 12, "chevyray", 1<<20, ui.AlignStart).X
			x := br.Min.X + (br.Dx()-dp(12)-dp(4)-tw)/2
			iy := br.Min.Y + (br.Dy()-dp(12))/2
			ui.DrawImage(c.Ops(), ic, image.Rect(x, iy, x+dp(12), iy+dp(12)), true)
			c.TextMid(image.Rect(x+dp(16), br.Min.Y, br.Max.X, br.Max.Y), label, 12, fg, ui.AlignStart)
		} else {
			c.TextMid(br, label, 12, fg, ui.AlignCenter)
		}
		reg()
		return info.Clicked
	}
	if btn("linkPlayMode", "Play Mode", playR, color.NRGBA{R: 0x2a, G: 0x5a, B: 0x2a, A: 255}, color.NRGBA{R: 0x7f, G: 0xff, B: 0x7f, A: 255}, color.NRGBA{R: 0x3a, G: 0x8a, B: 0x3a, A: 255}, a.icon("play", color.NRGBA{R: 0x7f, G: 0xff, B: 0x7f, A: 255})) {
		if !a.playMode {
			a.togglePlay()
		}
	}
	if btn("linkBannerCancel", "Cancel", cancelR, color.NRGBA{R: 0x44, G: 0x44, B: 0x44, A: 255}, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255}, nil) {
		a.cancelLinkPick(true)
		return
	}
	if lp.confirm {
		a.drawLinkConfirm(c, window, lp)
	}
}

func (a *App) drawLinkConfirm(c *ui.Context, window image.Rectangle, lp *linkPickState) {
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	h := dp(190)
	if lp.kind != linkNew {
		h = dp(166)
	}
	base := image.Rect(window.Min.X+(window.Dx()-dp(300))/2, window.Max.Y-dp(54)-h, window.Min.X+(window.Dx()-dp(300))/2+dp(300), window.Max.Y-dp(54))
	panel := base.Add(lp.panelOff)
	lp.panelRect = panel
	ui.MarkRect("linkConfirm", panel)
	ui.Fill(c.Ops(), panel, color.NRGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 255})
	ui.Stroke(c.Ops(), panel, 2, color.NRGBA{R: 255, G: 215, A: 255})
	pinfo, preg := a.area("linkPanelBlock").Update(c.Gtx, panel, pointer.CursorDefault)
	preg()
	_ = pinfo
	title := image.Rect(panel.Min.X+2, panel.Min.Y+2, panel.Max.X-2, panel.Min.Y+2+dp(37))
	ui.MarkRect("link.confirm.title", title)
	ui.Fill(c.Ops(), title, color.NRGBA{R: 0x2a, G: 0x2a, B: 0x2a, A: 255})
	ui.Fill(c.Ops(), image.Rect(title.Min.X, title.Max.Y-1, title.Max.X, title.Max.Y), color.NRGBA{R: 0x44, G: 0x44, B: 0x44, A: 255})
	tlabel := "New Destination"
	var ticon image.Image
	switch lp.kind {
	case linkExisting:
		tlabel = "Existing Link"
		ticon = a.icon("link", color.NRGBA{R: 255, G: 215, A: 255})
	case linkPin:
		tlabel = "Play Mode Pin"
		ticon = a.icon("play", color.NRGBA{R: 255, G: 215, A: 255})
	}
	if lp.kind == linkNew {
		ui.Fill(c.Ops(), image.Rect(title.Min.X+dp(14), title.Min.Y+(dp(37)-dp(9))/2, title.Min.X+dp(23), title.Min.Y+(dp(37)-dp(9))/2+dp(9)), color.NRGBA{R: 255, G: 215, A: 255})
	} else if ticon != nil {
		ui.DrawImage(c.Ops(), ticon, image.Rect(title.Min.X+dp(14), title.Min.Y+dp(12), title.Min.X+dp(27), title.Min.Y+dp(25)), true)
	}
	c.TextMid(image.Rect(title.Min.X+dp(35), title.Min.Y, title.Max.X-dp(14), title.Max.Y), tlabel, 13, color.NRGBA{R: 255, G: 215, A: 255}, ui.AlignStart)
	c.TextMid(image.Rect(title.Max.X-dp(14)-dp(70), title.Min.Y, title.Max.X-dp(14), title.Max.Y), "drag to move", 10, color.NRGBA{R: 0x66, G: 0x66, B: 0x66, A: 255}, ui.AlignEnd)
	tinfo, treg := a.area("linkPanelTitle").Update(c.Gtx, title, pointer.CursorGrab)
	if tinfo.Dragging {
		lp.panelOff = lp.panelOff.Add(tinfo.DragDelta)
	}
	treg()
	bodyX := panel.Min.X + 2 + dp(14)
	labelX := bodyX
	inputX := bodyX + dp(45)
	inputR := func(i int) image.Rectangle {
		y := title.Max.Y + dp(9) + i*dp(24)
		return image.Rect(inputX, y, panel.Max.X-2-dp(14), y+dp(20))
	}
	labels := []string{"Level", "X", "Y"}
	values := []*string{&lp.nextLevel, &lp.nextX, &lp.nextY}
	states := []*ui.InputState{&lp.levelIn, &lp.xIn, &lp.yIn}
	for i := range labels {
		row := inputR(i)
		c.TextMid(image.Rect(labelX, row.Min.Y, inputX-dp(12), row.Max.Y), labels[i], 12, color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 255}, ui.AlignStart)
		v, _ := c.Input(states[i], row, *values[i], "")
		*values[i] = v
		ui.Stroke(c.Ops(), row, 1, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255})
	}
	if lp.kind == linkNew {
		row := inputR(3)
		c.TextMid(image.Rect(labelX, row.Min.Y, inputX-dp(12), row.Max.Y), "Size", 12, color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 255}, ui.AlignStart)
		size := strconv.Itoa(lp.sizeW) + " × " + strconv.Itoa(lp.sizeH) + " tiles"
		ui.MarkRect("link.confirm.size", image.Rect(inputX, row.Min.Y, panel.Max.X-16, row.Max.Y))
		c.TextMid(image.Rect(inputX, row.Min.Y, panel.Max.X-16, row.Max.Y), size, 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 255}, ui.AlignStart)
	}
	fy := panel.Max.Y - 2 - dp(39)
	ui.Fill(c.Ops(), image.Rect(panel.Min.X+2, fy, panel.Max.X-2, fy+1), color.NRGBA{R: 0x33, G: 0x33, B: 0x33, A: 255})
	btn := func(id, label string, br image.Rectangle, bg, fg, border color.NRGBA) bool {
		ui.MarkRect("link.confirm."+id, br)
		info, reg := a.area("link"+id).Update(c.Gtx, br, pointer.CursorPointer)
		if info.Hover {
			bg = color.NRGBA{R: uint8(min(255, int(bg.R)+16)), G: uint8(min(255, int(bg.G)+16)), B: uint8(min(255, int(bg.B)+16)), A: 255}
		}
		ui.Bevel(c.Ops(), br, bg, border, info.Pressed && info.Hover)
		c.TextMid(br, label, 12, fg, ui.AlignCenter)
		reg()
		return info.Clicked
	}
	by := fy + dp(8)
	acceptR := image.Rect(panel.Max.X-2-dp(14)-dp(67), by, panel.Max.X-2-dp(14), by+dp(22))
	cancelR := image.Rect(acceptR.Min.X-dp(8)-dp(63), by, acceptR.Min.X-dp(8), by+dp(22))
	retryR := image.Rect(cancelR.Min.X-dp(8)-dp(60), by, cancelR.Min.X-dp(8), by+dp(22))
	if btn("Retry", "Retry", retryR, color.NRGBA{R: 0x44, G: 0x44, B: 0x44, A: 255}, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255}) {
		lp.confirm = false
		lp.panelOff = image.Point{}
		lp.levelIn = ui.InputState{}
		lp.xIn = ui.InputState{}
		lp.yIn = ui.InputState{}
	}
	if btn("Cancel", "Cancel", cancelR, color.NRGBA{R: 0x44, G: 0x44, B: 0x44, A: 255}, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255}) {
		a.cancelLinkPick(true)
		return
	}
	if btn("Accept", "Accept", acceptR, color.NRGBA{R: 0x44, G: 0x72, B: 0xC4, A: 255}, iconWhite, color.NRGBA{R: 0x30, G: 0x60, B: 0xa0, A: 255}) {
		a.acceptLinkPick()
	}
}
