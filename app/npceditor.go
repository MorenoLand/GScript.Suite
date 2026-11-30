package app

import (
	"image"
	"image/color"
	"path/filepath"
	"strconv"
	"strings"

	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"github.com/oligo/gvcode"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type npcModalState struct {
	owner     *Doc
	index     int
	editor    *gvcode.Editor
	image     *ui.InputState
	imageText string
	assist    *scriptAssist
	out       []lintProblem
	outScroll int
	outShown  bool
	gani      *gani.Animation

	offset, grab, size               image.Point
	resizeFrom, sizeFrom, offsetFrom image.Point
	images                           []string
	imagesScroll                     int
	imagesClosed                     bool
}

// openGaniScript shows the Edit Script dialog for a gani.
func (a *App) openGaniScript(owner *Doc, an *gani.Animation) {
	a.showObject, a.dropdownID = false, ""
	ed := newScriptEditor(an.Script)
	ed.WithOptions(gvcode.WrapLine(true))
	a.npcModal = &npcModalState{owner: owner, editor: ed, gani: an}
}

func (a *App) openNPCEditor(owner *Doc, idx int) {
	if owner == nil || owner.Level == nil || idx < 0 || idx >= len(owner.Level.Level.Objects) {
		return
	}
	o := owner.Level.Level.Objects[idx]
	ed := newScriptEditor(o.Code)
	ed.WithOptions(gvcode.WrapLine(true))
	a.showObject = false
	a.dropdownID = ""
	a.npcModal = &npcModalState{owner: owner, index: idx, editor: ed, image: &ui.InputState{}, imageText: o.Image}
}

func (a *App) closeNPCEditor() {
	a.npcModal = nil
}

func (a *App) drawNPCDialog(c *ui.Context, window image.Rectangle) {
	m := a.npcModal
	if m == nil {
		return
	}
	if m.gani == nil && (m.owner == nil || m.owner.Level == nil || m.index < 0 || m.index >= len(m.owner.Level.Level.Objects)) {
		a.npcModal = nil
		return
	}
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	w, heading := dp(680), "NPC Script Editor"
	if m.gani != nil {
		w, heading = dp(660), "Edit Script"
	}
	if w > window.Dx()-20 {
		w = window.Dx() - 20
	}
	h := window.Dy() * 55 / 100
	if h < dp(280) {
		h = dp(280)
	}
	if h > window.Dy()-20 {
		h = window.Dy() - 20
	}
	if m.size != (image.Point{}) {
		w, h = m.size.X, m.size.Y
	}
	r := centered(window, w, h).Add(m.offset)
	_, reg := a.area("npcModalBlock").Update(c.Gtx, window, pointer.CursorDefault)
	reg()
	ui.MarkRect("npcDialog", r)
	ui.Fill(c.Ops(), r, color.NRGBA{R: 0x2b, G: 0x2b, B: 0x2b, A: 255})
	ui.Stroke(c.Ops(), r, 2, color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 255})
	title := image.Rect(r.Min.X+2, r.Min.Y+2, r.Max.X-2, r.Min.Y+2+dp(34))
	ui.MarkRect("npcTitle", title)
	ui.Fill(c.Ops(), title, color.NRGBA{R: 0x35, G: 0x35, B: 0x35, A: 255})
	if ic, err := assets.Image("images/npc.png"); err == nil {
		ui.DrawImage(c.Ops(), ic, image.Rect(title.Min.X+12, title.Min.Y+9, title.Min.X+28, title.Min.Y+25), true)
	}
	c.TextMid(image.Rect(title.Min.X+36, title.Min.Y, title.Max.X-12, title.Max.Y), heading, 13, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, ui.AlignStart)
	drag, dragReg := a.area("npcTitleDrag").Update(c.Gtx, title, pointer.CursorAllScroll)
	dragReg()
	if at := drag.Position.Add(title.Min); drag.Started {
		m.grab = at.Sub(m.offset)
	} else if drag.Dragging {
		m.offset = at.Sub(m.grab)
		c.Gtx.Execute(op.InvalidateCmd{})
	}
	text := color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}
	inputW, inputH := dp(120), dp(18)
	var ir image.Rectangle
	if m.gani == nil {
		ir = image.Rect(r.Max.X-2-12-inputW, title.Min.Y+dp(8), r.Max.X-2-12, title.Min.Y+dp(8)+inputH)
		labelW := c.Fonts.Measure(c.Gtx, "Image:", 11, "chevyray", 1<<20, ui.AlignStart).X
		c.TextMid(image.Rect(ir.Min.X-dp(4)-labelW, title.Min.Y, ir.Min.X-dp(4), title.Max.Y), "Image:", 11, text, ui.AlignStart)
		if m.image == nil {
			m.image = &ui.InputState{}
		}
		v, _ := c.InputSized(m.image, ir, m.imageText, "", 11, 4)
		m.imageText = v
		ui.Stroke(c.Ops(), ir, 1, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255})
	}
	footerH := dp(41)
	fy := r.Max.Y - 2 - footerH
	areaBottom := fy
	if m.outShown {
		content := dp(8) + max(1, len(m.out))*15
		outR := image.Rect(r.Min.X+2, fy-min(content, dp(90)), r.Max.X-2, fy)
		ui.MarkRect("npcOutput", outR)
		ui.Fill(c.Ops(), outR, color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 255})
		ui.Fill(c.Ops(), image.Rect(outR.Min.X, outR.Min.Y, outR.Max.X, outR.Min.Y+1), color.NRGBA{R: 0x33, G: 0x33, B: 0x33, A: 255})
		wheel, wheelReg := a.area("npcOutputWheel").Update(c.Gtx, outR, pointer.CursorDefault)
		wheelReg()
		m.outScroll += wheel.Scroll.Y
		a.scrollBar(c, "npcOutputBar", outR, &m.outScroll, content)
		cr := clip.Rect(outR).Push(c.Ops())
		y := outR.Min.Y + 4 - m.outScroll
		if len(m.out) == 0 {
			c.Text(image.Rect(outR.Min.X+8, y, outR.Max.X-8, y+15), "No syntax errors found.", 11, color.NRGBA{R: 0x44, G: 0xcc, B: 0x44, A: 255}, ui.AlignStart)
		}
		for _, problem := range m.out {
			col := color.NRGBA{R: 0xff, G: 0x66, B: 0x66, A: 255}
			if problem.Warning {
				col = color.NRGBA{R: 0xff, G: 0xaa, B: 0x44, A: 255}
			}
			c.Text(image.Rect(outR.Min.X+8, y, outR.Max.X-8, y+15), problem.String(), 11, col, ui.AlignStart)
			y += 15
		}
		cr.Pop()
		areaBottom = outR.Min.Y
	}
	area := image.Rect(r.Min.X+2, title.Max.Y, r.Max.X-2, areaBottom)
	ui.MarkRect("npcEditor", area)
	a.layoutScriptEditor(c, area, &m.assist, m.editor)
	ui.Fill(c.Ops(), image.Rect(r.Min.X+2, fy, r.Max.X-2, r.Max.Y-2), color.NRGBA{R: 0x35, G: 0x35, B: 0x35, A: 255})
	ui.MarkRect("npcFooter", image.Rect(r.Min.X+2, fy, r.Max.X-2, r.Max.Y-2))
	btn := func(id, label string, br image.Rectangle, bg, fg, border color.NRGBA) bool {
		ui.MarkRect("npc."+id, br)
		info, reg := a.area(id).Update(c.Gtx, br, pointer.CursorPointer)
		if info.Hover {
			bg = color.NRGBA{R: uint8(min(255, int(bg.R)+16)), G: uint8(min(255, int(bg.G)+16)), B: uint8(min(255, int(bg.B)+16)), A: 255}
		}
		ui.Bevel(c.Ops(), br, bg, border, info.Pressed && info.Hover)
		c.TextMid(br, label, 12, fg, ui.AlignCenter)
		reg()
		return info.Clicked
	}
	textWhite := color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}
	border := color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255}
	by := fy + dp(8)
	bh := dp(25)
	if btn("npcTest", "▶ Test", image.Rect(r.Min.X+2+12, by, r.Min.X+2+12+dp(69), by+bh), color.NRGBA{R: 0x33, G: 0x33, B: 0x33, A: 255}, textWhite, border) {
		m.out = lintScript(m.editor.Text())
		m.outShown = true
	}
	right := r.Max.X - 2 - 12
	saveR := image.Rect(right-dp(60), by, right, by+bh)
	cancelR := image.Rect(saveR.Min.X-8-dp(67), by, saveR.Min.X-8, by+bh)
	if btn("npcSave", "Save", saveR, color.NRGBA{R: 0x44, G: 0x72, B: 0xC4, A: 255}, iconWhite, color.NRGBA{R: 0x30, G: 0x60, B: 0xa0, A: 255}) {
		a.saveNPCEditor(m)
	}
	if btn("npcCancel", "Cancel", cancelR, color.NRGBA{R: 0x44, G: 0x44, B: 0x44, A: 255}, textWhite, border) {
		a.npcModal = nil
	}
	grip := image.Rect(r.Max.X-dp(14), r.Max.Y-dp(14), r.Max.X, r.Max.Y)
	ui.MarkRect("npcResize", grip)
	for i := 3; i < 12; i += 4 {
		for j := range i {
			ui.Fill(c.Ops(), image.Rect(r.Max.X-3-i+j, r.Max.Y-4-j, r.Max.X-2-i+j, r.Max.Y-3-j), border)
		}
	}
	resize, resizeReg := a.area("npcResize").Update(c.Gtx, grip, pointer.CursorSouthEastResize)
	resizeReg()
	if at := resize.Position.Add(grip.Min); resize.Started {
		m.resizeFrom, m.sizeFrom, m.offsetFrom = at, r.Size(), m.offset
	} else if resize.Dragging {
		size := m.sizeFrom.Add(at.Sub(m.resizeFrom))
		size.X, size.Y = max(size.X, dp(420)), max(size.Y, dp(280))
		m.size, m.offset = size, m.offsetFrom.Add(centered(window, m.sizeFrom.X, m.sizeFrom.Y).Min.Sub(centered(window, size.X, size.Y).Min))
		c.Gtx.Execute(op.InvalidateCmd{})
	}
	if m.gani == nil {
		a.drawNPCImageList(c, m, ir)
	}
}

