package app

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func objectTileMatch(o levelfmt.Object, tx, ty int) bool {
	if sh := parseNPCShape(o.Code); o.Type == levelfmt.ObjNPC && sh.kind == 2 {
		dx, dy := tx-int(o.X), ty-int(o.Y)
		return dx >= 0 && dy >= 0 && dx < sh.w && dy < sh.h && dy*sh.w+dx < len(sh.tiles) && sh.tiles[dy*sh.w+dx] != 0
	}
	return image.Rect(tx*16, ty*16, tx*16+16, ty*16+16).Overlaps(objectPixelBounds(o).Add(image.Pt(int(o.X)*16, int(o.Y)*16)))
}

func objectPixelBounds(o levelfmt.Object) image.Rectangle {
	switch sh := parseNPCShape(o.Code); {
	case o.Type == levelfmt.ObjNPC && sh.kind == 2:
		return image.Rect(0, 0, sh.w*16, sh.h*16)
	case o.Type == levelfmt.ObjNPC && sh.kind == 1:
		return image.Rect(0, 0, sh.w, sh.h)
	}
	return level.ObjectBounds(o)
}

func objectRank(t levelfmt.ObjectType) int {
	switch t {
	case levelfmt.ObjNPC:
		return 0
	case levelfmt.ObjBaddy:
		return 1
	case levelfmt.ObjChest:
		return 2
	case levelfmt.ObjSign:
		return 3
	}
	return 4
}

func (a *App) objectAt(ed *level.Editor, tx, ty int) int {
	best := -1
	for i, o := range ed.Level.Objects {
		if o.Type != levelfmt.ObjNPC && objectTileMatch(o, tx, ty) && (best < 0 || objectRank(o.Type) < objectRank(ed.Level.Objects[best].Type)) {
			best = i
		}
	}
	return best
}

func (a *App) openObjectEditor(ed *level.Editor, tx, ty int) {
	a.openObjectEditorAt(ed, a.objectAt(ed, tx, ty))
}

func (a *App) openObjectEditorAt(ed *level.Editor, idx int) {
	if idx < 0 || idx >= len(ed.Level.Objects) {
		return
	}
	a.objIndex = idx
	a.objInputs = map[string]*ui.InputState{}
	a.objSignInit = false
	a.dropdownID = ""
	if o := &ed.Level.Objects[idx]; o.Type == levelfmt.ObjChest && o.ItemName == "" {
		o.ItemName = "greenrupee"
	}
	ed.Snapshot()
	a.showObject = true
}

var baddyTypeNames = []string{"Gray Soldier", "Blue Soldier", "Red Soldier", "Shooting Soldier", "Swamp Soldier", "Frog", "Spider", "Golden Warrior", "Lizardon", "Dragon"}

var chestItems = []string{"greenrupee", "bluerupee", "redrupee", "bombs", "darts", "heart", "glove1", "bow", "bomb", "shield", "sword", "fullheart", "superbomb", "battleaxe", "goldensword", "mirrorshield", "glove2", "lizardshield", "lizardsword", "goldrupee", "fireball", "fireblast", "nukeshot", "joltbomb", "spinattack"}

