package app

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"gioui.org/io/pointer"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

var spriteSourceTypes = []string{"CUSTOM", "SPRITES", "BODY", "HEAD", "SWORD", "SHIELD", "HORSE", "PICS", "ATTR1", "ATTR2", "ATTR3", "PARAM1"}

func (a *App) ganiSpriteDialogOpen(an *gani.Animation, gv *ganiView, edit bool) {
	gv.spriteDialog = true
	gv.spriteEdit = edit
	gv.spriteSel = gv.selected
	gv.spriteInputs = map[string]*ui.InputState{}
	gv.spriteZoom = 1
	gv.spriteSource = 0
	if sp := an.Sprites[gv.selected]; sp != nil && edit {
		for i, t := range spriteSourceTypes {
			if t == spriteTypeName(sp) {
				gv.spriteSource = i
			}
		}
	}
}

func (a *App) ganiSpriteDialogInput(gv *ganiView, key string) *ui.InputState {
	if gv.spriteInputs == nil {
		gv.spriteInputs = map[string]*ui.InputState{}
	}
	if gv.spriteInputs[key] == nil {
		gv.spriteInputs[key] = &ui.InputState{}
	}
	return gv.spriteInputs[key]
}

func spriteDefaultImage(source string, an *gani.Animation) string {
	switch source {
	case "SPRITES":
		return "sprites.png"
	case "BODY":
		return "body.png"
	case "HEAD":
		return firstNonEmpty(an.Defaults["HEAD"], "head0.png")
	case "SWORD":
		return firstNonEmpty(an.Defaults["SWORD"], "sword1.png")
	case "SHIELD":
		return firstNonEmpty(an.Defaults["SHIELD"], "shield1.png")
	case "HORSE":
		return firstNonEmpty(an.Defaults["HORSE"], "horse.png")
	case "PICS":
		return "pics1.png"
	}
	if strings.HasPrefix(source, "ATTR") {
		return an.Defaults[source]
	}
	return ""
}

func loadSpriteImage(source, custom string, an *gani.Animation) image.Image {
	name := custom
	if source != "CUSTOM" {
		name = spriteDefaultImage(source, an)
	}
	if name == "" {
		return nil
	}
	for _, cand := range []string{"images/" + name, name} {
		if img, err := assets.Image(cand); err == nil && img != nil {
			return img
		}
	}
	return nil
}