// drawNPCImageList drops down the workspace images while the NPC image field has focus.
func (a *App) drawNPCImageList(c *ui.Context, m *npcModalState, input image.Rectangle) {
	if !c.Gtx.Focused(&m.image.Editor) {
		m.images, m.imagesClosed = nil, false
		return
	}
	if m.imagesClosed {
		return
	}
	if m.images == nil {
		m.images = []string{}
		for _, file := range assets.WorkspaceFiles() {
			switch strings.ToLower(filepath.Ext(file)) {
			case ".png", ".gif", ".bmp", ".jpg", ".jpeg", ".mng":
				m.images = append(m.images, filepath.Base(file))
			}
		}
	}
	if len(m.images) == 0 {
		return
	}
	row, content := c.Gtx.Metric.Dp(unit.Dp(21)), len(m.images)*c.Gtx.Metric.Dp(unit.Dp(21))
	box := image.Rect(input.Min.X, input.Max.Y, input.Min.X+c.Gtx.Metric.Dp(unit.Dp(160)), input.Max.Y+min(content, c.Gtx.Metric.Dp(unit.Dp(150))))
	ui.MarkRect("npcImages", box)
	ui.Fill(c.Ops(), box, color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 255})
	wheel, wheelReg := a.area("npcImagesWheel").Update(c.Gtx, box, pointer.CursorDefault)
	wheelReg()
	m.imagesScroll = max(0, min(m.imagesScroll+wheel.Scroll.Y, content-box.Dy()))
	a.scrollBar(c, "npcImagesBar", box, &m.imagesScroll, content)
	ui.WithClip(c.Ops(), box, func() {
		for i := m.imagesScroll / row; i < len(m.images) && box.Min.Y+i*row-m.imagesScroll < box.Max.Y; i++ {
			y := box.Min.Y + i*row - m.imagesScroll
			item := image.Rect(box.Min.X, y, box.Max.X-12, y+row)
			info, reg := a.area("npcImage:"+strconv.Itoa(i)).Update(c.Gtx, item.Intersect(box), pointer.CursorPointer)
			if info.Hover {
				ui.Fill(c.Ops(), item, color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 255})
			}
			c.TextMid(image.Rect(item.Min.X+8, item.Min.Y, item.Max.X, item.Max.Y), m.images[i], 11, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, ui.AlignStart)
			reg()
			if info.Started {
				m.imageText, m.imagesClosed = m.images[i], true
				m.image.Editor.SetText(m.images[i])
			}
		}
	})
	ui.Stroke(c.Ops(), box, 1, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255})
}

func (a *App) saveNPCEditor(m *npcModalState) {
	if m != nil && m.gani != nil {
		if code := m.editor.Text(); code != m.gani.Script {
			m.gani.Script = code
			a.markGaniDirty(m.owner)
		}
		a.npcModal = nil
		return
	}
	if m == nil || m.owner == nil || m.owner.Level == nil || m.index < 0 || m.index >= len(m.owner.Level.Level.Objects) {
		return
	}
	o := &m.owner.Level.Level.Objects[m.index]
	m.owner.Level.Snapshot()
	o.Code = m.editor.Text()
	o.Image = strings.TrimSpace(m.imageText)
	m.owner.Level.Dirty = true
	m.owner.Level.Touch()
	a.status = "NPC saved"
	a.npcModal = nil
}