func (a *App) drawObjectDialog(c *ui.Context, window image.Rectangle) {
	ed := a.activeLevel()
	if ed == nil || a.objIndex < 0 || a.objIndex >= len(ed.Level.Objects) {
		a.showObject = false
		return
	}
	o := &ed.Level.Objects[a.objIndex]
	a.modalBlockOnly(c, window)
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	w, h, titleH, footerH := dp(420), dp(220), dp(34), dp(42)
	switch o.Type {
	case levelfmt.ObjSign:
		w, h, footerH = dp(500), dp(276), dp(38)
	case levelfmt.ObjChest:
		w, h, footerH = dp(380), dp(134), dp(38)
	case levelfmt.ObjBaddy:
		w, h, titleH = dp(420), dp(319), dp(40)
	}
	r := centered(window, w, h)
	ui.MarkRect("objectDialog", r)
	ui.Fill(c.Ops(), r, color.NRGBA{R: 0x2b, G: 0x2b, B: 0x2b, A: 255})
	ui.Stroke(c.Ops(), r, 2, color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 255})
	title := image.Rect(r.Min.X+2, r.Min.Y+2, r.Max.X-2, r.Min.Y+2+titleH)
	ui.MarkRect("objectTitle", title)
	ui.Fill(c.Ops(), title, color.NRGBA{R: 0x35, G: 0x35, B: 0x35, A: 255})
	name := map[levelfmt.ObjectType]string{levelfmt.ObjLink: "Link Properties", levelfmt.ObjSign: "Sign Text", levelfmt.ObjChest: "Chest Properties", levelfmt.ObjBaddy: "Edit Baddy"}[o.Type]
	iconX, iconY := title.Min.X+12, title.Min.Y+(titleH-16)/2
	iconW := 16
	var ic image.Image
	switch o.Type {
	case levelfmt.ObjLink:
		ic = a.icon("arrow-right", color.NRGBA{R: 0xff, G: 0xd7, A: 255})
		iconW = 13
		iconY = title.Min.Y + (titleH-13)/2
	case levelfmt.ObjSign:
		ic, _ = assets.Image("images/sign.png")
	case levelfmt.ObjChest:
		ic, _ = assets.Image("images/chest.png")
	case levelfmt.ObjBaddy:
		ic, _ = assets.Image("images/baddy.png")
		iconY = title.Min.Y + (titleH-24)/2
	}
	if ic != nil {
		ih := 16
		if o.Type == levelfmt.ObjBaddy {
			ih = 24
		}
		ui.DrawImage(c.Ops(), ic, image.Rect(iconX, iconY, iconX+iconW, iconY+ih), true)
	}
	c.TextMid(image.Rect(iconX+iconW+8, title.Min.Y, title.Max.X-12, title.Max.Y), name, 13, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, ui.AlignStart)
	y := r.Min.Y + 2 + titleH
	labelX := r.Min.X + 2 + 12
	field := func(key, label, value string, rowH, inputH int, fixedLabel bool) string {
		lw := c.Fonts.Measure(c.Gtx, label, 12, "chevyray", 1<<20, ui.AlignStart).X
		if fixedLabel {
			lw = dp(110)
		}
		if label == "Player hurt verse:" {
			c.TextMid(image.Rect(labelX, y+rowH/2-16, labelX+lw, y+rowH/2), "Player hurt", 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, ui.AlignStart)
			c.TextMid(image.Rect(labelX, y+rowH/2, labelX+lw, y+rowH/2+16), "verse:", 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, ui.AlignStart)
		} else {
			c.TextMid(image.Rect(labelX, y, labelX+lw, y+rowH), label, 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, ui.AlignStart)
		}
		ir := image.Rect(labelX+lw+8, y+(rowH-inputH)/2, r.Max.X-2-12, y+(rowH-inputH)/2+inputH)
		ui.MarkRect("object.field."+key, ir)
		st := a.objInputs[key]
		if st == nil {
			st = &ui.InputState{}
			a.objInputs[key] = st
		}
		v, _ := c.Input(st, ir, value, "")
		ui.Stroke(c.Ops(), ir, 1, color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255})
		y += rowH
		return v
	}
	switch o.Type {
	case levelfmt.ObjLink:
		if v := field("next", "Next Level", o.NextLevel, dp(28), dp(20), false); v != o.NextLevel {
			o.NextLevel = strings.TrimSpace(v)
		}
		o.NextX = field("nx", "Next X", o.NextX, dp(28), dp(20), false)
		o.NextY = field("ny", "Next Y", o.NextY, dp(28), dp(20), false)
		wv := field("w", "Width (tiles)", strconv.Itoa(o.Width), dp(28), dp(20), false)
		hv := field("h", "Height (tiles)", strconv.Itoa(o.Height), dp(28), dp(20), false)
		if n, err := strconv.Atoi(wv); err == nil && n > 0 {
			o.Width = n
		}
		if n, err := strconv.Atoi(hv); err == nil && n > 0 {
			o.Height = n
		}
	case levelfmt.ObjSign:
		signR := image.Rect(r.Min.X+2, y, r.Max.X-2, y+dp(200))
		ui.MarkRect("objectText", signR)
		ui.Fill(c.Ops(), signR, color.NRGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 255})
		if !a.objSignInit {
			a.objSignInit = true
			a.objSign.SetText(strings.TrimRight(o.Text, "\n"))
		}
		func() {
			inner := signR.Inset(8)
			defer op.Offset(inner.Min).Push(c.Ops()).Pop()
			defer clip.Rect(image.Rect(0, 0, inner.Dx(), inner.Dy())).Push(c.Ops()).Pop()
			sub := c.Gtx
			sub.Constraints = layout.Exact(inner.Size())
			a.objSign.SingleLine = false
			a.objSign.Layout(sub, c.Fonts.Shaper, c.Fonts.Face("chevyray"), 12, ui.ColorOp(c.Ops(), color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}), ui.ColorOp(c.Ops(), c.Th.SelectionBg))
		}()
		y = signR.Max.Y
	case levelfmt.ObjChest:
		lw := c.Fonts.Measure(c.Gtx, "Item", 12, "chevyray", 1<<20, ui.AlignStart).X
		c.TextMid(image.Rect(labelX, y, labelX+lw, y+dp(30)), "Item", 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, ui.AlignStart)
		sel := 0
		for i, it := range chestItems {
			if it == o.ItemName {
				sel = i
			}
		}
		a.dropdownButton(c, "objChestItem", image.Rect(labelX+lw+8, y+4, r.Max.X-2-12, y+4+dp(22)), o.ItemName, chestItems, sel, func(i int) {
			o.ItemName = chestItems[i]
			ed.Dirty = true
			ed.Touch()
		})
		y += dp(30)
		sv := field("sign", "Sign Index", strconv.Itoa(o.SignIndex), dp(28), dp(20), false)
		if n, err := strconv.Atoi(sv); err == nil {
			o.SignIndex = n
		}
	case levelfmt.ObjBaddy:
		c.TextMid(image.Rect(labelX, y, r.Max.X-2-12, y+dp(34)), "Baddy options", 12, color.NRGBA{R: 0xaa, G: 0xaa, B: 0xaa, A: 255}, ui.AlignStart)
		y += dp(34)
		c.TextMid(image.Rect(labelX, y, r.Max.X-2-12, y+dp(21)), "Change the baddy type and baddy verses.", 11, color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 255}, ui.AlignStart)
		y += dp(25)
		rowH, inputH := dp(74), dp(22)
		fixed := dp(110)
		c.TextMid(image.Rect(labelX, y, labelX+fixed, y+rowH), "Type:", 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, ui.AlignStart)
		sel := o.BaddyType
		if sel < 0 || sel >= len(baddyTypeNames) {
			sel = 0
		}
		sheet, src, ok := level.Baddy(sel)
		fieldR := image.Rect(labelX+fixed+8, y+(rowH-inputH)/2, r.Max.X-2-12-src.Dx()-8, y+(rowH-inputH)/2+inputH)
		a.dropdownButton(c, "objBaddyType", fieldR, baddyTypeNames[sel], baddyTypeNames, sel, func(i int) {
			o.BaddyType = i
		})
		if ok {
			dst := image.Rect(r.Max.X-2-12-src.Dx(), y+(rowH-src.Dy())/2, r.Max.X-2-12, y+(rowH-src.Dy())/2+src.Dy())
			ui.MarkRect("objectPreview", dst)
			ui.DrawSubImage(c.Ops(), sheet, src, dst, true)
		}
		y += rowH
		o.Verses[0] = field("v0", "Attack verse:", o.Verses[0], dp(28), dp(20), true)
		o.Verses[1] = field("v1", "Hurt verse:", o.Verses[1], dp(28), dp(20), true)
		o.Verses[2] = field("v2", "Player hurt verse:", o.Verses[2], dp(44), dp(20), true)
	}
	fy := r.Max.Y - 2 - footerH
	ui.MarkRect("objectFooter", image.Rect(r.Min.X+2, fy, r.Max.X-2, r.Max.Y-2))
	ui.Fill(c.Ops(), image.Rect(r.Min.X+2, fy, r.Max.X-2, r.Max.Y-2), color.NRGBA{R: 0x35, G: 0x35, B: 0x35, A: 255})
	btn := func(id, label string, br image.Rectangle, bg, fg, border color.NRGBA, ic image.Image) bool {
		ui.MarkRect("object."+id, br)
		info, reg := a.area(id).Update(c.Gtx, br, pointer.CursorPointer)
		if info.Hover {
			bg = color.NRGBA{R: uint8(min(255, int(bg.R)+16)), G: uint8(min(255, int(bg.G)+16)), B: uint8(min(255, int(bg.B)+16)), A: 255}
		}
		ui.Bevel(c.Ops(), br, bg, border, info.Pressed && info.Hover)
		if ic != nil {
			tw := c.Fonts.Measure(c.Gtx, label, 12, "chevyray", 1<<20, ui.AlignStart).X
			x := br.Min.X + (br.Dx()-12-4-tw)/2
			iy := br.Min.Y + (br.Dy()-12)/2
			ui.DrawImage(c.Ops(), ic, image.Rect(x, iy, x+12, iy+12), true)
			c.TextMid(image.Rect(x+16, br.Min.Y, br.Max.X, br.Max.Y), label, 12, fg, ui.AlignStart)
		} else {
			c.TextMid(br, label, 12, fg, ui.AlignCenter)
		}
		reg()
		return info.Clicked
	}
	gray := color.NRGBA{R: 0x44, G: 0x44, B: 0x44, A: 255}
	text := color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}
	border := color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 255}
	blue := color.NRGBA{R: 0x44, G: 0x72, B: 0xC4, A: 255}
	rightX := r.Max.X - 2 - 12
	if o.Type == levelfmt.ObjBaddy {
		if btn("objDelete", "Delete", image.Rect(r.Min.X+2+12, fy+8, r.Min.X+2+12+dp(87), fy+8+dp(26)), color.NRGBA{R: 0x8b, G: 0, B: 0, A: 255}, iconWhite, color.NRGBA{R: 0x66, G: 0, B: 0, A: 255}, a.icon("trash", iconWhite)) {
			ed.Level.Objects = append(ed.Level.Objects[:a.objIndex], ed.Level.Objects[a.objIndex+1:]...)
			ed.Dirty = true
			ed.Touch()
			a.showObject = false
			return
		}
		if btn("objCancel", "Close", image.Rect(rightX-dp(62), fy+8, rightX, fy+8+dp(26)), gray, text, border, nil) {
			ed.Dirty = true
			ed.Touch()
			a.showObject = false
		}
	} else {
		saveR := image.Rect(rightX-dp(60), fy+8, rightX, fy+8+dp(22))
		cancelR := image.Rect(saveR.Min.X-8-dp(67), fy+8, saveR.Min.X-8, fy+8+dp(22))
		if o.Type == levelfmt.ObjLink {
			cancelR = cancelR.Add(image.Point{Y: 2})
			saveR = saveR.Add(image.Point{Y: 2})
			if btn("objHelper", "Link Helper", image.Rect(r.Min.X+2+12, fy+8, r.Min.X+2+12+dp(114), fy+8+dp(26)), color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 255}, color.NRGBA{R: 0xff, G: 0xd7, A: 255}, border, a.icon("link", color.NRGBA{R: 0xff, G: 0xd7, A: 255})) {
				a.beginLinkHelper()
				return
			}
		}
		if btn("objSave", "Save", saveR, blue, iconWhite, color.NRGBA{R: 0x30, G: 0x60, B: 0xa0, A: 255}, nil) {
			if o.Type == levelfmt.ObjSign {
				o.Text = strings.TrimRight(a.objSign.Text(), "\n")
			}
			ed.Dirty = true
			ed.Touch()
			a.showObject = false
		}
		if btn("objCancel", "Cancel", cancelR, gray, text, border, nil) {
			ed.Undo()
			a.showObject = false
		}
	}
}