func (a *App) drawGaniSpriteDialog(c *ui.Context, window image.Rectangle, an *gani.Animation, gv *ganiView) {
	sp := an.Sprites[gv.selected]
	ui.Fill(c.Ops(), window, color.NRGBA{A: 0xaa})
	w := c.Gtx.Metric.Dp(unit.Dp(780))
	h := c.Gtx.Metric.Dp(unit.Dp(875))
	if h > window.Dy()-20 {
		h = window.Dy() - 20
	}
	if w > window.Dx()-20 {
		w = window.Dx() - 20
	}
	r := image.Rect(window.Min.X+(window.Dx()-w)/2, window.Min.Y+(window.Dy()-h)/2, window.Min.X+(window.Dx()-w)/2+w, window.Min.Y+(window.Dy()-h)/2+h)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, c.Th.Border)
	title := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+34)
	ui.Fill(c.Ops(), title, c.Th.DialogTitle)
	label := "Add Sprite"
	if gv.spriteEdit {
		label = "Edit Sprite"
	}
	ui.DrawIcon(c.Ops(), a.icon("pencil", iconWhite), image.Rect(title.Min.X+10, title.Min.Y+9, title.Min.X+26, title.Min.Y+25))
	c.Text(image.Rect(title.Min.X+32, title.Min.Y, title.Max.X-40, title.Max.Y), label, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	if info, reg := a.area("gsdClose").Update(c.Gtx, image.Rect(title.Max.X-32, title.Min.Y+4, title.Max.X-4, title.Min.Y+30), pointer.CursorPointer); info.Clicked {
		gv.spriteDialog = false
		reg()
		return
	} else {
		reg()
		ui.DrawIcon(c.Ops(), a.icon("times", c.Th.TextDim), image.Rect(title.Max.X-28, title.Min.Y+11, title.Max.X-14, title.Min.Y+25))
	}
	leftW := min(c.Gtx.Metric.Dp(unit.Dp(320)), r.Dx()/2)
	left := image.Rect(r.Min.X+2, title.Max.Y+2, r.Min.X+2+leftW, r.Max.Y-42)
	right := image.Rect(left.Max.X+2, title.Max.Y+2, r.Max.X-2, r.Max.Y-42)
	ui.Fill(c.Ops(), left, c.Th.DialogBg)
	ui.Fill(c.Ops(), right, c.Th.PanelDark)
	// Initial values.
	mk := func(key, def string) *ui.InputState {
		if gv.spriteInputs == nil {
			gv.spriteInputs = map[string]*ui.InputState{}
		}
		if gv.spriteInputs[key] == nil {
			in := &ui.InputState{}
			in.SetText(def)
			gv.spriteInputs[key] = in
		}
		return gv.spriteInputs[key]
	}
	idxStart := 0
	for _, v := range an.Order {
		if v >= idxStart {
			idxStart = v + 1
		}
	}
	initLeft, initTop, initW, initH := 0, 0, 32, 32
	initComment := "New Sprite"
	initIndex := idxStart
	initCustom := ""
	initZoom := 1.0
	initRotate := 0.0
	initSX, initSY := 1.0, 1.0
	initMode := ""
	initColorEnabled := false
	initR, initG, initB, initA := 255, 255, 255, 255
	if gv.spriteEdit && sp != nil {
		initLeft, initTop, initW, initH = sp.Left, sp.Top, sp.Width, sp.Height
		initComment = sp.Comment
		initIndex = sp.Index
		if sp.Type == "CUSTOM" {
			initCustom = sp.CustomImage
		}
		initZoom = sp.Zoom
		if initZoom <= 0 {
			initZoom = 1
		}
		initRotate = sp.Rotation
		if sp.XScale != 0 {
			initSX = sp.XScale
		}
		if sp.YScale != 0 {
			initSY = sp.YScale
		}
		if sp.Mode != nil {
			initMode = strconv.Itoa(*sp.Mode)
		}
		if sp.ColorEffect != nil {
			initColorEnabled = true
			initR = int(sp.ColorEffect[0] * 255)
			initG = int(sp.ColorEffect[1] * 255)
			initB = int(sp.ColorEffect[2] * 255)
			initA = int(sp.ColorEffect[3] * 255)
		}
	}
	mk("source", spriteSourceTypes[gv.spriteSource])
	mk("image", initCustom)
	mk("comment", initComment)
	mk("index", strconv.Itoa(initIndex))
	mk("left", strconv.Itoa(initLeft))
	mk("top", strconv.Itoa(initTop))
	mk("width", strconv.Itoa(initW))
	mk("height", strconv.Itoa(initH))
	mk("cols", "1")
	mk("colsep", "0")
	mk("rows", "1")
	mk("rowsep", "0")
	mk("zoom", fmt.Sprintf("%g", initZoom))
	mk("rotate", fmt.Sprintf("%g", initRotate))
	mk("stretchx", fmt.Sprintf("%g", initSX))
	mk("stretchy", fmt.Sprintf("%g", initSY))
	mk("colorR", strconv.Itoa(initR))
	mk("colorG", strconv.Itoa(initG))
	mk("colorB", strconv.Itoa(initB))
	mk("colorA", strconv.Itoa(initA))
	mk("mode", initMode)
	vals := map[string]string{}
	x0 := left.Min.X + 10
	x1 := left.Max.X - 8
	y := left.Min.Y + 8
	lx1 := x0 + 100
	field := func(labelText, key, hint string) string {
		if y+24 > left.Max.Y {
			return ""
		}
		c.Text(image.Rect(x0, y, lx1-4, y+22), labelText, c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
		v, _ := c.Input(a.ganiSpriteDialogInput(gv, key), image.Rect(lx1, y, x1, y+22), "", hint)
		vals[key] = v
		y += 24
		return v
	}
	// Source dropdown.
	c.Text(image.Rect(x0, y, lx1-4, y+22), "Image Source:", c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
	src := spriteSourceTypes[gv.spriteSource]
	names := spriteSourceTypes
	a.dropdownButton(c, "gsdSource", image.Rect(lx1, y, x1, y+22), src, names, gv.spriteSource, func(i int) {
		if i >= 0 && i < len(names) {
			gv.spriteSource = i
			vals["source"] = names[i]
		}
	})
	vals["source"] = spriteSourceTypes[gv.spriteSource]
	y += 24
	field("Image File:", "image", "")
	field("Comment:", "comment", "")
	field("Sprite Index:", "index", "")
	// Size group.
	group := func(titleText string) {
		if y+22 > left.Max.Y {
			return
		}
		c.Text(image.Rect(x0, y, x1, y+20), titleText, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		y += 20
	}
	group("Sprite Size")
	field("Left:", "left", "")
	field("Top:", "top", "")
	field("Width:", "width", "")
	field("Height:", "height", "")
	group("Grid Settings")
	field("Columns:", "cols", "")
	field("Column Separation:", "colsep", "")
	field("Rows:", "rows", "")
	field("Row Separation:", "rowsep", "")
	group("Effects")
	// Color enabled + RGBA.
	if y+24 <= left.Max.Y {
		c.Text(image.Rect(x0, y, lx1-4, y+22), "Color Enabled:", c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
		col := c.Checkbox(a.bs("gsdColorOn"), image.Rect(lx1, y, lx1+120, y+20), "Color", initColorEnabled)
		vals["colorOn"] = map[bool]string{true: "true", false: "false"}[col]
		y += 24
	}
	field("Color R:", "colorR", "")
	field("Color G:", "colorG", "")
	field("Color B:", "colorB", "")
	field("Color A:", "colorA", "")
	field("Zoom:", "zoom", "")
	field("Rotate:", "rotate", "")
	// Mode dropdown.
	if y+24 <= left.Max.Y {
		c.Text(image.Rect(x0, y, lx1-4, y+22), "Mode:", c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
		modes := []string{"Simple (Off)", "Lights (0)", "Transparency (1)", "Blacklight (2)"}
		modeVals := []string{"", "0", "1", "2"}
		curMode := gv.spriteInputs["mode"].Editor.Text()
		mi := 0
		for i, mv := range modeVals {
			if mv == curMode {
				mi = i
			}
		}
		a.dropdownButton(c, "gsdMode", image.Rect(lx1, y, x1, y+22), modes[mi], modes, mi, func(i int) {
			if i >= 0 && i < len(modeVals) {
				gv.spriteInputs["mode"].SetText(modeVals[i])
			}
		})
		y += 24
	}
	field("StretchX:", "stretchx", "")
	field("StretchY:", "stretchy", "")
	// Apply last-typed values to own map (fields drawn above returned actual text).
	for key, in := range gv.spriteInputs {
		if in != nil {
			vals[key] = in.Editor.Text()
		}
	}
	vals["source"] = spriteSourceTypes[gv.spriteSource]
	vals["mode"] = gv.spriteInputs["mode"].Editor.Text()
	// Preview.
	c.Text(image.Rect(right.Min.X+8, right.Min.Y+6, right.Max.X-8, right.Min.Y+24), "Preview:", c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
	zr := image.Rect(right.Max.X-190, right.Min.Y+4, right.Max.X-8, right.Min.Y+26)
	if c.Button(a.bs("gsdCenter"), image.Rect(zr.Min.X, zr.Min.Y, zr.Min.X+30, zr.Max.Y), "", ui.ButtonOptions{Kind: ui.ButtonSmall, Icon: a.icon("crosshairs", iconWhite), IconSize: 11}) {
		gv.spriteZoom = 1
	}
	if c.Button(a.bs("gsdZoomOut"), image.Rect(zr.Min.X+34, zr.Min.Y, zr.Min.X+64, zr.Max.Y), "-", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 1}) {
		if gv.spriteZoom > 1 {
			gv.spriteZoom--
		}
	}
	c.TextMid(image.Rect(zr.Min.X+66, zr.Min.Y, zr.Min.X+126, zr.Max.Y), fmt.Sprintf("%d%%", gv.spriteZoom*100), c.Metrics.SmallSize, c.Th.Text, ui.AlignCenter)
	if c.Button(a.bs("gsdZoomIn"), image.Rect(zr.Min.X+128, zr.Min.Y, zr.Max.X, zr.Max.Y), "+", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 1}) {
		if gv.spriteZoom < 8 {
			gv.spriteZoom++
		}
	}
	preview := image.Rect(right.Min.X+4, right.Min.Y+30, right.Max.X-4, right.Max.Y-4)
	ui.Fill(c.Ops(), preview, c.Th.InputBg)
	ui.Stroke(c.Ops(), preview, 1, c.Th.Border)
	srcType := vals["source"]
	img := loadSpriteImage(srcType, strings.TrimSpace(vals["image"]), an)
	if img != nil {
		b := img.Bounds()
		scale := math.Min(float64(preview.Dx())/float64(max(1, b.Dx())), float64(preview.Dy())/float64(max(1, b.Dy())))
		if scale > float64(gv.spriteZoom) {
			scale = float64(gv.spriteZoom)
		}
		if scale < 0.05 {
			scale = 0.05
		}
		dw, dh := int(float64(b.Dx())*scale), int(float64(b.Dy())*scale)
		dx := preview.Min.X + (preview.Dx()-dw)/2
		dy := preview.Min.Y + (preview.Dy()-dh)/2
		dr := image.Rect(dx, dy, dx+dw, dy+dh)
		gv.spritePreview = preview
		gv.spriteImgScale = scale
		gv.spriteImgAt = image.Pt(dx, dy)
		ui.DrawImage(c.Ops(), img, dr, true)
		l, _ := strconv.Atoi(strings.TrimSpace(vals["left"]))
		t, _ := strconv.Atoi(strings.TrimSpace(vals["top"]))
		wv, _ := strconv.Atoi(strings.TrimSpace(vals["width"]))
		hv, _ := strconv.Atoi(strings.TrimSpace(vals["height"]))
		sel := image.Rect(dx+int(float64(l)*scale), dy+int(float64(t)*scale), dx+int(float64(l+wv)*scale), dy+int(float64(t+hv)*scale))
		if sel.Dx() > 0 && sel.Dy() > 0 {
			ui.Fill(c.Ops(), sel, color.NRGBA{R: 0x4a, G: 0x9e, B: 0xff, A: 40})
			ui.Stroke(c.Ops(), sel, 2, color.NRGBA{R: 0x4a, G: 0x9e, B: 0xff, A: 255})
		}
		cols, _ := strconv.Atoi(strings.TrimSpace(vals["cols"]))
		rows, _ := strconv.Atoi(strings.TrimSpace(vals["rows"]))
		colsep, _ := strconv.Atoi(strings.TrimSpace(vals["colsep"]))
		rowsep, _ := strconv.Atoi(strings.TrimSpace(vals["rowsep"]))
		if cols > 1 || rows > 1 {
			cellW := float64(wv-(max(1, cols)-1)*colsep) / float64(max(1, cols))
			cellH := float64(hv-(max(1, rows)-1)*rowsep) / float64(max(1, rows))
			for cy := 0; cy < max(1, rows); cy++ {
				for cx := 0; cx < max(1, cols); cx++ {
					gx := float64(sel.Min.X) + float64(cx)*(cellW+float64(colsep))*scale
					gy := float64(sel.Min.Y) + float64(cy)*(cellH+float64(rowsep))*scale
					gr := image.Rect(int(gx), int(gy), int(gx+cellW*scale), int(gy+cellH*scale))
					ui.Stroke(c.Ops(), gr, 1, color.NRGBA{R: 0xff, G: 0xc8, B: 0x32, A: 220})
				}
			}
		}
	}
	// Preview drag selects a region.
	if info, reg := a.area("gsdPreview").Update(c.Gtx, preview, pointer.CursorCrosshair); info.Started {
		gv.spriteDragging = true
		gv.spriteDragFrom = info.Position.Add(preview.Min)
		reg()
	} else if info.Dragging && gv.spriteDragging {
		reg()
		cur := info.Position.Add(preview.Min)
		x0i, y0i := gv.spriteDragFrom.X, gv.spriteDragFrom.Y
		x1i, y1i := cur.X, cur.Y
		if x0i > x1i {
			x0i, x1i = x1i, x0i
		}
		if y0i > y1i {
			y0i, y1i = y1i, y0i
		}
		if gv.spriteImgScale > 0 {
			l := int(float64(x0i-gv.spriteImgAt.X) / gv.spriteImgScale)
			t := int(float64(y0i-gv.spriteImgAt.Y) / gv.spriteImgScale)
			wv := int(float64(x1i-x0i) / gv.spriteImgScale)
			hv := int(float64(y1i-y0i) / gv.spriteImgScale)
			if wv > 0 && hv > 0 {
				gv.spriteInputs["left"].Editor.SetText(strconv.Itoa(l))
				gv.spriteInputs["top"].Editor.SetText(strconv.Itoa(t))
				gv.spriteInputs["width"].Editor.SetText(strconv.Itoa(wv))
				gv.spriteInputs["height"].Editor.SetText(strconv.Itoa(hv))
			}
		}
	} else {
		reg()
		if info.Released {
			gv.spriteDragging = false
		}
	}
	// Footer buttons.
	fy := r.Max.Y - 38
	bw := c.Gtx.Metric.Dp(unit.Dp(88))
	if c.Button(a.bs("gsdCancel"), image.Rect(r.Max.X-16-bw, fy, r.Max.X-16, fy+28), "Close", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		gv.spriteDialog = false
		return
	}
	if c.Button(a.bs("gsdApply"), image.Rect(r.Max.X-32-2*bw, fy, r.Max.X-32-bw, fy+28), map[bool]string{true: "Update", false: "Add"}[gv.spriteEdit], ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		a.applyGaniSpriteDialog(an, gv, vals)
		gv.spriteDialog = false
	}
}

func (a *App) applyGaniSpriteDialog(an *gani.Animation, gv *ganiView, vals map[string]string) {
	atoi := func(key string, def int) int {
		v, err := strconv.Atoi(strings.TrimSpace(vals[key]))
		if err != nil {
			return def
		}
		return v
	}
	atof := func(key string, def float64) float64 {
		v, err := strconv.ParseFloat(strings.TrimSpace(vals[key]), 64)
		if err != nil {
			return def
		}
		return v
	}
	src := vals["source"]
	if src == "" {
		src = spriteSourceTypes[gv.spriteSource]
	}
	a.ganiSnapshot(an, gv)
	apply := func(sp *gani.Sprite) {
		if src == "CUSTOM" {
			sp.Type = "CUSTOM"
			sp.CustomImage = strings.TrimSpace(vals["image"])
		} else {
			sp.Type = src
			sp.CustomImage = ""
		}
		sp.Comment = vals["comment"]
		sp.Left = atoi("left", 0)
		sp.Top = atoi("top", 0)
		sp.Width = max(1, atoi("width", 32))
		sp.Height = max(1, atoi("height", 32))
		sp.Zoom = atof("zoom", 1)
		if sp.Zoom <= 0 {
			sp.Zoom = 1
		}
		sp.Rotation = atof("rotate", 0)
		sp.XScale = atof("stretchx", 1)
		sp.YScale = atof("stretchy", 1)
		if sp.XScale == 0 {
			sp.XScale = 1
		}
		if sp.YScale == 0 {
			sp.YScale = 1
		}
		if vals["colorOn"] == "true" {
			sp.ColorEffect = &[4]float64{
				float64(atoi("colorR", 255)) / 255,
				float64(atoi("colorG", 255)) / 255,
				float64(atoi("colorB", 255)) / 255,
				float64(atoi("colorA", 255)) / 255,
			}
		} else {
			sp.ColorEffect = nil
		}
		switch vals["mode"] {
		case "0":
			v := 0
			sp.Mode = &v
		case "1":
			v := 1
			sp.Mode = &v
		case "2":
			v := 2
			sp.Mode = &v
		default:
			sp.Mode = nil
		}
	}
	if gv.spriteEdit {
		if sp := an.Sprites[gv.selected]; sp != nil {
			apply(sp)
		}
	} else {
		idx := atoi("index", -1)
		if idx < 0 {
			for _, v := range an.Order {
				if v >= idx {
					idx = v + 1
				}
			}
		}
		cols := max(1, atoi("cols", 1))
		rows := max(1, atoi("rows", 1))
		colsep := atoi("colsep", 0)
		rowsep := atoi("rowsep", 0)
		w := max(1, atoi("width", 32))
		h := max(1, atoi("height", 32))
		left := atoi("left", 0)
		top := atoi("top", 0)
		comment := vals["comment"]
		for ry := 0; ry < rows; ry++ {
			for cx := 0; cx < cols; cx++ {
				sp := &gani.Sprite{Index: idx + ry*cols + cx, XScale: 1, YScale: 1, Zoom: 1}
				apply(sp)
				sp.Left = left + cx*(w+colsep)
				sp.Top = top + ry*(h+rowsep)
				sp.Width = w
				sp.Height = h
				sp.Comment = comment
				an.Sprites[sp.Index] = sp
				an.Order = append(an.Order, sp.Index)
			}
		}
		gv.selected = idx
		gv.scrollToSel = true
		gv.inputs = map[string]*ui.InputState{}
	}
	a.markGaniDirty(a.docs[a.active])
}
