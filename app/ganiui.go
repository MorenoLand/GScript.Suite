package app

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	xdraw "golang.org/x/image/draw"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/audio"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/theme"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type ganiView struct {
	frame             int
	dir               int
	zoom              float64
	panX              int
	panY              int
	panning           bool
	panStart          image.Point
	panBaseX          int
	panBaseY          int
	playing           bool
	playStart         time.Time
	selected          int
	split             bool
	onion             bool
	pixelGrid         bool
	mirror            bool
	panelsHidden      bool
	historyLog        bool
	movieDefaultsOpen bool
	defaultsOpen      bool
	movieEdit         string
	movieSfx          map[string]bool
	movieTime         float64
	timelineFrame     int
	thumbKey          movieThumbKey
	thumbs            map[int]op.CallOp
	frameFieldFrame   int
	insertSprite      int
	insertX           int
	insertY           int
	insertHover       bool
	insertFromList    bool
	canvasRect        image.Rectangle
	spriteScroll      ui.ScrollState
	spritePickScroll  ui.ScrollState
	timelineScroll    ui.ScrollState
	timelineZoom      float64
	inputs            map[string]*ui.InputState
	spriteSliders     [4]ui.SliderState
	timelineSlider    ui.SliderState
	undo              []*gani.Animation
	redo              []*gani.Animation
	undoDesc          []string
	clipboard         *gani.Frame
	movieSel          int
	movieInputs       map[string]*ui.InputState
	movieScroll       ui.ScrollState
	movieMax          int
	movieDrag         bool
	movieDragID       int
	movieDragBaseX    float64
	movieDragBaseY    float64
	movieDragLastX    float64
	movieDragLastY    float64
	movieDragStart    image.Point
	movieDragSnapped  bool
	movieGanis        map[string]*gani.Animation
	spriteDialog      bool
	spriteEdit        bool
	spriteSel         int
	spriteInputs      map[string]*ui.InputState
	spriteSource      int
	spriteZoom        int
	spriteDragFrom    image.Point
	spriteDragging    bool
	spritePreview     image.Rectangle
	spriteAttachSel   int
	attachDrag        bool
	attachDragIdx     int
	attachDragStart   image.Point
	attachStartX      int
	attachStartY      int
	spriteImgScale    float64
	spriteImgAt       image.Point
	settingsScroll    ui.ScrollState
	spriteEditScroll  ui.ScrollState
	spriteEditH       int
	settingsH         int
	scrollToSel       bool
	lastSoundFrame    int
	pieceSel          int
	pieceSelSet       map[int]bool
	pieceStartPos     map[int]image.Point
	pieceDrag         bool
	pieceDragStart    image.Point
	pieceStartX       int
	pieceStartY       int
	transformMode     int
	transformPiece    int
	transformSprite   int
	transformCenter   image.Point
	transformStart    image.Point
	transformAngle    float64
	transformRot      float64
	transformXScale   float64
	transformYScale   float64
	boxSelecting      bool
	boxStart          image.Point
	boxEnd            image.Point
	selFrame          int
	selDir            int
	frameDrag         int
	frameDragX        int
	frameDragActive   bool
	settingsWheel     ui.WheelArea
	spriteEditWheel   ui.WheelArea
	movieWheel        ui.WheelArea
	soundSel          int
}

func newGaniView() *ganiView {
	return &ganiView{zoom: 1, dir: 2, selected: -1, pieceSel: -1, pieceSelSet: map[int]bool{}, pieceStartPos: map[int]image.Point{}, selFrame: -2, selDir: -2, historyLog: true, movieSfx: map[string]bool{}, movieDragID: -1, timelineFrame: -1, frameFieldFrame: -1, timelineZoom: 1, spriteAttachSel: -1, insertSprite: -1, inputs: map[string]*ui.InputState{}}
}

func (a *App) activeGani() (*gani.Animation, *ganiView, *Doc) {
	if a.active < 0 || a.active >= len(a.docs) {
		return nil, nil, nil
	}
	d := a.docs[a.active]
	if d.Kind != KindGani {
		return nil, nil, d
	}
	if d.GV == nil {
		d.GV = newGaniView()
	}
	return d.Gani, d.GV, d
}

func (a *App) openGani(name string, data []byte, path string) error {
	an, err := gani.Parse(data)
	if err != nil {
		return err
	}
	gv := newGaniView()
	if an.SingleDir {
		gv.dir = 0
	}
	d := &Doc{Kind: KindGani, Title: name, Gani: an, GaniPath: path, GV: gv}
	d.GV.selected = firstSprite(an)
	a.openDocument(d)
	return nil
}

func ganiEffectiveDir(an *gani.Animation, dir int) int {
	if an != nil && an.SingleDir {
		return 0
	}
	if dir < 0 || dir > 3 {
		return 2
	}
	return dir
}

func firstSprite(a *gani.Animation) int {
	if len(a.Order) > 0 {
		return a.Order[0]
	}
	return -1
}

func (a *App) drawGani(c *ui.Context, r image.Rectangle) {
	an, gv, _ := a.activeGani()
	if an == nil {
		a.drawEmpty(c, r)
		return
	}
	y := r.Min.Y
	toolbarH := c.Gtx.Metric.Dp(unit.Dp(52))
	tabsH := c.Gtx.Metric.Dp(unit.Dp(32))
	a.drawMainToolbar(c, image.Rect(r.Min.X, y, r.Max.X, y+toolbarH))
	y += toolbarH
	a.drawDocTabs(c, image.Rect(r.Min.X, y, r.Max.X, y+tabsH))
	y += tabsH
	timelineH := c.Gtx.Metric.Dp(unit.Dp(222))
	if !a.timelinePreviews {
		timelineH = c.Gtx.Metric.Dp(unit.Dp(150))
	}
	main := image.Rect(r.Min.X, y, r.Max.X, r.Max.Y-timelineH)
	timeline := image.Rect(r.Min.X, main.Max.Y+4, r.Max.X, r.Max.Y)
	ui.MarkRect("gani.main", main)
	ui.MarkRect("gani.timeline", timeline)
	a.drawGaniMain(c, main, an, gv)
	a.drawGaniTimeline(c, timeline, an, gv)
	if gv.spriteDialog {
		a.drawGaniSpriteDialog(c, r, an, gv)
	}
	// Playback advances from the current animation time.
	if an.Movie {
		count := an.FrameCount
		if count <= 0 {
			count = 100
		}
		if gv.frame >= count {
			gv.frame = count - 1
		}
		if gv.playing {
			last := count - 1
			if an.Loop {
				last = count
			}
			ms, total := c.Gtx.Now.Sub(gv.playStart).Seconds()*1000, float64(last+1)*50
			if ms >= total {
				if an.Loop {
					ms = math.Mod(ms, total)
				} else {
					gv.playing, ms = false, float64(last)*50
				}
			}
			gv.movieTime = min(float64(last), ms/50)
			if frame := min(count-1, int(gv.movieTime)); frame != gv.frame {
				if frame < gv.frame {
					clear(gv.movieSfx)
				}
				gv.frame = frame
			}
		}
	} else if gv.playing && len(an.Frames) > 0 {
		ms := int(c.Gtx.Now.Sub(gv.playStart).Milliseconds())
		gv.frame = an.FrameAt(ms)
		if gv.frame != gv.lastSoundFrame {
			gv.lastSoundFrame = gv.frame
			if gv.frame >= 0 && gv.frame < len(an.Frames) && len(an.Frames[gv.frame].Sounds) > 0 {
				audio.Play(an.Frames[gv.frame].Sounds[0].FileName)
			}
		}
	}
}

func dirName(d int) string {
	switch d {
	case 0:
		return "UP"
	case 1:
		return "LEFT"
	case 3:
		return "RIGHT"
	default:
		return "DOWN"
	}
}

func (a *App) drawGaniSpriteToolbar(c *ui.Context, r image.Rectangle, gv *ganiView) {
	ui.Fill(c.Ops(), r, c.Th.PanelHeader)
	ui.Fill(c.Ops(), image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), c.Th.PanelDark)
	x := r.Min.X + 8
	y := r.Min.Y + 8
	bs := c.Gtx.Metric.Dp(unit.Dp(32))
	icons := []struct{ id, ico, tip string }{
		{"gsAdd", "plus", "Add New Sprite - select a region from an image"},
		{"gsEdit", "pencil", "Edit Sprite - modify the selected sprite's image region"},
		{"gsImport", "file-import", "Import Sprites - import sprite definitions from another .gani file"},
		{"gsCopy", "copy", "Copy Sprite - copy to clipboard for pasting into another tab"},
		{"gsPaste", "paste", "Paste Sprite - paste a copied sprite definition"},
		{"gsDelete", "trash", "Delete Sprite - remove the selected sprite definition"},
		{"gsBrowse", "folder-open", "Browse Workspace - browse images and ganis from the loaded workspace"},
	}
	for _, ic := range icons {
		btnR := image.Rect(x, y, x+bs, y+bs)
		ui.MarkRect("ganiSpriteToolbar:"+ic.id, btnR)
		if c.Button(a.bs(ic.id), btnR, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon(ic.ico, iconWhite), IconSize: 16, Tooltip: ic.tip}) {
			if an, view, _ := a.activeGani(); an != nil {
				a.ganiSpriteAction(an, view, ic.id)
			}
		}
		x += bs + 4
	}
}

func (a *App) drawGaniDirection(c *ui.Context, r image.Rectangle, gv *ganiView) {
	bar := image.Rect(r.Min.X+1, r.Min.Y, r.Max.X-10, r.Max.Y)
	ui.Fill(c.Ops(), bar, c.Th.PanelHeader)
	ui.Fill(c.Ops(), image.Rect(bar.Min.X, bar.Max.Y-1, bar.Max.X, bar.Max.Y), c.Th.PanelDark)
	ui.MarkRect("ganiDirectionBar", bar)
	c.Text(image.Rect(bar.Min.X+8, bar.Min.Y+14, bar.Min.X+70, bar.Min.Y+32), "Direction:", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	dr := image.Rect(bar.Min.X+71, bar.Min.Y+8, bar.Max.X-8, bar.Min.Y+38)
	ui.MarkRect("ganiDirectionDropdown", dr)
	dirs := []string{"UP", "LEFT", "DOWN", "RIGHT"}
	a.dropdownButton(c, "ganiDir", dr, dirName(gv.dir), dirs, gv.dir, func(i int) { gv.dir = i })
}

func (a *App) drawGaniMain(c *ui.Context, r image.Rectangle, an *gani.Animation, gv *ganiView) {
	split := c.Gtx.Metric.Dp(unit.Dp(4))
	leftW := c.Gtx.Metric.Dp(unit.Dp(270))
	rightW := c.Gtx.Metric.Dp(unit.Dp(250))
	if r.Dx() < c.Gtx.Metric.Dp(unit.Dp(560)) {
		leftW = r.Dx() / 2
		rightW = 0
	}
	if gv.panelsHidden {
		leftW, rightW, split = 0, 0, 0
	}
	left := image.Rect(r.Min.X, r.Min.Y, r.Min.X+leftW, r.Max.Y)
	sl := image.Rect(left.Max.X, r.Min.Y, left.Max.X+split, r.Max.Y)
	right := image.Rect(r.Max.X-rightW, r.Min.Y, r.Max.X, r.Max.Y)
	sr := image.Rect(right.Min.X-split, r.Min.Y, right.Min.X, r.Max.Y)
	center := image.Rect(sl.Max.X, r.Min.Y, sr.Min.X, r.Max.Y)
	ui.MarkRect("gani.left", left)
	ui.MarkRect("gani.center", center)
	ui.MarkRect("gani.right", right)
	ui.Fill(c.Ops(), sl, color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff})
	ui.Fill(c.Ops(), image.Rect(sl.Min.X, sl.Min.Y, sl.Min.X+1, sl.Max.Y), color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xff})
	ui.Fill(c.Ops(), sr, color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff})
	ui.Fill(c.Ops(), image.Rect(sr.Min.X, sr.Min.Y, sr.Min.X+1, sr.Max.Y), color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xff})
	if !gv.panelsHidden {
		a.drawGaniSprites(c, left, an, gv)
	}
	a.drawGaniCanvas(c, center, an, gv)
	if !gv.panelsHidden {
		a.drawGaniSettings(c, right, an, gv)
	}
}

func (a *App) drawGaniSprites(c *ui.Context, r image.Rectangle, an *gani.Animation, gv *ganiView) {
	ui.Fill(c.Ops(), r, c.Th.Panel)
	ui.Fill(c.Ops(), image.Rect(r.Max.X-1, r.Min.Y, r.Max.X, r.Max.Y), c.Th.Border)
	toolbarH := c.Gtx.Metric.Dp(unit.Dp(49))
	a.drawGaniSpriteToolbar(c, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+toolbarH), gv)
	list := image.Rect(r.Min.X, r.Min.Y+toolbarH, r.Max.X-1, r.Min.Y+toolbarH+c.Gtx.Metric.Dp(unit.Dp(220)))
	ui.Fill(c.Ops(), list, c.Th.PanelDark)
	gap := c.Gtx.Metric.Dp(unit.Dp(4))
	cardH := c.Gtx.Metric.Dp(unit.Dp(105))
	innerW := list.Dx() - 8
	cols := max(1, (innerW+gap)/(c.Gtx.Metric.Dp(unit.Dp(64))+gap))
	cardW := (innerW - (cols-1)*gap) / cols
	rows := (len(an.Order) + cols - 1) / cols
	contentH := list.Dy() - 8
	needScroll := rows*cardH+max(0, rows-1)*gap > contentH
	if needScroll {
		innerW -= 10
		cols = max(1, (innerW+gap)/(c.Gtx.Metric.Dp(unit.Dp(64))+gap))
		cardW = (innerW - (cols-1)*gap) / cols
		rows = (len(an.Order) + cols - 1) / cols
	}
	cellW := cardW + gap
	cellH := cardH + gap
	maxScroll := rows*cardH + max(0, rows-1)*gap - contentH
	if maxScroll < 0 {
		maxScroll = 0
	}
	info, reg := a.area("ganiSpriteList").Update(c.Gtx, list, pointer.CursorDefault)
	reg()
	if info.Scroll.Y != 0 {
		gv.spriteScroll.Offset += info.Scroll.Y
	}
	gv.spriteScroll.Clamp(maxScroll)
	if gv.scrollToSel && gv.selected >= 0 {
		for i, idx := range an.Order {
			if idx == gv.selected {
				row := i / max(1, cols)
				target := row*cellH - list.Dy()/2
				gv.spriteScroll.Offset = clamp(target, 0, maxScroll)
				break
			}
		}
		gv.scrollToSel = false
	}
	hover := -1
	if info.Hover {
		col := (info.Position.X - 4) / max(1, cellW)
		row := (info.Position.Y - 4 + gv.spriteScroll.Offset) / max(1, cellH)
		if col >= 0 && col < cols && row >= 0 {
			if i := row*cols + col; i >= 0 && i < len(an.Order) {
				hover = i
			}
		}
	}
	ui.WithClip(c.Ops(), list, func() {
		for i, idx := range an.Order {
			sp := an.Sprites[idx]
			if sp == nil {
				continue
			}
			col := i % cols
			row := i / cols
			cr := image.Rect(list.Min.X+4+col*cellW, list.Min.Y+4+row*cellH-gv.spriteScroll.Offset,
				list.Min.X+4+col*cellW+cardW, list.Min.Y+4+row*cellH+cardH-gv.spriteScroll.Offset)
			ui.MarkRect(fmt.Sprintf("gani.sprite:%d", idx), cr)
			ui.Fill(c.Ops(), cr, c.Th.SpriteBg)
			if idx == gv.selected {
				ui.Stroke(c.Ops(), cr, 2, c.Th.SpriteSelected)
			} else {
				ui.Stroke(c.Ops(), cr, 1, color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff})
				ui.Fill(c.Ops(), image.Rect(cr.Min.X, cr.Min.Y, cr.Max.X, cr.Min.Y+1), color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xff})
				ui.Fill(c.Ops(), image.Rect(cr.Min.X, cr.Min.Y, cr.Min.X+1, cr.Max.Y), color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xff})
				if i == hover {
					ui.Fill(c.Ops(), cr, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x10})
				}
			}
			if img := an.ImageFor(sp); img != nil {
				src := image.Rect(sp.Left, sp.Top, sp.Left+sp.Width, sp.Top+sp.Height)
				canvasR := image.Rect(cr.Min.X+9, cr.Min.Y+9, cr.Min.X+73, cr.Min.Y+73)
				scale := 1.0
				if sp.Width > 64 || sp.Height > 64 {
					scale = math.Min(64/float64(max(1, sp.Width)), 64/float64(max(1, sp.Height)))
				}
				w, h := max(1, int(math.Round(float64(sp.Width)*scale))), max(1, int(math.Round(float64(sp.Height)*scale)))
				dr := image.Rect(canvasR.Min.X+(canvasR.Dx()-w)/2, canvasR.Min.Y+(canvasR.Dy()-h)/2, canvasR.Min.X+(canvasR.Dx()-w)/2+w, canvasR.Min.Y+(canvasR.Dy()-h)/2+h)
				ui.MarkRect(fmt.Sprintf("gani.spriteThumb:%d", idx), dr)
				ui.DrawSubImage(c.Ops(), img, src, dr, true)
			}
			c.TextMid(image.Rect(cr.Min.X, cr.Min.Y+80, cr.Max.X, cr.Min.Y+98), fmt.Sprintf("%d", idx), 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}, ui.AlignCenter)
		}
	})
	a.scrollBar(c, "ganiSpriteBar", list, &gv.spriteScroll.Offset, maxScroll+list.Dy())
	abs := info.Position.Add(list.Min)
	spriteIndexAt := func(p image.Point) int {
		col := (p.X - list.Min.X - 4) / max(1, cellW)
		row := (p.Y - list.Min.Y - 4 + gv.spriteScroll.Offset) / max(1, cellH)
		if !p.In(list) || col < 0 || col >= cols || row < 0 {
			return -1
		}
		i := row*cols + col
		if i < 0 || i >= len(an.Order) {
			return -1
		}
		return i
	}
	if info.Started && !an.Movie {
		if i := spriteIndexAt(abs); i >= 0 {
			gv.selected = an.Order[i]
			gv.pieceSel = -1
			gv.insertSprite = gv.selected
			gv.insertFromList = true
			gv.insertX, gv.insertY = abs.X, abs.Y
			gv.insertHover = abs.In(gv.canvasRect)
			gv.inputs = map[string]*ui.InputState{}
		}
	}
	if gv.insertFromList {
		if info.Pressed || info.Dragging {
			gv.insertX, gv.insertY = abs.X, abs.Y
			gv.insertHover = abs.In(gv.canvasRect)
		}
		if info.Released {
			if abs.In(gv.canvasRect) {
				a.ganiInsertPiece(an, gv, abs)
			}
			gv.insertFromList = false
			if !abs.In(gv.canvasRect) {
				gv.insertHover = false
			}
		}
	}
	if info.Clicked && abs.In(list) {
		if i := spriteIndexAt(abs); i >= 0 {
			gv.selected = an.Order[i]
			gv.pieceSel = -1
			gv.insertSprite = gv.selected
			gv.insertFromList = false
			gv.inputs = map[string]*ui.InputState{}
			if info.Double && an.Sprites[gv.selected] != nil {
				a.ganiSpriteDialogOpen(an, gv, true)
			}
		}
	}

	// Sprite edit panel.
	split := image.Rect(r.Min.X, list.Max.Y, r.Max.X, list.Max.Y+4)
	ui.Fill(c.Ops(), split, c.Th.Border)
	edit := image.Rect(r.Min.X, split.Max.Y, r.Max.X, r.Max.Y)
	ui.Fill(c.Ops(), edit, c.Th.Panel)
	defer func() {
		if d := gv.spriteEditWheel.Update(c.Gtx, edit); d.Y != 0 {
			gv.spriteEditScroll.Offset += d.Y
			gv.spriteEditScroll.Clamp(max(0, gv.spriteEditH-edit.Dy()))
		}
	}()
	einfo, ereg := a.area("ganiSpriteEditScroll").Update(c.Gtx, edit, pointer.CursorDefault)
	ereg()
	if einfo.Scroll.Y != 0 {
		gv.spriteEditScroll.Offset += einfo.Scroll.Y
	}
	a.ganiScrollDebug2 = einfo.Scroll.Y
	if gv.spriteEditH > 0 {
		gv.spriteEditScroll.Clamp(max(0, gv.spriteEditH-edit.Dy()))
	}
	eoff := gv.spriteEditScroll.Offset
	ui.WithClip(c.Ops(), edit, func() {
		sp := an.Sprites[gv.selected]
		if sp == nil {
			c.Text(edit, "Select a sprite", c.Metrics.SmallSize, c.Th.TextDim, ui.AlignCenter)
			return
		}
		ip := func(key string) *ui.InputState {
			if gv.inputs[key] == nil {
				gv.inputs[key] = &ui.InputState{}
			}
			return gv.inputs[key]
		}
		field := func(key, label string, labelY int, ed *ui.InputState, value string, readOnly bool) string {
			labelY -= eoff
			labelR := image.Rect(edit.Min.X+8, edit.Min.Y+labelY, edit.Min.X+251, edit.Min.Y+labelY+18)
			fr := image.Rect(edit.Min.X+8, edit.Min.Y+labelY+24, edit.Min.X+251, edit.Min.Y+labelY+54)
			ui.MarkRect("gani.spriteLabel:"+key, labelR)
			ui.MarkRect("gani.spriteInput:"+key, fr)
			if labelY+54 < 0 || edit.Min.Y+labelY > edit.Max.Y {
				return value
			}
			c.Text(labelR, label, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
			if readOnly {
				ui.Sunken(c.Ops(), fr, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
				c.TextMid(image.Rect(fr.Min.X+8, fr.Min.Y, fr.Max.X-8, fr.Max.Y), value, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
				return value
			}
			v, _ := c.Input(ed, fr, value, "")
			return v
		}
		field("id", "Sprite ID:", 13, ip("id"), strconv.Itoa(sp.Index), true)
		c.Text(image.Rect(edit.Min.X+8, edit.Min.Y+89-eoff, edit.Max.X-8, edit.Min.Y+107-eoff), "Source:", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		srcR := image.Rect(edit.Min.X+8, edit.Min.Y+113-eoff, edit.Min.X+251, edit.Min.Y+143-eoff)
		typeSel := 0
		for i, t := range spriteTypes {
			if t == spriteTypeName(sp) {
				typeSel = i
			}
		}
		a.dropdownButton(c, "spriteSource", srcR, spriteTypeName(sp), spriteTypes, typeSel, func(i int) {
			sp.Type = spriteTypes[i]
			if sp.Type == "CUSTOM" && sp.CustomImage == "" {
				sp.CustomImage = "sprites.png"
			}
			an.Order = append([]int(nil), an.Order...)
			gv.inputs = map[string]*ui.InputState{}
			a.markGaniDirty(a.docs[a.active])
		})
		if sp.Type == "CUSTOM" {
			if v := field("image", "Image:", 153, ip("image"), sp.CustomImage, false); v != sp.CustomImage {
				sp.CustomImage = strings.TrimSpace(v)
				a.markGaniDirty(a.docs[a.active])
			}
		} else {
			field("image", "Image:", 153, ip("image"), sp.CustomImage, true)
		}
		// Fields below the visible panel area remain editable via scrolling.
		if v := field("comment", "Comment:", 229, ip("comment"), sp.Comment, false); v != sp.Comment {
			sp.Comment = v
			a.markGaniDirty(a.docs[a.active])
		}
		scaleRow := func(idx int, labelY int, label, key string, val *float64, minV, maxV float64) {
			y := edit.Min.Y + labelY - eoff
			c.Text(image.Rect(edit.Min.X+8, y, edit.Min.X+251, y+18), label, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
			sl := image.Rect(edit.Min.X+8, y+28, edit.Min.X+251, y+44)
			ui.MarkRect("gani.spriteLabel:"+key, image.Rect(edit.Min.X+8, y, edit.Min.X+251, y+18))
			ui.MarkRect("gani.spriteSlider:"+key, sl)
			sv := c.SliderTall(&gv.spriteSliders[idx], sl, *val, minV, maxV)
			if sv != *val {
				*val = sv
				a.markGaniDirty(a.docs[a.active])
			}
			fr := image.Rect(edit.Min.X+8, y+48, edit.Min.X+251, y+80)
			ui.MarkRect("gani.spriteInput:"+key, fr)
			want := fmt.Sprintf("%g", *val)
			st := ip(key)
			syncInput(c, st, want)
			txt, _ := c.Input(st, fr, want, "")
			if f, err := strconv.ParseFloat(strings.TrimSpace(txt), 64); err == nil && f != *val {
				*val = f
				a.markGaniDirty(a.docs[a.active])
			}
		}
		scaleRow(0, 305, "X Scale:", "spSX", &sp.XScale, 0.01, 8)
		scaleRow(1, 407, "Y Scale:", "spSY", &sp.YScale, 0.01, 8)
		scaleRow(2, 509, "Rotation:", "spRotate", &sp.Rotation, 0, 360)
		scaleRow(3, 611, "Zoom:", "spZoom", &sp.Zoom, 0.01, 8)

		modeY := edit.Min.Y + 713 - eoff
		c.Text(image.Rect(edit.Min.X+8, modeY, edit.Min.X+251, modeY+18), "Mode:", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		modes := []string{"Simple (Off)", "Lights (0)", "Transparency (1)", "Blacklight (2)"}
		mi := 0
		if sp.Mode != nil {
			mi = clamp(*sp.Mode+1, 1, 3)
		}
		a.dropdownButton(c, "spMode", image.Rect(edit.Min.X+8, modeY+24, edit.Min.X+251, modeY+54), modes[mi], modes, mi, func(i int) {
			a.ganiSnapshot(an, gv)
			if i == 0 {
				sp.Mode = nil
			} else {
				v := i - 1
				sp.Mode = &v
			}
			a.markGaniDirty(a.docs[a.active])
		})

		rectY := edit.Min.Y + 777 - eoff
		c.Text(image.Rect(edit.Min.X+8, rectY, edit.Min.X+251, rectY+18), "Rect:", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		rectVals := []struct {
			label  string
			val    *int
			labelY int
			inputY int
		}{{"X:", &sp.Left, 812, 801}, {"Y:", &sp.Top, 861, 847}, {"W:", &sp.Width, 907, 893}, {"H:", &sp.Height, 953, 939}}
		for i, rv := range rectVals {
			ly := edit.Min.Y + rv.labelY - eoff
			y := edit.Min.Y + rv.inputY - eoff
			c.Text(image.Rect(edit.Min.X+8, ly, edit.Min.X+19, ly+18), rv.label, c.Metrics.SmallSize, c.Th.TextDim, ui.AlignStart)
			fr := image.Rect(edit.Min.X+27, y, edit.Min.X+251, y+30)
			ui.MarkRect("gani.spriteRect:"+rv.label, fr)
			ui.Sunken(c.Ops(), fr, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
			st := ip("rect" + rv.label)
			want := strconv.Itoa(*rv.val)
			syncInput(c, st, want)
			v, _ := c.Input(st, image.Rect(fr.Min.X+2, fr.Min.Y, fr.Max.X-34, fr.Max.Y), want, "")
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n != *rv.val {
				*rv.val = n
				a.markGaniDirty(a.docs[a.active])
			}
			spR := image.Rect(fr.Max.X-32, fr.Min.Y, fr.Max.X-30+16, fr.Max.Y)
			if info, reg := a.area(fmt.Sprintf("spRectUp%d", i)).Update(c.Gtx, image.Rect(fr.Max.X-32, fr.Min.Y, fr.Max.X-16, fr.Max.Y), pointer.CursorPointer); info.Clicked {
				*rv.val++
				a.markGaniDirty(a.docs[a.active])
				reg()
			} else {
				reg()
				c.TextMid(spR, "\u25b2", 8, c.Th.TextDim, ui.AlignCenter)
			}
			if info, reg := a.area(fmt.Sprintf("spRectDown%d", i)).Update(c.Gtx, image.Rect(fr.Max.X-16, fr.Min.Y, fr.Max.X, fr.Max.Y), pointer.CursorPointer); info.Clicked {
				*rv.val--
				a.markGaniDirty(a.docs[a.active])
				reg()
			} else {
				reg()
				c.TextMid(image.Rect(fr.Max.X-16, fr.Min.Y, fr.Max.X, fr.Max.Y), "\u25bc", 8, c.Th.TextDim, ui.AlignCenter)
			}
		}

		ceY := edit.Min.Y + 991 - eoff
		c.Text(image.Rect(edit.Min.X+8, ceY, edit.Min.X+251, ceY+18), "Color Enabled:", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		ce := image.Rect(edit.Min.X+100, ceY+1, edit.Min.X+116, ceY+17)
		ui.Fill(c.Ops(), ce, c.Th.InputBg)
		ui.Stroke(c.Ops(), ce, 1, c.Th.BorderLight)
		if sp.ColorEffect != nil {
			ui.CheckMark(c.Ops(), ce, iconWhite)
		}
		if info, reg := a.area("spColorOn").Update(c.Gtx, image.Rect(edit.Min.X+8, ceY, edit.Min.X+251, ceY+18), pointer.CursorPointer); info.Clicked {
			a.ganiSnapshot(an, gv)
			if sp.ColorEffect != nil {
				sp.ColorEffect = nil
			} else {
				sp.ColorEffect = &[4]float64{1, 1, 1, 1}
			}
			a.markGaniDirty(a.docs[a.active])
			reg()
		} else {
			reg()
		}

		colY := edit.Min.Y + 1015 - eoff
		c.Text(image.Rect(edit.Min.X+8, colY, edit.Min.X+251, colY+44), "Color:", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		swatch := image.Rect(edit.Min.X+51, colY, edit.Min.X+251, colY+32)
		ui.MarkRect("gani.spriteColor", swatch)
		ui.Fill(c.Ops(), swatch, c.Th.InputBg)
		ui.Stroke(c.Ops(), swatch, 1, c.Th.BorderLight)
		if sp.ColorEffect != nil {
			ui.Fill(c.Ops(), swatch.Inset(1), color.NRGBA{R: uint8(sp.ColorEffect[0] * 255), G: uint8(sp.ColorEffect[1] * 255), B: uint8(sp.ColorEffect[2] * 255), A: 255})
		}
		if sp.ColorEffect != nil {
			rgbaLabels := []string{"R:", "G:", "B:", "A:"}
			rgbaLabelY := []int{1072, 1113, 1151, 1189}
			rgbaInputY := []int{1065, 1103, 1141, 1179}
			for i := 0; i < 4; i++ {
				ly := edit.Min.Y + rgbaLabelY[i] - eoff
				y := edit.Min.Y + rgbaInputY[i] - eoff
				c.Text(image.Rect(edit.Min.X+8, ly, edit.Min.X+19, ly+18), rgbaLabels[i], c.Metrics.SmallSize, c.Th.TextDim, ui.AlignStart)
				fr := image.Rect(edit.Min.X+27, y, edit.Min.X+251, y+22)
				ui.MarkRect(fmt.Sprintf("gani.spriteColor:%d", i), fr)
				ui.Fill(c.Ops(), fr, c.Th.InputBg)
				ui.Stroke(c.Ops(), fr, 1, c.Th.Border)
				val := int(sp.ColorEffect[i] * 255)
				want := strconv.Itoa(val)
				st := ip(fmt.Sprintf("spColor%d", i))
				syncInput(c, st, want)
				txt, _ := c.Input(st, image.Rect(fr.Min.X+2, fr.Min.Y, fr.Max.X-2, fr.Max.Y), want, "")
				if v, err := strconv.Atoi(strings.TrimSpace(txt)); err == nil && v != val {
					sp.ColorEffect[i] = float64(clamp(v, 0, 255)) / 255
					a.markGaniDirty(a.docs[a.active])
				}
			}
		}
		// Sprite stepper and picker grid.
		ay := edit.Min.Y + 1223 - eoff
		stepSprite := func(d int) {
			if len(an.Order) == 0 {
				return
			}
			idx := 0
			for i, id := range an.Order {
				if id == gv.selected {
					idx = i
				}
			}
			gv.selected = an.Order[clamp(idx+d, 0, len(an.Order)-1)]
			gv.pieceSel = -1
			gv.pieceSelSet = map[int]bool{}
			gv.scrollToSel = true
			gv.inputs = map[string]*ui.InputState{}
		}
		backR := image.Rect(edit.Min.X+92, ay, edit.Min.X+124, ay+32)
		fwdR := image.Rect(edit.Min.X+132, ay, edit.Min.X+164, ay+32)
		ui.MarkRect("ganiSpritePrev", backR)
		ui.MarkRect("ganiSpriteNext", fwdR)
		if c.Button(a.bs("ganiAttachBack"), backR, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("arrow-left", iconWhite), IconSize: 14, Tooltip: "Previous sprite"}) {
			stepSprite(-1)
		}
		if c.Button(a.bs("ganiAttachForward"), fwdR, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("arrow-right", iconWhite), IconSize: 14, Tooltip: "Next sprite"}) {
			stepSprite(1)
		}
		capY := edit.Min.Y + 1287 - eoff
		ui.MarkRect("ganiAttachCaption", image.Rect(edit.Min.X, capY, edit.Min.X+259, capY+16))
		c.Text(image.Rect(edit.Min.X, capY, edit.Min.X+259, capY+17), "ATTACHSPRITE/ATTACHSPRITE2", 11, c.Th.TextDim, ui.AlignCenter)
		grid := image.Rect(edit.Min.X, edit.Min.Y+1307-eoff, edit.Min.X+259, edit.Min.Y+1507-eoff)
		ui.MarkRect("ganiSpritePicker", grid)
		ui.Fill(c.Ops(), grid, color.NRGBA{R: 0x2b, G: 0x2b, B: 0x2b, A: 0xff})
		rows := (len(an.Order) + 2) / 3
		maxPick := rows*109 - grid.Dy()
		if maxPick < 0 {
			maxPick = 0
		}
		if pinfo, preg := a.area("ganiSpritePickerScroll").Update(c.Gtx, grid, pointer.CursorDefault); true {
			if pinfo.Scroll.Y != 0 {
				gv.spritePickScroll.Offset += pinfo.Scroll.Y
			}
			preg()
		}
		gv.spritePickScroll.Clamp(maxPick)
		ui.WithClip(c.Ops(), grid, func() {
			for i, id := range an.Order {
				sp2 := an.Sprites[id]
				if sp2 == nil {
					continue
				}
				cr := image.Rect(grid.Min.X+4+(i%3)*85, grid.Min.Y+(i/3)*109-gv.spritePickScroll.Offset, grid.Min.X+4+(i%3)*85+81, grid.Min.Y+(i/3)*109-gv.spritePickScroll.Offset+105)
				if !cr.Overlaps(grid) {
					continue
				}
				ui.MarkRect(fmt.Sprintf("gani.spritePick:%d", id), cr)
				ui.Fill(c.Ops(), cr, color.NRGBA{R: 0x35, G: 0x35, B: 0x35, A: 0xff})
				if id == gv.selected {
					ui.Stroke(c.Ops(), cr, 2, color.NRGBA{R: 0x00, G: 0xff, B: 0x00, A: 0xff})
				} else {
					ui.Stroke(c.Ops(), cr, 1, color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff})
				}
				if img := an.ImageFor(sp2); img != nil {
					src := image.Rect(sp2.Left, sp2.Top, sp2.Left+sp2.Width, sp2.Top+sp2.Height)
					canvasR := image.Rect(cr.Min.X+9, cr.Min.Y+9, cr.Min.X+73, cr.Min.Y+73)
					scale := 1.0
					if sp2.Width > 64 || sp2.Height > 64 {
						scale = math.Min(64/float64(max(1, sp2.Width)), 64/float64(max(1, sp2.Height)))
					}
					w, h := max(1, int(math.Round(float64(sp2.Width)*scale))), max(1, int(math.Round(float64(sp2.Height)*scale)))
					dr := image.Rect(canvasR.Min.X+(canvasR.Dx()-w)/2, canvasR.Min.Y+(canvasR.Dy()-h)/2, canvasR.Min.X+(canvasR.Dx()-w)/2+w, canvasR.Min.Y+(canvasR.Dy()-h)/2+h)
					ui.DrawSubImage(c.Ops(), img, src, dr, true)
				}
				c.TextMid(image.Rect(cr.Min.X, cr.Min.Y+80, cr.Max.X, cr.Min.Y+98), strconv.Itoa(id), 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}, ui.AlignCenter)
				if pi, pr := a.area(fmt.Sprintf("ganiPickCard:%d", id)).Update(c.Gtx, cr, pointer.CursorPointer); pi.Clicked {
					gv.selected = id
					gv.pieceSel = -1
					gv.pieceSelSet = map[int]bool{}
					gv.inputs = map[string]*ui.InputState{}
					pr()
				} else {
					pr()
				}
			}
		})
		ay = edit.Min.Y + 1515 - eoff
		c.Text(image.Rect(edit.Min.X+8, ay, edit.Min.X+251, ay+18), "Attachments:", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		ay += 22
		aid, _ := c.Input(ip("attachID"), image.Rect(edit.Min.X+8, ay, edit.Min.X+88, ay+24), "", "Sprite ID")
		if c.Button(a.bs("ganiAddAttach"), image.Rect(edit.Min.X+94, ay, edit.Min.X+174, ay+24), "Attach", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 2}) {
			idx, err := strconv.Atoi(strings.TrimSpace(aid))
			if err == nil && an.Sprites[idx] != nil && idx != sp.Index {
				a.ganiSnapshot(an, gv)
				sp.Attached = append(sp.Attached, gani.Attach{Index: idx})
				a.markGaniDirty(a.docs[a.active])
			}
		}
		ay += 30
		for i := 0; i < len(sp.Attached); i++ {
			at := &sp.Attached[i]
			if ay > edit.Max.Y-2 {
				ay += 24
				continue
			}
			rowR := image.Rect(edit.Min.X+8, ay, edit.Min.X+60, ay+20)
			if info, reg := a.area(fmt.Sprintf("ganiAttachRow%d", i)).Update(c.Gtx, rowR, pointer.CursorPointer); info.Clicked {
				gv.spriteAttachSel = i
			} else {
				reg()
			}
			c.Text(rowR, "-> "+strconv.Itoa(at.Index), c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
			c.Text(image.Rect(edit.Min.X+62, ay, edit.Min.X+74, ay+20), "X", c.Metrics.SmallSize, c.Th.TextDim, ui.AlignStart)
			axInput := ip(fmt.Sprintf("atx%d", i))
			axR := image.Rect(edit.Min.X+74, ay, edit.Min.X+114, ay+20)
			ui.MarkRect(fmt.Sprintf("atx%d", i), axR)
			if v, _ := c.Input(axInput, axR, "", ""); c.Gtx.Focused(&axInput.Editor) {
				if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n != at.Offset.X {
					at.Offset.X = n
					a.markGaniDirty(a.docs[a.active])
				}
			}
			c.Text(image.Rect(edit.Min.X+116, ay, edit.Min.X+128, ay+20), "Y", c.Metrics.SmallSize, c.Th.TextDim, ui.AlignStart)
			ayInput := ip(fmt.Sprintf("aty%d", i))
			if v, _ := c.Input(ayInput, image.Rect(edit.Min.X+128, ay, edit.Min.X+168, ay+20), "", ""); c.Gtx.Focused(&ayInput.Editor) {
				if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n != at.Offset.Y {
					at.Offset.Y = n
					a.markGaniDirty(a.docs[a.active])
				}
			}
			if c.Button(a.bs(fmt.Sprintf("ganiDelAttach%d", i)), image.Rect(edit.Max.X-30, ay, edit.Max.X-8, ay+20), "x", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 1}) {
				a.ganiSnapshot(an, gv)
				sp.Attached = append(sp.Attached[:i], sp.Attached[i+1:]...)
				a.markGaniDirty(a.docs[a.active])
				break
			}
			ay += 24
		}
		ay += 8
		if c.Button(a.bs("ganiAddPiece"), image.Rect(edit.Min.X+8, ay, edit.Min.X+120, ay+24), "Add to Frame", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 2}) {
			if gv.selected >= 0 && an.Sprites[gv.selected] != nil && gv.frame >= 0 && gv.frame < len(an.Frames) && gv.dir >= 0 && gv.dir <= 3 {
				a.ganiSnapshot(an, gv)
				pieces := an.Frames[gv.frame].Dirs[gv.dir]
				pieces = append(pieces, gani.Piece{SpriteIndex: gv.selected})
				an.Frames[gv.frame].Dirs[gv.dir] = pieces
				gv.pieceSel = len(pieces) - 1
				a.markGaniDirty(a.docs[a.active])
			}
		}
		if c.Button(a.bs("ganiDelPiece"), image.Rect(edit.Min.X+126, ay, edit.Min.X+238, ay+24), "Remove Piece", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 2}) {
			if gv.frame >= 0 && gv.frame < len(an.Frames) && gv.dir >= 0 && gv.dir <= 3 {
				pieces := an.Frames[gv.frame].Dirs[gv.dir]
				if gv.pieceSel >= 0 && gv.pieceSel < len(pieces) {
					a.ganiSnapshot(an, gv)
					pieces = append(pieces[:gv.pieceSel], pieces[gv.pieceSel+1:]...)
					an.Frames[gv.frame].Dirs[gv.dir] = pieces
					gv.pieceSel = clamp(gv.pieceSel, 0, max(0, len(pieces)-1))
					a.markGaniDirty(a.docs[a.active])
				}
			}
		}
		ay += 30
		preview := image.Rect(edit.Min.X+8, ay, edit.Min.X+148, ay+118)
		if h := preview.Max.Y + 8 + eoff - edit.Min.Y; h != gv.spriteEditH {
			gv.spriteEditH = h
			c.Gtx.Execute(op.InvalidateCmd{})
		}
		if preview.Min.Y < edit.Max.Y && an.Sprites[gv.selected] != nil {
			ui.Checkerboard(c.Ops(), preview, color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 255}, color.NRGBA{R: 0x4a, G: 0x4a, B: 0x4a, A: 255}, 8)
			ui.Stroke(c.Ops(), preview, 1, c.Th.Border)
			var f gani.Frame
			for d := 0; d < 4; d++ {
				f.Dirs[d] = []gani.Piece{{SpriteIndex: gv.selected}}
			}
			tmp := &gani.Animation{Sprites: an.Sprites, Defaults: an.Defaults, Frames: []gani.Frame{f}}
			bb := gani.FrameBounds(tmp, 0, 2)
			for _, at := range sp.Attached {
				if child := an.Sprites[at.Index]; child != nil {
					r := image.Rect(at.Offset.X, at.Offset.Y, at.Offset.X+child.Width, at.Offset.Y+child.Height)
					if bb.Empty() {
						bb = r
					} else {
						bb = bb.Union(r)
					}
				}
			}
			if img := gani.RenderImage(tmp, 0, 2, 1); img != nil && !img.Bounds().Empty() {
				area := image.Rect(preview.Min.X+6, preview.Min.Y+6, preview.Max.X-6, preview.Max.Y-22)
				if !area.Empty() {
					scale := math.Min(float64(area.Dx())/float64(img.Bounds().Dx()), float64(area.Dy())/float64(img.Bounds().Dy()))
					w := max(1, int(float64(img.Bounds().Dx())*scale))
					h := max(1, int(float64(img.Bounds().Dy())*scale))
					dst := image.Rect(area.Min.X+(area.Dx()-w)/2, area.Min.Y+(area.Dy()-h)/2, area.Min.X+(area.Dx()-w)/2+w, area.Min.Y+(area.Dy()-h)/2+h)
					ui.DrawImage(c.Ops(), img, dst, true)
					gv.spritePreview = dst
					sx := float64(dst.Dx()) / float64(max(1, img.Bounds().Dx()))
					sy := float64(dst.Dy()) / float64(max(1, img.Bounds().Dy()))
					if gv.spriteAttachSel >= 0 && gv.spriteAttachSel < len(sp.Attached) {
						at := sp.Attached[gv.spriteAttachSel]
						if child := an.Sprites[at.Index]; child != nil {
							r := image.Rect(
								dst.Min.X+int(float64(at.Offset.X-bb.Min.X)*sx),
								dst.Min.Y+int(float64(at.Offset.Y-bb.Min.Y)*sy),
								dst.Min.X+int(float64(at.Offset.X+child.Width-bb.Min.X)*sx),
								dst.Min.Y+int(float64(at.Offset.Y+child.Height-bb.Min.Y)*sy))
							ui.Stroke(c.Ops(), r, 2, color.NRGBA{R: 0x00, G: 0xff, B: 0x00, A: 0xff})
						}
					}
					info, reg := a.area("ganiSpritePreview").Update(c.Gtx, dst, pointer.CursorPointer)
					reg()
					if sx <= 0 || sy <= 0 {
						sx, sy = 1, 1
					}
					wx := bb.Min.X + int(float64(info.Position.X)/sx)
					wy := bb.Min.Y + int(float64(info.Position.Y)/sy)
					hitAttach := func(x, y int) int {
						for i, at := range sp.Attached {
							if child := an.Sprites[at.Index]; child != nil && image.Pt(x, y).In(image.Rect(at.Offset.X, at.Offset.Y, at.Offset.X+child.Width, at.Offset.Y+child.Height)) {
								return i
							}
						}
						return -1
					}
					if info.Started {
						gv.spriteAttachSel = hitAttach(wx, wy)
						gv.attachDrag = gv.spriteAttachSel >= 0
						if gv.attachDrag {
							a.ganiSnapshot(an, gv)
							gv.attachDragIdx = gv.spriteAttachSel
							gv.attachDragStart = image.Pt(wx, wy)
							gv.attachStartX = sp.Attached[gv.attachDragIdx].Offset.X
							gv.attachStartY = sp.Attached[gv.attachDragIdx].Offset.Y
						}
					}
					if info.Dragging && gv.attachDrag && gv.attachDragIdx >= 0 && gv.attachDragIdx < len(sp.Attached) {
						at := &sp.Attached[gv.attachDragIdx]
						at.Offset.X = gv.attachStartX + wx - gv.attachDragStart.X
						at.Offset.Y = gv.attachStartY + wy - gv.attachDragStart.Y
						ip(fmt.Sprintf("atx%d", gv.attachDragIdx)).SetText(strconv.Itoa(at.Offset.X))
						ip(fmt.Sprintf("aty%d", gv.attachDragIdx)).SetText(strconv.Itoa(at.Offset.Y))
						a.markGaniDirty(a.docs[a.active])
					}
					if info.Released {
						gv.attachDrag = false
					}
				}
			}
			c.Text(image.Rect(preview.Min.X+4, preview.Max.Y-18, preview.Max.X-4, preview.Max.Y-2), "Sprite Preview", 9, c.Th.TextDim, ui.AlignCenter)
		}
	})
	a.scrollBar(c, "ganiSpriteEditBar", edit, &gv.spriteEditScroll.Offset, gv.spriteEditH)
}

func (a *App) markGaniDirty(d *Doc) {
	a.ganiRevision++
	if d != nil {
		d.GaniDirty = true
		d.Title = "*" + strings.TrimPrefix(d.Title, "*")
	}
}

func spriteTypeName(sp *gani.Sprite) string {
	if sp.Type == "CUSTOM" {
		return "CUSTOM"
	}
	return sp.Type
}

var spriteTypes = []string{"CUSTOM", "SPRITES", "BODY", "HEAD", "SWORD", "SHIELD", "HORSE", "PICS", "ATTR1", "ATTR2", "ATTR3", "PARAM1"}

func cycleSpriteType(sp *gani.Sprite) {
	cur := spriteTypeName(sp)
	idx := 0
	for i, t := range spriteTypes {
		if t == cur {
			idx = i
			break
		}
	}
	idx = (idx + 1) % len(spriteTypes)
	t := spriteTypes[idx]
	if t == "CUSTOM" {
		sp.Type = "CUSTOM"
		if sp.CustomImage == "" {
			sp.CustomImage = "sprites.png"
		}
	} else {
		sp.Type = t
	}
}

func ellipsis(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "\u2026"
}

func (a *App) ganiSpriteAction(an *gani.Animation, gv *ganiView, id string) {
	switch id {
	case "gsAdd":
		a.ganiSpriteDialogOpen(an, gv, false)
	case "gsDelete":
		if gv.selected < 0 {
			return
		}
		a.ganiSnapshot(an, gv)
		delete(an.Sprites, gv.selected)
		out := an.Order[:0]
		for _, v := range an.Order {
			if v != gv.selected {
				out = append(out, v)
			}
		}
		an.Order = out
		gv.selected = firstSprite(an)
		gv.inputs = map[string]*ui.InputState{}
		a.markGaniDirty(a.docs[a.active])
	case "gsCopy":
		if sp := an.Sprites[gv.selected]; sp != nil {
			a.ganiClipboard = sp
		}
	case "gsPaste":
		if a.ganiClipboard == nil {
			return
		}
		a.ganiSnapshot(an, gv)
		idx := 0
		for _, v := range an.Order {
			if v >= idx {
				idx = v + 1
			}
		}
		sp := *a.ganiClipboard
		sp.Index = idx
		an.Sprites[idx] = &sp
		an.Order = append(an.Order, idx)
		gv.selected = idx
		gv.scrollToSel = true
		gv.inputs = map[string]*ui.InputState{}
		a.markGaniDirty(a.docs[a.active])
	case "gsEdit":
		if an.Sprites[gv.selected] != nil {
			a.ganiSpriteDialogOpen(an, gv, true)
		}
	case "gsImport":
		a.showGaniImport = true
		a.ganiImportScroll.Offset = 0
	case "gsBrowse":
		a.showGaniImages = true
		a.ganiImageScroll.Offset = 0
	}
}

func (a *App) ganiSnapshot(an *gani.Animation, gv *ganiView) {
	a.ganiRevision++
	gv.undo = append(gv.undo, an.Clone())
	gv.undoDesc = append(gv.undoDesc, "Edit")
	if len(gv.undo) > 100 {
		gv.undo = gv.undo[len(gv.undo)-100:]
		if len(gv.undoDesc) > 100 {
			gv.undoDesc = gv.undoDesc[len(gv.undoDesc)-100:]
		}
	}
	gv.redo = nil
}

func (a *App) drawGaniCanvas(c *ui.Context, r image.Rectangle, an *gani.Animation, gv *ganiView) {
	outer := r
	content := image.Rect(r.Min.X, r.Min.Y+1, r.Max.X, r.Max.Y+1)
	ui.MarkRect("gani.canvas", content)
	ui.Fill(c.Ops(), image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff})
	ui.Fill(c.Ops(), content, c.Th.CanvasVoid)
	defer clip.Rect(content).Push(c.Ops()).Pop()
	r = content
	gv.canvasRect = content
	frames := func(x, y, dir int) {
		ghost := func(frame int) {
			if gv.onion && frame >= 0 && frame < len(an.Frames) {
				ui.WithOpacity(c.Ops(), 0.3, func() { renderGaniZoomed(c, x, y, an, frame, dir, gv.zoom) })
			}
		}
		ghost(gv.frame - 1)
		renderGaniZoomed(c, x, y, an, gv.frame, dir, gv.zoom)
		ghost(gv.frame + 1)
	}
	if an.Movie {
		a.drawGaniGuides(c, image.Pt(r.Min.X+r.Dx()/2+gv.panX, r.Min.Y+r.Dy()/2+gv.panY), r, gv)
		a.renderMovie(c, r, an, gv)
		gv.split = false
	} else if gv.split && !an.SingleDir {
		halfW := r.Dx() / 2
		halfH := r.Dy() / 2
		for d := 0; d < 4; d++ {
			q := image.Rect(r.Min.X+(d%2)*halfW, r.Min.Y+(d/2)*halfH, r.Min.X+(d%2+1)*halfW, r.Min.Y+(d/2+1)*halfH)
			ui.WithClip(c.Ops(), q, func() {
				origin := image.Pt(q.Min.X+q.Dx()/2+gv.panX, q.Min.Y+q.Dy()/2+gv.panY)
				a.drawGaniGuides(c, origin, q, gv)
				if d == gv.dir {
					drawGaniDragIndicator(c, origin, an, gv)
				}
				frames(origin.X, origin.Y, d)
				c.Text(image.Rect(q.Min.X, q.Min.Y+8, q.Max.X-8, q.Min.Y+26), dirName(d), 14, iconWhite, ui.AlignEnd)
			})
		}
		divider := c.Th.Divider
		ui.Fill(c.Ops(), image.Rect(r.Min.X+halfW-1, r.Min.Y, r.Min.X+halfW+1, r.Max.Y), divider)
		ui.Fill(c.Ops(), image.Rect(r.Min.X, r.Min.Y+halfH-1, r.Max.X, r.Min.Y+halfH+1), divider)
	} else {
		cx := r.Min.X + r.Dx()/2 + gv.panX
		cy := r.Min.Y + r.Dy()/2 + gv.panY
		a.drawGaniGuides(c, image.Pt(cx, cy), r, gv)
		drawGaniDragIndicator(c, image.Pt(cx, cy), an, gv)
		frames(cx, cy, ganiEffectiveDir(an, gv.dir))
		if gv.frame >= 0 && gv.frame < len(an.Frames) {
			for _, snd := range an.Frames[gv.frame].Sounds {
				sx := cx + ganiScaled(int(snd.XOffset), gv.zoom)
				sy := cy + ganiScaled(int(snd.YOffset), gv.zoom)
				if ic := a.icon("volume-high", color.NRGBA{R: 0xff, G: 0xcc, A: 0xff}); ic != nil {
					ui.DrawImage(c.Ops(), ic, image.Rect(sx-8, sy-8, sx+8, sy+8), true)
				} else {
					c.TextMid(image.Rect(sx-8, sy-8, sx+8, sy+8), "\u266a", 12, iconWhite, ui.AlignCenter)
				}
			}
		}
		if gv.insertSprite >= 0 && gv.insertHover {
			if sp := an.Sprites[gv.insertSprite]; sp != nil {
				if img := an.ImageFor(sp); img != nil {
					src := image.Rect(sp.Left, sp.Top, sp.Left+sp.Width, sp.Height+sp.Top)
					zoom, sx, sy := ganiSpriteScale(sp)
					w := max(1, int(math.Round(float64(sp.Width)*zoom*sx*gv.zoom)))
					h := max(1, int(math.Round(float64(sp.Height)*zoom*sy*gv.zoom)))
					dr := image.Rect(gv.insertX-w/2, gv.insertY-h/2, gv.insertX-w/2+w, gv.insertY-h/2+h)
					ui.DrawSubImage(c.Ops(), img, src, dr, true)
					green := color.NRGBA{R: 0x00, G: 0xff, B: 0x00, A: 0xff}
					ui.Stroke(c.Ops(), dr, 2, green)
					for _, p := range []image.Point{{dr.Min.X, dr.Min.Y}, {dr.Max.X, dr.Min.Y}, {dr.Min.X, dr.Max.Y}, {dr.Max.X, dr.Max.Y}} {
						fillRoundRect(c, image.Rect(p.X-3, p.Y-3, p.X+4, p.Y+4), 3, green)
					}
				}
			}
		}
	}
	if !an.Movie {
		a.ganiCanvasInteraction(c, r, an, gv)
	}
	// Overlay controls.
	ov := c.Gtx.Metric.Dp(unit.Dp(34))
	x, y := r.Min.X+10, r.Min.Y+4
	if c.Button(a.bs("gOnion"), image.Rect(x, y, x+ov, y+ov), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("layer-group", iconWhite), IconSize: 16, Active: gv.onion, ActiveFill: color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}, Tooltip: "Onion Skin"}) {
		gv.onion = !gv.onion
	}
	x += ov + 4
	if c.Button(a.bs("gCenter"), image.Rect(x, y, x+ov, y+ov), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("crosshairs", iconWhite), IconSize: 16, Tooltip: "Center View"}) {
		gv.zoom = 1
		gv.panX, gv.panY = 0, 0
	}
	x += ov + 4
	if c.Button(a.bs("gSplit"), image.Rect(x, y, x+ov, y+ov), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("border-all", iconWhite), IconSize: 16, Active: gv.split, ActiveFill: color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}, Tooltip: "Split View"}) {
		gv.split = !gv.split
	}
	x += ov + 4
	if c.Button(a.bs("gMirror"), image.Rect(x, y, x+ov, y+ov), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("magnet", iconWhite), IconSize: 16, Active: gv.mirror, ActiveFill: color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}, Tooltip: "Multi Select"}) {
		gv.mirror = !gv.mirror
	}
	x += ov + 4
	if c.Button(a.bs("gGrid"), image.Rect(x, y, x+ov, y+ov), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("grid", iconWhite), IconSize: 16, Active: gv.pixelGrid, ActiveFill: color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}, Tooltip: "Pixel Grid"}) {
		gv.pixelGrid = !gv.pixelGrid
	}
	// Zoom controls bottom-right.
	zr := image.Rect(outer.Max.X-118, outer.Max.Y-38, outer.Max.X-12, outer.Max.Y-8)
	ui.Fill(c.Ops(), zr, color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 240})
	ui.Stroke(c.Ops(), zr, 1, c.Th.Border)
	if c.Button(a.bs("gZoomOut"), image.Rect(zr.Min.X+2, zr.Min.Y+2, zr.Min.X+30, zr.Max.Y-2), "", ui.ButtonOptions{Kind: ui.ButtonFlat, Icon: a.icon("minus", iconWhite), IconSize: 12}) {
		gv.zoomStep(-1, image.Point{})
	}
	c.TextMid(image.Rect(zr.Min.X+32, zr.Min.Y, zr.Min.X+78, zr.Max.Y), fmt.Sprintf("%.1fx", gv.zoom), c.Metrics.SmallSize, c.Th.Text, ui.AlignCenter)
	if c.Button(a.bs("gZoomIn"), image.Rect(zr.Min.X+80, zr.Min.Y+2, zr.Max.X-2, zr.Max.Y-2), "", ui.ButtonOptions{Kind: ui.ButtonFlat, Icon: a.icon("plus", iconWhite), IconSize: 12}) {
		gv.zoomStep(1, image.Point{})
	}
}

func ganiSpriteScale(sp *gani.Sprite) (zoom, sx, sy float64) {
	zoom, sx, sy = 1, 1, 1
	if sp == nil {
		return
	}
	if sp.Zoom > 0 {
		zoom = sp.Zoom
	}
	if sp.XScale != 0 {
		sx = sp.XScale
	}
	if sp.YScale != 0 {
		sy = sp.YScale
	}
	return
}

// ganiPieceSize returns the on-screen size of a placed piece at the given
// canvas zoom, including the sprite's own zoom and scale factors.
func ganiPieceSize(an *gani.Animation, p *gani.Piece, z float64) (int, int) {
	sp := an.ResolvePiece(*p)
	if sp == nil {
		return 0, 0
	}
	zoom, sx, sy := ganiSpriteScale(sp)
	w := int(math.Round(float64(sp.Width) * zoom * sx * z))
	h := int(math.Round(float64(sp.Height) * zoom * sy * z))
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return w, h
}

// ganiPieceOpaqueAt mirrors the reference editor's alpha hit test. Rectangle
// overlap alone would pick an invisible topmost layer (shadows, transparent
// corners) and make the visible sprite appear immovable.
func ganiPieceOpaqueAt(an *gani.Animation, p *gani.Piece, pos, center image.Point, z float64) bool {
	sp := an.ResolvePiece(*p)
	return ganiSpriteOpaqueAt(an, sp, p.XOffset, p.YOffset, pos, center, z)
}

func ganiPieceGeometry(an *gani.Animation, p *gani.Piece, cx, cy int, z float64) ([4]image.Point, [3]image.Point, bool) {
	sp := an.ResolvePiece(*p)
	if sp == nil {
		return [4]image.Point{}, [3]image.Point{}, false
	}
	zoom, sx, sy := ganiSpriteScale(sp)
	halfW := float64(sp.Width) * zoom * sx * z / 2
	halfH := float64(sp.Height) * zoom * sy * z / 2
	center := f32.Pt(
		float32(cx)+float32(float64(p.XOffset)*z)+float32(float64(sp.Width)*zoom*z/2),
		float32(cy)+float32(float64(p.YOffset)*z)+float32(float64(sp.Height)*zoom*z/2))
	angle := float32(sp.Rotation * math.Pi / 180)
	cos, sin := float32(math.Cos(float64(angle))), float32(math.Sin(float64(angle)))
	pt := func(lx, ly float64) image.Point {
		x, y := float32(lx), float32(ly)
		return image.Pt(int(math.Round(float64(center.X+x*cos-y*sin))), int(math.Round(float64(center.Y+x*sin+y*cos))))
	}
	corners := [4]image.Point{pt(-halfW, -halfH), pt(halfW, -halfH), pt(halfW, halfH), pt(-halfW, halfH)}
	mid := func(a, b image.Point) image.Point { return image.Pt((a.X+b.X)/2, (a.Y+b.Y)/2) }
	handle := func(m image.Point) image.Point {
		dx, dy := float64(m.X)-float64(center.X), float64(m.Y)-float64(center.Y)
		l := math.Hypot(dx, dy)
		if l == 0 {
			return m
		}
		return image.Pt(int(math.Round(float64(m.X)+dx/l*14)), int(math.Round(float64(m.Y)+dy/l*14)))
	}
	rot := [3]image.Point{handle(mid(corners[0], corners[1])), handle(mid(corners[0], corners[3])), handle(mid(corners[1], corners[2]))}
	return corners, rot, true
}

func ganiSpriteOpaqueAt(an *gani.Animation, sp *gani.Sprite, ox, oy int, pos, center image.Point, z float64) bool {
	if sp == nil {
		return false
	}
	zoom, sx, sy := ganiSpriteScale(sp)
	baseW := max(1, int(math.Round(float64(sp.Width)*zoom*z)))
	baseH := max(1, int(math.Round(float64(sp.Height)*zoom*z)))
	w := max(1, int(math.Round(float64(sp.Width)*zoom*sx*z)))
	h := max(1, int(math.Round(float64(sp.Height)*zoom*sy*z)))
	left := center.X + ganiScaled(ox, z) + (baseW-w)/2
	top := center.Y + ganiScaled(oy, z) + (baseH-h)/2
	img := an.ImageFor(sp)
	sample := func(px, py int) bool {
		if img == nil {
			return true
		}
		if !image.Pt(px, py).In(img.Bounds()) {
			return false
		}
		col := color.NRGBAModel.Convert(img.At(px, py)).(color.NRGBA)
		return col.A > 10
	}
	if sp.Rotation == 0 {
		if pos.In(image.Rect(left, top, left+w, top+h)) {
			lx := (pos.X - left) * max(1, sp.Width) / max(1, w)
			ly := (pos.Y - top) * max(1, sp.Height) / max(1, h)
			if sample(sp.Left+lx, sp.Top+ly) {
				return true
			}
		}
	} else {
		cx := float64(left) + float64(w)/2
		cy := float64(top) + float64(h)/2
		dx, dy := float64(pos.X)-cx, float64(pos.Y)-cy
		ang := sp.Rotation * math.Pi / 180
		cos, sin := math.Cos(ang), math.Sin(ang)
		lx := dx*cos + dy*sin
		ly := -dx*sin + dy*cos
		if math.Abs(lx) <= float64(w)/2 && math.Abs(ly) <= float64(h)/2 {
			px := sp.Width/2 + int(lx/(zoom*sx*z))
			py := sp.Height/2 + int(ly/(zoom*sy*z))
			if sample(sp.Left+px, sp.Top+py) {
				return true
			}
		}
	}
	childPos := pos
	if sp.Rotation != 0 {
		pcx := float64(left) + float64(w)/2
		pcy := float64(top) + float64(h)/2
		dx, dy := float64(pos.X)-pcx, float64(pos.Y)-pcy
		ang := sp.Rotation * math.Pi / 180
		cos, sin := math.Cos(ang), math.Sin(ang)
		childPos = image.Pt(int(math.Round(pcx+dx*cos+dy*sin)), int(math.Round(pcy-dx*sin+dy*cos)))
	}
	for _, at := range sp.Attached {
		childOx := ox + int(float64(at.Offset.X)*sx)
		childOy := oy + int(float64(at.Offset.Y)*sy)
		if ganiSpriteOpaqueAt(an, an.Sprites[at.Index], childOx, childOy, childPos, center, z) {
			return true
		}
	}
	return false
}

// ganiInsertPiece places the armed sprite at an absolute canvas position.
func (a *App) ganiInsertPiece(an *gani.Animation, gv *ganiView, at image.Point) {
	if an == nil || gv == nil || gv.frame < 0 || gv.frame >= len(an.Frames) {
		return
	}
	sp := an.Sprites[gv.insertSprite]
	if sp == nil {
		return
	}
	cr := gv.canvasRect
	if cr.Empty() {
		return
	}
	center := gv.viewCenter(cr, an)
	cx, cy := center.X, center.Y
	dir := ganiEffectiveDir(an, gv.dir)
	zoom, sx, sy := ganiSpriteScale(sp)
	xoff := int(math.Round(float64(at.X-cx)/gv.zoom - float64(sp.Width)*zoom*sx/2))
	yoff := int(math.Round(float64(at.Y-cy)/gv.zoom - float64(sp.Height)*zoom*sy/2))
	a.ganiSnapshot(an, gv)
	pieces := append(an.Frames[gv.frame].Dirs[dir], gani.Piece{SpriteIndex: gv.insertSprite, SpriteName: strconv.Itoa(gv.insertSprite), XOffset: xoff, YOffset: yoff})
	an.Frames[gv.frame].Dirs[dir] = pieces
	gv.selected = gv.insertSprite
	gv.pieceSel = len(pieces) - 1
	gv.insertSprite = -1
	gv.insertFromList = false
	gv.insertHover = false
	gv.inputs = map[string]*ui.InputState{}
	a.markGaniDirty(a.docs[a.active])
}

func (a *App) ganiCanvasInteraction(c *ui.Context, r image.Rectangle, an *gani.Animation, gv *ganiView) {
	info, reg := a.area("ganiCanvas").Update(c.Gtx, r, pointer.CursorDefault)
	reg()
	if info.RightClick && gv.pieceDrag && gv.frame >= 0 && gv.frame < len(an.Frames) {
		pieces := an.Frames[gv.frame].Dirs[ganiEffectiveDir(an, gv.dir)]
		for i, start := range gv.pieceStartPos {
			if i >= 0 && i < len(pieces) {
				pieces[i].XOffset, pieces[i].YOffset = start.X, start.Y
			}
		}
		gv.pieceDrag, gv.pieceStartPos, gv.inputs = false, map[int]image.Point{}, map[string]*ui.InputState{}
		if n := len(gv.undo); n > 0 {
			gv.undo = gv.undo[:n-1]
			gv.undoDesc = gv.undoDesc[:min(n-1, len(gv.undoDesc))]
		}
		return
	}
	if info.PanStarted {
		gv.panning = true
		gv.panStart = info.Position
		gv.panBaseX, gv.panBaseY = gv.panX, gv.panY
	}
	if info.Panning && gv.panning {
		gv.panX = gv.panBaseX + info.Position.X - gv.panStart.X
		gv.panY = gv.panBaseY + info.Position.Y - gv.panStart.Y
		return
	}
	if info.PanReleased {
		gv.panning = false
	}
	if gv.frame < 0 || gv.frame >= len(an.Frames) {
		return
	}
	if gv.split && !an.SingleDir && (info.Started || info.Hover && gv.insertSprite >= 0) && r.Dx() > 1 && r.Dy() > 1 {
		gv.dir = min(1, info.Position.Y/(r.Dy()/2))*2 + min(1, info.Position.X/(r.Dx()/2))
	}
	dir := ganiEffectiveDir(an, gv.dir)
	pieces := an.Frames[gv.frame].Dirs[dir]
	z := gv.zoom
	center := gv.viewCenter(r, an)
	cx, cy := center.X, center.Y
	pieceRect := func(p *gani.Piece) image.Rectangle {
		sp := an.ResolvePiece(*p)
		w, h := ganiPieceSize(an, p, z)
		if sp == nil || w == 0 || h == 0 {
			return image.Rectangle{}
		}
		zoom, _, _ := ganiSpriteScale(sp)
		baseW := int(math.Round(float64(sp.Width) * zoom * z))
		baseH := int(math.Round(float64(sp.Height) * zoom * z))
		left := cx + ganiScaled(p.XOffset, z) + (baseW-w)/2
		top := cy + ganiScaled(p.YOffset, z) + (baseH-h)/2
		return image.Rect(left, top, left+w, top+h)
	}
	pieceGeometry := func(p *gani.Piece) ([4]image.Point, [3]image.Point, bool) {
		return ganiPieceGeometry(an, p, cx, cy, z)
	}
	if gv.pieceSelSet == nil {
		gv.pieceSelSet = map[int]bool{}
	}
	if gv.selFrame != gv.frame || gv.selDir != dir {
		gv.selFrame, gv.selDir = gv.frame, dir
		gv.pieceSelSet = map[int]bool{}
	}
	if gv.pieceSel >= 0 && gv.pieceSel < len(pieces) && !gv.pieceSelSet[gv.pieceSel] {
		gv.pieceSelSet = map[int]bool{gv.pieceSel: true}
	}
	selectInBox := func() {
		box := image.Rect(
			min(gv.boxStart.X, gv.boxEnd.X), min(gv.boxStart.Y, gv.boxEnd.Y),
			max(gv.boxStart.X, gv.boxEnd.X), max(gv.boxStart.Y, gv.boxEnd.Y))
		gv.pieceSelSet = map[int]bool{}
		primary := -1
		for i := range pieces {
			pr := pieceRect(&pieces[i])
			if pr.Empty() {
				continue
			}
			if image.Pt(pr.Min.X+pr.Dx()/2, pr.Min.Y+pr.Dy()/2).In(box) {
				gv.pieceSelSet[i] = true
				if primary < 0 {
					primary = i
				}
			}
		}
		gv.pieceSel = primary
		if primary >= 0 {
			gv.selected = pieces[primary].SpriteIndex
		}
		gv.inputs = map[string]*ui.InputState{}
	}
	handleHit := func(pos image.Point) (mode, handle int) {
		if gv.pieceSel < 0 || gv.pieceSel >= len(pieces) {
			return 0, 0
		}
		corners, rot, ok := pieceGeometry(&pieces[gv.pieceSel])
		if !ok {
			return 0, 0
		}
		near := func(p image.Point) bool {
			dx, dy := pos.X-p.X, pos.Y-p.Y
			return dx*dx+dy*dy <= 36
		}
		for i, p := range corners {
			if near(p) {
				return 1, i
			}
		}
		for i, p := range rot {
			if near(p) {
				return 2, i
			}
		}
		return 0, 0
	}
	if info.Scroll.Y != 0 {
		center := image.Pt(r.Dx()/2, r.Dy()/2)
		if gv.split && !an.SingleDir && r.Dx() > 1 && r.Dy() > 1 {
			center = image.Pt(info.Position.X/(r.Dx()/2)*(r.Dx()/2)+r.Dx()/4, info.Position.Y/(r.Dy()/2)*(r.Dy()/2)+r.Dy()/4)
		}
		gv.zoomStep(sign(info.Scroll.Y), info.Position.Sub(center))
		return
	}
	if info.Hover || info.Started || info.Dragging {
		pos := info.Position.Add(r.Min)
		gv.insertX, gv.insertY = pos.X, pos.Y
		gv.insertHover = info.Hover
	}
	if info.RightClick {
		gv.insertSprite = -1
		gv.insertFromList = false
		gv.insertHover = false
	}
	if gv.insertSprite >= 0 {
		if info.Started && !gv.insertFromList {
			a.ganiInsertPiece(an, gv, info.Position.Add(r.Min))
		}
		return
	}
	if info.Started {
		pos := info.Position.Add(r.Min)
		if mode, _ := handleHit(pos); mode != 0 && gv.pieceSel >= 0 && gv.pieceSel < len(pieces) {
			sp := an.ResolvePiece(pieces[gv.pieceSel])
			box := pieceRect(&pieces[gv.pieceSel])
			if sp != nil && !box.Empty() {
				a.ganiSnapshot(an, gv)
				_, sx, sy := ganiSpriteScale(sp)
				gv.transformMode = mode
				gv.transformPiece = gv.pieceSel
				gv.transformSprite = sp.Index
				gv.transformCenter = image.Pt(box.Min.X+box.Dx()/2, box.Min.Y+box.Dy()/2)
				gv.transformStart = pos
				gv.transformAngle = math.Atan2(float64(pos.Y-gv.transformCenter.Y), float64(pos.X-gv.transformCenter.X))
				gv.transformRot = sp.Rotation
				gv.transformXScale = sx
				gv.transformYScale = sy
				gv.pieceDrag = false
				gv.inputs = map[string]*ui.InputState{}
				return
			}
		}
		hit := -1
		for i := len(pieces) - 1; i >= 0; i-- {
			if ganiPieceOpaqueAt(an, &pieces[i], pos, image.Pt(cx, cy), z) {
				hit = i
				break
			}
		}
		if hit >= 0 {
			if info.Shift && gv.pieceSelSet[hit] {
				delete(gv.pieceSelSet, hit)
				if gv.pieceSel == hit {
					gv.pieceSel = -1
					for i := range gv.pieceSelSet {
						gv.pieceSel = i
						break
					}
				}
			} else {
				if !info.Shift && !gv.pieceSelSet[hit] {
					gv.pieceSelSet = map[int]bool{}
				}
				gv.pieceSelSet[hit] = true
				gv.pieceSel = hit
				gv.selected = pieces[hit].SpriteIndex
			}
			if gv.pieceSel >= 0 {
				a.ganiSnapshot(an, gv)
				gv.pieceDrag = true
				gv.pieceDragStart = pos
				gv.pieceStartPos = map[int]image.Point{}
				for i := range gv.pieceSelSet {
					if i >= 0 && i < len(pieces) {
						gv.pieceStartPos[i] = image.Pt(pieces[i].XOffset, pieces[i].YOffset)
					}
				}
				gv.boxSelecting = false
				gv.inputs = map[string]*ui.InputState{}
			} else {
				gv.pieceDrag = false
			}
		} else {
			if !info.Shift {
				gv.pieceSelSet = map[int]bool{}
				gv.pieceSel = -1
			}
			gv.pieceDrag = false
			gv.boxSelecting = true
			gv.boxStart = pos
			gv.boxEnd = pos
		}
	}
	if info.Dragging {
		pos := info.Position.Add(r.Min)
		if gv.transformMode != 0 {
			if sp := an.Sprites[gv.transformSprite]; sp != nil {
				if gv.transformMode == 2 {
					angle := math.Atan2(float64(pos.Y-gv.transformCenter.Y), float64(pos.X-gv.transformCenter.X))
					sp.Rotation = gv.transformRot + (angle-gv.transformAngle)*180/math.Pi
					for sp.Rotation < 0 {
						sp.Rotation += 360
					}
					for sp.Rotation >= 360 {
						sp.Rotation -= 360
					}
				} else {
					sd := math.Hypot(float64(gv.transformStart.X-gv.transformCenter.X), float64(gv.transformStart.Y-gv.transformCenter.Y))
					nd := math.Hypot(float64(pos.X-gv.transformCenter.X), float64(pos.Y-gv.transformCenter.Y))
					if sd > 0 {
						f := math.Max(0.05, math.Min(20, nd/sd))
						sp.XScale = gv.transformXScale * f
						sp.YScale = gv.transformYScale * f
					}
				}
				a.markGaniDirty(a.docs[a.active])
			}
		} else if gv.pieceDrag {
			dx := int(float64(pos.X-gv.pieceDragStart.X) / z)
			dy := int(float64(pos.Y-gv.pieceDragStart.Y) / z)
			for i := range gv.pieceSelSet {
				start, ok := gv.pieceStartPos[i]
				if !ok || i < 0 || i >= len(pieces) {
					continue
				}
				pieces[i].XOffset = start.X + dx
				pieces[i].YOffset = start.Y + dy
			}
			if gv.pieceSel >= 0 && gv.pieceSel < len(pieces) {
				pc := &pieces[gv.pieceSel]
				ganiInput(gv, "itemPosX", strconv.Itoa(pc.XOffset)).SetText(strconv.Itoa(pc.XOffset))
				ganiInput(gv, "itemPosY", strconv.Itoa(pc.YOffset)).SetText(strconv.Itoa(pc.YOffset))
			}
			a.markGaniDirty(a.docs[a.active])
		} else if gv.boxSelecting {
			gv.boxEnd = pos
			selectInBox()
		}
	}
	if info.Released {
		if gv.boxSelecting {
			gv.boxEnd = info.Position.Add(r.Min)
			if gv.boxEnd != gv.boxStart {
				selectInBox()
			}
			gv.boxSelecting = false
		}
		gv.pieceDrag = false
		gv.transformMode = 0
		gv.pieceStartPos = map[int]image.Point{}
	}
	if len(gv.pieceSelSet) > 0 {
		selCol := a.selBorderColor
		selCol.A = uint8(clamp(a.selBorderOpacity, 0, 100) * 255 / 100)
		selW := max(1, a.selBorderWidth)
		for i := range gv.pieceSelSet {
			if i < 0 || i >= len(pieces) {
				continue
			}
			corners, rot, ok := pieceGeometry(&pieces[i])
			if !ok {
				continue
			}
			strokePoly(c, corners[:], float32(selW), selCol)
			if i != gv.pieceSel {
				continue
			}
			dark := color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff}
			handle := func(p image.Point) {
				fillRoundRect(c, image.Rect(p.X-6, p.Y-6, p.X+6, p.Y+6), 6, dark)
				fillRoundRect(c, image.Rect(p.X-5, p.Y-5, p.X+5, p.Y+5), 5, selCol)
			}
			for _, p := range corners {
				handle(p)
			}
			for _, p := range rot {
				handle(p)
			}
		}
	}
	if gv.boxSelecting {
		box := image.Rect(
			min(gv.boxStart.X, gv.boxEnd.X), min(gv.boxStart.Y, gv.boxEnd.Y),
			max(gv.boxStart.X, gv.boxEnd.X), max(gv.boxStart.Y, gv.boxEnd.Y))
		green := color.NRGBA{R: 0x00, G: 0xff, B: 0x00, A: 0xff}
		ui.Fill(c.Ops(), box, color.NRGBA{R: 0x00, G: 0xff, B: 0x00, A: 0x22})
		for x := box.Min.X; x < box.Max.X; x += 10 {
			ui.Fill(c.Ops(), image.Rect(x, box.Min.Y, min(x+5, box.Max.X), box.Min.Y+1), green)
			ui.Fill(c.Ops(), image.Rect(x, box.Max.Y-1, min(x+5, box.Max.X), box.Max.Y), green)
		}
		for y := box.Min.Y; y < box.Max.Y; y += 10 {
			ui.Fill(c.Ops(), image.Rect(box.Min.X, y, box.Min.X+1, min(y+5, box.Max.Y)), green)
			ui.Fill(c.Ops(), image.Rect(box.Max.X-1, y, box.Max.X, min(y+5, box.Max.Y)), green)
		}
	}
}

func (a *App) drawGaniSettings(c *ui.Context, r image.Rectangle, an *gani.Animation, gv *ganiView) {
	if an.Movie {
		a.drawGaniMoviePanel(c, r, an, gv)
		return
	}
	ui.Fill(c.Ops(), r, c.Th.Panel)
	ui.Fill(c.Ops(), image.Rect(r.Min.X, r.Min.Y, r.Min.X+1, r.Max.Y), c.Th.Border)
	defer func() {
		if d := gv.settingsWheel.Update(c.Gtx, r); d.Y != 0 {
			gv.settingsScroll.Offset += d.Y
			gv.settingsScroll.Clamp(max(0, gv.settingsH-r.Dy()))
		}
	}()
	so := gv.settingsScroll.Offset
	sinfo, sreg := a.area("ganiSettingsScroll").Update(c.Gtx, r, pointer.CursorDefault)
	sreg()
	if sinfo.Scroll.Y != 0 {
		so += sinfo.Scroll.Y
	}
	a.ganiScrollDebug = sinfo.Scroll.Y
	if gv.settingsScroll.Offset = max(0, so); gv.settingsH > 0 {
		gv.settingsScroll.Clamp(max(0, gv.settingsH-r.Dy()))
	}
	so = gv.settingsScroll.Offset
	ui.WithClip(c.Ops(), r, func() {
		dirH := c.Gtx.Metric.Dp(unit.Dp(47))
		a.drawGaniDirection(c, image.Rect(r.Min.X, r.Min.Y-so, r.Max.X, r.Min.Y-so+dirH), gv)
		gx0 := r.Min.X + 9
		gx1 := r.Max.X - 18
		tableH := 0
		if gv.defaultsOpen {
			tableH = ganiDefaultsHead + len(ganiDefaultKeys)*movieRowHeight + 8
		}
		gr := image.Rect(gx0, r.Min.Y+55-so, gx1, r.Min.Y+55-so+373+tableH)
		ui.MarkRect("ganiAniGroup", gr)
		ui.Fill(c.Ops(), gr, c.Th.Panel)
		ui.Stroke(c.Ops(), gr, 1, c.Th.Border)
		c.Text(image.Rect(gr.Min.X+9, gr.Min.Y+9, gr.Max.X-8, gr.Min.Y+27), "Ani Settings", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		yy := gr.Min.Y + 35
		check := func(id, label string, v *bool) {
			box := image.Rect(gr.Min.X+9, yy+1, gr.Min.X+25, yy+17)
			row := image.Rect(gr.Min.X+9, yy, gr.Max.X-8, yy+18)
			ui.MarkRect(id, row)
			info, reg := a.area(id).Update(c.Gtx, row, pointer.CursorPointer)
			ui.Fill(c.Ops(), box, c.Th.PanelDark)
			ui.Stroke(c.Ops(), box, 1, c.Th.BorderHover)
			if *v {
				ui.CheckMark(c.Ops(), box, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
			}
			c.Text(image.Rect(box.Max.X+8, yy, gr.Max.X-8, yy+18), label, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
			reg()
			if info.Clicked {
				*v = !*v
				a.markGaniDirty(a.docs[a.active])
			}
			yy += 26
		}
		check("gSingle", "Single Dir", &an.SingleDir)
		check("gLoop", "Looped", &an.Loop)
		check("gCont", "Continuous", &an.Continuous)
		check("gAnti", "Antialias", &an.Antialias)
		check("gRot", "Rotate Projectile", &an.RotateProjectile)
		yy = gr.Min.Y + 165
		c.Text(image.Rect(gr.Min.X+9, yy, gr.Max.X-8, yy+18), "Layer:", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		yy += 26
		lr := image.Rect(gr.Min.X+9, yy, gr.Max.X-9, yy+30)
		if v, _ := c.Input(ganiInput(gv, "aniLayer", strconv.Itoa(an.Layer)), lr, "", ""); v != "" {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n != an.Layer {
				an.Layer = n
				an.HasLayer = true
				a.markGaniDirty(a.docs[a.active])
			}
		}
		up, upreg := a.area("ganiLayerUp").Update(c.Gtx, image.Rect(lr.Max.X-60, lr.Min.Y+4, lr.Max.X-44, lr.Max.Y-4), pointer.CursorPointer)
		c.TextMid(image.Rect(lr.Max.X-60, lr.Min.Y, lr.Max.X-44, lr.Max.Y), "\u25b2", 8, c.Th.Text, ui.AlignCenter)
		upreg()
		dn, dnreg := a.area("ganiLayerDown").Update(c.Gtx, image.Rect(lr.Max.X-26, lr.Min.Y+4, lr.Max.X-10, lr.Max.Y-4), pointer.CursorPointer)
		c.TextMid(image.Rect(lr.Max.X-26, lr.Min.Y, lr.Max.X-10, lr.Max.Y), "\u25bc", 8, c.Th.Text, ui.AlignCenter)
		dnreg()
		if up.Clicked {
			an.HasLayer = true
			an.Layer++
			a.markGaniDirty(a.docs[a.active])
		}
		if dn.Clicked && an.Layer > 0 {
			an.HasLayer = true
			an.Layer--
			a.markGaniDirty(a.docs[a.active])
		}
		yy = lr.Max.Y + 8
		c.Text(image.Rect(gr.Min.X+9, yy, gr.Max.X-8, yy+18), "Next Ani:", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		yy += 26
		nar := image.Rect(gr.Min.X+9, yy, gr.Max.X-9, yy+30)
		if v, _ := c.Input(ganiInput(gv, "nextAni", an.NextAni), nar, "", ""); strings.TrimSpace(v) != an.NextAni {
			an.NextAni = strings.TrimSpace(v)
			a.markGaniDirty(a.docs[a.active])
		}
		yy = nar.Max.Y + 8
		defR, arrow := image.Rect(gr.Min.X+9, yy, gr.Max.X-9, yy+33), "\u25b6"
		if gv.defaultsOpen {
			arrow = "\u25bc"
		}
		ui.MarkRect("ganiDefaultsButton", defR)
		if c.Button(a.bs("gDefaults"), defR, "Defaults "+arrow, ui.ButtonOptions{Kind: ui.ButtonToolbar}) {
			gv.defaultsOpen = !gv.defaultsOpen
			c.Gtx.Execute(op.InvalidateCmd{})
		}
		yy = defR.Max.Y + 8
		if tableH > 0 {
			a.drawGaniDefaults(c, r, image.Rect(defR.Min.X, yy, defR.Max.X, yy+tableH-8), an, gv)
			yy += tableH
		}
		ui.MarkRect("ganiScriptButton", image.Rect(gr.Min.X+9, yy, gr.Max.X-9, yy+30))
		if c.Button(a.bs("gScript"), image.Rect(gr.Min.X+9, yy, gr.Max.X-9, yy+30), "Edit Script", ui.ButtonOptions{Kind: ui.ButtonToolbar}) {
			a.openGaniScript(a.docs[a.active], an)
		}
		// History section, clipped by the panel exactly like the reference.
		hist := image.Rect(gx0, gr.Max.Y+16, gx1, gr.Max.Y+126)
		ui.MarkRect("ganiHistoryGroup", hist)
		ui.Fill(c.Ops(), hist, c.Th.Panel)
		ui.Stroke(c.Ops(), hist, 1, c.Th.Border)
		c.Text(image.Rect(hist.Min.X+9, hist.Min.Y+9, hist.Min.X+55, hist.Min.Y+27), "History", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		hbox := image.Rect(hist.Min.X+61, hist.Min.Y+10, hist.Min.X+77, hist.Min.Y+26)
		info, reg := a.area("gHistory").Update(c.Gtx, hbox, pointer.CursorPointer)
		ui.Fill(c.Ops(), hbox, c.Th.PanelDark)
		ui.Stroke(c.Ops(), hbox, 1, c.Th.BorderHover)
		if gv.historyLog {
			ui.CheckMark(c.Ops(), hbox, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
		}
		reg()
		if info.Clicked {
			gv.historyLog = !gv.historyLog
		}
		// Undo stack list.
		listY := hist.Min.Y + 35
		if gv.historyLog {
			shown := min(1, len(gv.undo))
			for i := 0; i < shown; i++ {
				idx := len(gv.undo) - 1 - i
				rr := image.Rect(hist.Min.X+9, listY+i*22, hist.Max.X-9, listY+i*22+22)
				ui.Fill(c.Ops(), rr, c.Th.PanelDark)
				c.Text(image.Rect(rr.Min.X+4, rr.Min.Y, rr.Max.X-4, rr.Max.Y), fmt.Sprintf("%d: %s", idx+1, gv.undoDesc[idx]), c.Metrics.SmallSize, c.Th.TextDim, ui.AlignStart)
			}
			listY += shown * 22
			if len(gv.undo) == 0 {
				c.Text(image.Rect(hist.Min.X+9, listY, hist.Max.X-9, listY+20), "(empty)", c.Metrics.SmallSize, c.Th.TextDim, ui.AlignStart)
				listY += 22
			}
		}
		by := hist.Min.Y + 71
		undoR := image.Rect(hist.Min.X+9, by, hist.Min.X+75, by+30)
		redoR := image.Rect(hist.Min.X+79, by, hist.Min.X+145, by+30)
		clearR := image.Rect(hist.Min.X+149, by, hist.Min.X+214, by+30)
		ui.MarkRect("ganiHistUndo", undoR)
		ui.MarkRect("ganiHistRedo", redoR)
		ui.MarkRect("ganiHistClear", clearR)
		if c.Button(a.bs("gHistUndo"), undoR, "Undo", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 1}) {
			a.ganiUndo(an, gv)
		}
		if c.Button(a.bs("gHistRedo"), redoR, "Redo", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 1}) {
			a.ganiRedo(an, gv)
		}
		if c.Button(a.bs("gHistClear"), clearR, "Clear", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 1}) {
			gv.undo, gv.redo, gv.undoDesc = nil, nil, nil
		}
		if h := a.drawGaniItemFrameSettings(c, r, an, gv, hist.Max.Y+16) + so - r.Min.Y; h != gv.settingsH {
			gv.settingsH = h
			c.Gtx.Execute(op.InvalidateCmd{})
		}
	})
	a.scrollBar(c, "ganiSettingsBar", r, &gv.settingsScroll.Offset, gv.settingsH)
}

const ganiDefaultsHead = 31

var ganiDefaultKeys = func() []string {
	keys := []string{"HEAD", "BODY", "SWORD", "SHIELD", "HORSE", "PICS", "SPRITES"}
	for _, prefix := range []string{"ATTR", "PARAM"} {
		for i := range 30 {
			keys = append(keys, prefix+strconv.Itoa(i+1))
		}
	}
	return keys
}()

// drawGaniDefaults paints the Head/Value table of default images under the Defaults button.
func (a *App) drawGaniDefaults(c *ui.Context, view, r image.Rectangle, an *gani.Animation, gv *ganiView) {
	ui.MarkRect("ganiDefaultsTable", r)
	split := r.Min.X + 96
	cell := func(box image.Rectangle, text string) {
		ui.Stroke(c.Ops(), box, 1, c.Th.Border)
		c.TextMid(image.Rect(box.Min.X+9, box.Min.Y, box.Max.X-4, box.Max.Y), text, 12, c.Th.Text, ui.AlignStart)
	}
	head := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+ganiDefaultsHead)
	ui.Fill(c.Ops(), head, c.Th.DialogTitle)
	cell(image.Rect(head.Min.X, head.Min.Y, split+1, head.Max.Y), "Head")
	cell(image.Rect(split, head.Min.Y, head.Max.X, head.Max.Y), "Value")
	for i, key := range ganiDefaultKeys {
		y := head.Max.Y + i*movieRowHeight
		if y+movieRowHeight < view.Min.Y || y > view.Max.Y {
			continue
		}
		cell(image.Rect(head.Min.X, y-1, split+1, y+movieRowHeight), key)
		value := image.Rect(split, y-1, head.Max.X, y+movieRowHeight)
		ui.Stroke(c.Ops(), value, 1, c.Th.Border)
		box := value.Inset(8)
		ui.MarkRect("ganiDefault:"+key, box)
		ui.Fill(c.Ops(), box, c.Th.PanelDark)
		st := ganiInput(gv, "default:"+key, an.Defaults[key])
		syncInput(c, st, an.Defaults[key])
		if v, _ := c.Input(st, box, an.Defaults[key], ""); v != an.Defaults[key] {
			setGaniDefault(an, key, v)
			if key == "SPRITES" {
				ensureShadowSprite(an)
			}
			a.markGaniDirty(a.docs[a.active])
		}
	}
}

func setGaniDefault(an *gani.Animation, key, value string) {
	_, known := an.Defaults[key]
	if value == "" {
		delete(an.Defaults, key)
		an.DefaultOrder = slices.DeleteFunc(an.DefaultOrder, func(s string) bool { return s == key })
		return
	}
	if an.Defaults == nil {
		an.Defaults = map[string]string{}
	}
	if an.Defaults[key] = value; !known {
		an.DefaultOrder = append(an.DefaultOrder, key)
	}
}

// ensureShadowSprite adds the shadow sprite once the SPRITES default names an image that exists.
func ensureShadowSprite(an *gani.Animation) {
	name, next := strings.ToLower(an.Defaults["SPRITES"]), 0
	for index, sp := range an.Sprites {
		if sp.Comment == "shadow" && sp.Type == "SPRITES" {
			return
		}
		next = max(next, index+1)
	}
	if name == "" || !slices.ContainsFunc([]string{"", "images/", "ganis/"}, func(dir string) bool { _, err := assets.Read(dir + name); return err == nil }) {
		return
	}
	if an.Sprites == nil {
		an.Sprites = map[int]*gani.Sprite{}
	}
	an.Sprites[next] = &gani.Sprite{Index: next, Type: "SPRITES", Width: 24, Height: 12, Comment: "shadow", XScale: 1, YScale: 1, Zoom: 1}
	an.Order = append(an.Order, next)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func strokePoly(c *ui.Context, pts []image.Point, width float32, col color.NRGBA) {
	if len(pts) < 2 {
		return
	}
	var path clip.Path
	path.Begin(c.Ops())
	path.MoveTo(f32.Pt(float32(pts[0].X), float32(pts[0].Y)))
	for _, pt := range pts[1:] {
		path.LineTo(f32.Pt(float32(pt.X), float32(pt.Y)))
	}
	path.Close()
	spec := path.End()
	defer clip.Stroke{Path: spec, Width: width}.Op().Push(c.Ops()).Pop()
	paint.ColorOp{Color: col}.Add(c.Ops())
	paint.PaintOp{}.Add(c.Ops())
}

// syncInput refreshes a text editor from external state while it is unfocused.
func syncInput(c *ui.Context, st *ui.InputState, text string) {
	if st == nil || c.Gtx.Focused(&st.Editor) || st.Editor.Text() == text {
		return
	}
	st.Editor.SetText(text)
}

func dashedBox(ops *op.Ops, r image.Rectangle, col color.NRGBA) {
	for x := r.Min.X; x < r.Max.X; x += 7 {
		x2 := min(x+4, r.Max.X)
		ui.Fill(ops, image.Rect(x, r.Min.Y, x2, r.Min.Y+1), col)
		ui.Fill(ops, image.Rect(x, r.Max.Y-1, x2, r.Max.Y), col)
	}
	for y := r.Min.Y; y < r.Max.Y; y += 7 {
		y2 := min(y+4, r.Max.Y)
		ui.Fill(ops, image.Rect(r.Min.X, y, r.Min.X+1, y2), col)
		ui.Fill(ops, image.Rect(r.Max.X-1, y, r.Max.X, y2), col)
	}
}

func (a *App) drawGaniTimeline(c *ui.Context, r image.Rectangle, an *gani.Animation, gv *ganiView) {
	movie := an.Movie
	count := len(an.Frames)
	duration := func(i int) int {
		if movie {
			return 50
		}
		if i >= 0 && i < len(an.Frames) {
			return an.Frames[i].Duration
		}
		return 50
	}
	if movie {
		count = max(1, an.FrameCount)
	}
	if count < 1 {
		count = 1
	}
	totalMs := count * 50
	if !movie {
		totalMs = 0
		for i := 0; i < count; i++ {
			totalMs += duration(i)
		}
	}
	u := float64(c.Gtx.Metric.Dp(unit.Dp(1)))
	ui.Fill(c.Ops(), r, color.NRGBA{R: 0x2b, G: 0x2b, B: 0x2b, A: 0xff})
	ui.Fill(c.Ops(), image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff})
	playH := c.Gtx.Metric.Dp(unit.Dp(51))
	play := image.Rect(r.Min.X, r.Max.Y-playH, r.Max.X, r.Max.Y)
	header := image.Rect(r.Min.X, r.Min.Y+9, r.Max.X-8, r.Min.Y+33)
	ui.MarkRect("gani.timelineHeader", header)
	measure := func(s string) int {
		return c.Fonts.Measure(c.Gtx, s, 12, "chevyray", 1<<20, ui.AlignStart).X
	}
	labelW := measure("Frames:") + 1
	x := header.Min.X + labelW + 8
	countText := fmt.Sprintf("%d/%d", gv.frame+1, count)
	countW := max(40, measure(countText))
	labelR := image.Rect(header.Min.X, header.Min.Y+3, header.Min.X+labelW, header.Min.Y+21)
	countR := image.Rect(x, header.Min.Y+3, x+countW, header.Min.Y+21)
	c.TextMid(labelR, "Frames:", 12, c.Th.Text, ui.AlignStart)
	c.TextMid(countR, countText, 12, c.Th.Text, ui.AlignStart)
	ui.MarkRect("gani.timeline.frames", labelR)
	ui.MarkRect("gani.timeline.count", countR)
	x += countW + 8
	durText := fmt.Sprintf("%d.%02ds", totalMs/1000, (totalMs%1000)/10)
	durW := measure(durText)
	sliderW := int(math.Round(float64(header.Dx()) * 0.91))
	slider := image.Rect(x, header.Min.Y+4, x+sliderW, header.Min.Y+12)
	ui.MarkRect("gani.timeline.slider", slider)
	if count > 1 {
		z := c.SliderTall(&gv.timelineSlider, slider, float64(gv.frame), 0, float64(count-1))
		gv.frame = clamp(int(math.Round(z)), 0, count-1)
	} else {
		ui.Fill(c.Ops(), slider, c.Th.SliderTrack)
	}
	// The reference leaves the total duration after the slider, where the
	// container clips it at the right edge.
	durR := image.Rect(slider.Max.X+8, header.Min.Y+3, slider.Max.X+8+durW+1, header.Min.Y+21)
	c.TextMid(durR, durText, 12, c.Th.Text, ui.AlignStart)
	ui.MarkRect("gani.timeline.duration", durR)

	// Canvas-style timeline view.
	view := image.Rect(r.Min.X, r.Min.Y+37, r.Max.X-8, play.Min.Y)
	ui.MarkRect("ganiTimelineStrip", view)
	ui.Fill(c.Ops(), view, color.NRGBA{R: 0x2b, G: 0x2b, B: 0x2b, A: 0xff})
	ui.Fill(c.Ops(), image.Rect(view.Min.X, view.Min.Y, view.Max.X, view.Min.Y+1), color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xff})
	ui.Fill(c.Ops(), image.Rect(view.Min.X, view.Min.Y, view.Min.X+1, view.Max.Y), color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xff})
	ui.Fill(c.Ops(), image.Rect(view.Min.X, view.Max.Y-1, view.Max.X, view.Max.Y), color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff})
	ui.Fill(c.Ops(), image.Rect(view.Max.X-1, view.Min.Y, view.Max.X, view.Max.Y), color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 0xff})
	inner := image.Rect(view.Min.X+1, view.Min.Y+1, view.Max.X-1, view.Max.Y-1)

	frameInfo, frameReg := a.area("ganiFrameStrip").Update(c.Gtx, inner, pointer.CursorPointer)
	frameReg()
	if frameInfo.Scroll.Y != 0 {
		factor := 0.87
		if frameInfo.Scroll.Y < 0 {
			factor = 1.15
		}
		gv.timelineZoom = math.Max(0.25, math.Min(5, gv.timelineZoom*factor))
		if frameInfo.Scroll.Y > 0 {
			gv.timelineScroll.Offset += 50
		} else {
			gv.timelineScroll.Offset -= 50
		}
		if gv.timelineScroll.Offset < 0 {
			gv.timelineScroll.Offset = 0
		}
	}
	zoom := gv.timelineZoom
	if zoom <= 0 {
		zoom = 1
	}
	pxPerMs := 1.5 * u * zoom
	minFrameW := 48.0 * u * zoom
	widths := make([]float64, count)
	totalW := 0.0
	for i := 0; i < count; i++ {
		widths[i] = math.Max(float64(duration(i))*pxPerMs, minFrameW)
		totalW += widths[i]
	}
	maxScrollX := int(math.Round(totalW + 2*u - float64(inner.Dx())))
	if maxScrollX < 0 {
		maxScrollX = 0
	}
	gv.timelineScroll.Clamp(maxScrollX)
	if gv.frame != gv.timelineFrame && count > 0 {
		start := 0.0
		for i := 0; i < gv.frame && i < count; i++ {
			start += widths[i]
		}
		end := start + widths[gv.frame]
		if start < float64(gv.timelineScroll.Offset) {
			gv.timelineScroll.Offset = int(math.Floor(start))
		} else if end > float64(gv.timelineScroll.Offset+inner.Dx()) {
			gv.timelineScroll.Offset = int(math.Ceil(end - float64(inner.Dx())))
		}
		gv.timelineScroll.Clamp(maxScrollX)
		gv.timelineFrame = gv.frame
	}
	baseX := float64(inner.Min.X) + 1*u - float64(gv.timelineScroll.Offset)
	cardY := inner.Min.Y + int(20*u)
	cardH := int(110 * u)
	if !a.timelinePreviews {
		cardH = int(34 * u)
	}
	radius := int(10 * u)

	stripPos := frameInfo.Position.Add(inner.Min)

	frameAt := func(px int) int {
		xx := float64(px) - baseX
		for i, w := range widths {
			if xx < 0 {
				return -1
			}
			if xx < w {
				return i
			}
			xx -= w
		}
		return -1
	}
	if frameInfo.Started {
		if i := frameAt(stripPos.X); i >= 0 {
			gv.frame = i
			gv.frameDrag = i
			gv.frameDragActive = false
			gv.frameDragX = stripPos.X
			if movie {
				gv.frameDrag = -1
			}
		} else {
			gv.frameDrag = -1
		}
	}
	if frameInfo.Dragging && gv.frameDrag >= 0 {
		gv.frameDragActive = true
		gv.frameDragX = stripPos.X
	}

	// Draw frame cards.
	ui.WithClip(c.Ops(), inner, func() {
		x := baseX
		for i := 0; i < count; i++ {
			w := widths[i]
			if x+w < float64(inner.Min.X) || x > float64(inner.Max.X) {
				x += w
				continue
			}
			cr := image.Rect(int(math.Round(x)), cardY, int(math.Round(x+w))-int(3*u), cardY+cardH)
			ui.MarkRect(fmt.Sprintf("ganiFrameCard:%d", i), cr)
			selected := i == gv.frame
			bg := c.Th.FrameBg
			if selected {
				bg = c.Th.FrameSelected
			}
			fillRoundRect(c, cr, radius, bg)
			clipR := image.Rect(cr.Min.X+2, cr.Min.Y+int(14*u), cr.Min.X+2+int(w)-int(4*u), cr.Min.Y+cardH-int(16*u))
			if previews := a.timelinePreviews; previews && movie {
				a.cachedMovieThumb(c, clipR, an, gv, i)
			} else if previews {
				img := gani.RenderImage(an, i, ganiEffectiveDir(an, gv.dir), 1)
				if b := img.Bounds(); !b.Empty() && b.Dx() > 1 && b.Dy() > 1 && !clipR.Empty() {
					scale := math.Min(float64(clipR.Dx()-int(4*u))/float64(b.Dx()), float64(clipR.Dy()-int(4*u))/float64(b.Dy()))
					if scale > 0.5*u {
						scale = 0.5 * u
					}
					dw := int(float64(b.Dx()) * scale)
					dh := int(float64(b.Dy()) * scale)
					if dw > 0 && dh > 0 {
						dr := image.Rect(clipR.Min.X+(clipR.Dx()-dw)/2, clipR.Min.Y+(clipR.Dy()-dh)/2, clipR.Min.X+(clipR.Dx()-dw)/2+dw, clipR.Min.Y+(clipR.Dy()-dh)/2+dh)
						ui.DrawImage(c.Ops(), img, dr, false)
					}
				}
			}
			c.TextFont(image.Rect(cr.Min.X, cardY, cr.Max.X, cardY+int(16*u)), strconv.Itoa(i), 12, "Arial", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, ui.AlignCenter)
			c.TextFont(image.Rect(cr.Min.X, cardY+cardH-int(19*u), cr.Max.X, cardY+cardH-int(5*u)), fmt.Sprintf("%d ms", duration(i)), 12, "Arial", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, ui.AlignCenter)
			x += w
		}

		if movie {
			keyColors := [6]color.NRGBA{
				{R: 0x44, G: 0x72, B: 0xc4, A: 0xff},
				{R: 0xc0, G: 0x50, B: 0x4d, A: 0xff},
				{R: 0x9b, G: 0xbb, B: 0x59, A: 0xff},
				{R: 0x80, G: 0x64, B: 0xa2, A: 0xff},
				{R: 0x4b, G: 0xac, B: 0xc6, A: 0xff},
				{R: 0xf7, G: 0x96, B: 0x46, A: 0xff},
			}
			for itemIndex := range an.MovieItems {
				for keyFrame := range an.MovieItems[itemIndex].Frames {
					if keyFrame < 0 || keyFrame >= count {
						continue
					}
					if kx := int(math.Round(baseX+float64(keyFrame)*widths[0])) + 3; kx+3 > inner.Min.X && kx < inner.Max.X {
						ui.Fill(c.Ops(), image.Rect(kx, cardY+2, kx+3, cardY+9), keyColors[itemIndex%len(keyColors)])
					}
				}
			}
		}

		// Ruler is painted over the top of the cards, as in the canvas build.
		ruler := image.Rect(inner.Min.X, inner.Min.Y, inner.Max.X, inner.Min.Y+int(20*u))
		ui.Fill(c.Ops(), ruler, c.Th.RulerBg)
		lastLabelRight := -1.0
		rx := baseX
		acc := 0
		labelWidths := map[int]float64{}
		drawTick := func(x float64, ms int) {
			xi := int(math.Round(x))
			if xi > inner.Max.X {
				return
			}
			digits := 1
			for s := ms / 1000; s >= 10; s /= 10 {
				digits++
			}
			width, measured := labelWidths[digits]
			if !measured {
				width = float64(c.Fonts.Measure(c.Gtx, fmt.Sprintf("%.3fs", float64(ms)/1000), 11, "Arial", 1<<20, ui.AlignStart).X)
				labelWidths[digits] = width
			}
			labelX := x + 2*u
			shown := labelX > lastLabelRight
			if shown {
				lastLabelRight = labelX + width + 4*u
			}
			if labelX+width < float64(inner.Min.X) {
				return
			}
			ui.Fill(c.Ops(), image.Rect(xi, ruler.Min.Y+int(8*u), xi+1, ruler.Max.Y-1), c.Th.RulerTick)
			if shown {
				c.TextFont(image.Rect(int(labelX), ruler.Min.Y+1, inner.Max.X, ruler.Min.Y+int(18*u)), fmt.Sprintf("%.3fs", float64(ms)/1000), 11, "Arial", c.Th.RulerText, ui.AlignStart)
			}
		}
		for i := 0; i < count; i++ {
			drawTick(rx, acc)
			rx += widths[i]
			acc += duration(i)
		}
		drawTick(rx, acc)
	})

	// Drop indicator.
	if gv.frameDragActive && gv.frameDrag >= 0 {
		to := frameAt(gv.frameDragX)
		if to < 0 {
			to = len(an.Frames)
		}
		dropX := baseX
		for i := 0; i < to && i < len(an.Frames); i++ {
			if i == gv.frameDrag {
				continue
			}
			dropX += widths[i]
		}
		xi := int(math.Round(dropX))
		ui.Fill(c.Ops(), image.Rect(xi-1, inner.Min.Y, xi+2, inner.Max.Y), color.NRGBA{R: 0xff, G: 0xff, B: 0x00, A: 0xff})
	}
	if frameInfo.Released && gv.frameDrag >= 0 {
		from := gv.frameDrag
		to := frameAt(gv.frameDragX)
		if gv.frameDragActive && to >= 0 && to != from {
			a.ganiSnapshot(an, gv)
			f := an.Frames[from]
			an.Frames = append(an.Frames[:from], an.Frames[from+1:]...)
			an.Frames = append(an.Frames, gani.Frame{})
			copy(an.Frames[to+1:], an.Frames[to:])
			an.Frames[to] = f
			gv.frame = to
			a.markGaniDirty(a.docs[a.active])
		}
		gv.frameDrag = -1
		gv.frameDragActive = false
	}

	// Playback controls.
	ui.Fill(c.Ops(), play, color.NRGBA{R: 0x35, G: 0x35, B: 0x35, A: 0xff})
	bs := c.Gtx.Metric.Dp(unit.Dp(32))
	xp := play.Min.X + 8
	btn := func(id, ico, tip string, active bool) bool {
		r := image.Rect(xp, play.Min.Y+9, xp+bs, play.Min.Y+9+bs)
		ui.MarkRect("ganiTimelineBtn:"+id, r)
		ok := c.Button(a.bs(id), r, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon(ico, c.Th.Text), IconSize: 15, Active: active, Tooltip: tip})
		xp += bs + 4
		return ok
	}
	if btn("gPlay", "play", "Play", gv.playing) {
		gv.playing = true
		gv.playStart = c.Gtx.Now
		gv.movieSfx = map[string]bool{}
	}
	if btn("gStop", "stop", "Stop", false) {
		gv.playing = false
		gv.frame = 0
	}
	if btn("gNewFrame", "plus", "New Frame", false) {
		if movie {
			a.ganiSnapshot(an, gv)
			an.FrameCount = count + 1
			gv.frame = count
			a.markGaniDirty(a.docs[a.active])
		} else {
			a.ganiSnapshot(an, gv)
			f := gani.Frame{Duration: 50}
			insert := clamp(gv.frame+1, 0, len(an.Frames))
			an.Frames = append(an.Frames, gani.Frame{})
			copy(an.Frames[insert+1:], an.Frames[insert:])
			an.Frames[insert] = f
			gv.frame = insert
			a.markGaniDirty(a.docs[a.active])
		}
	}
	if movie {
		var actorIcon image.Image
		if img, err := assets.Image("icons/actor_glyph.png"); err == nil {
			actorIcon = img
		}
		ar := image.Rect(xp, play.Min.Y+9, xp+bs, play.Min.Y+9+bs)
		if c.Button(a.bs("gmAddActorBottom"), ar, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: actorIcon, IconSize: 16, Tooltip: "Add Character Actor"}) {
			a.movieAddItem(an, gv, "CHAR")
		}
		xp += bs + 4
		tr := image.Rect(xp, play.Min.Y+9, xp+bs, play.Min.Y+9+bs)
		if c.Button(a.bs("gmAddTextBottom"), tr, "T", ui.ButtonOptions{Kind: ui.ButtonToolbar, Tooltip: "Add Text"}) {
			a.movieAddItem(an, gv, "TEXT")
		}
		xp += bs + 4
	}
	if btn("gDelFrame", "minus", "Delete Frame", false) {
		if movie {
			if count > 1 {
				a.ganiSnapshot(an, gv)
				an.FrameCount = count - 1
				if gv.frame >= an.FrameCount {
					gv.frame = an.FrameCount - 1
				}
				a.markGaniDirty(a.docs[a.active])
			}
		} else if len(an.Frames) > 1 {
			a.ganiSnapshot(an, gv)
			an.Frames = append(an.Frames[:gv.frame], an.Frames[gv.frame+1:]...)
			if gv.frame >= len(an.Frames) {
				gv.frame = len(an.Frames) - 1
			}
			a.markGaniDirty(a.docs[a.active])
		}
	}
	if btn("gCopyFrame", "copy", "Copy Frame", false) {
		if !movie && len(an.Frames) > 0 {
			f := an.Frames[gv.frame]
			gv.clipboard = &f
		}
	}
	if btn("gPasteBefore", "paste", "Paste Before", false) && !movie && gv.clipboard != nil {
		a.ganiSnapshot(an, gv)
		insert := gv.frame
		an.Frames = append(an.Frames, gani.Frame{})
		copy(an.Frames[insert+1:], an.Frames[insert:])
		an.Frames[insert] = *gv.clipboard
		gv.frame = insert
		a.markGaniDirty(a.docs[a.active])
	}
	if btn("gPasteAfter", "paste", "Paste After", false) && !movie && gv.clipboard != nil {
		a.ganiSnapshot(an, gv)
		insert := gv.frame + 1
		an.Frames = append(an.Frames, gani.Frame{})
		copy(an.Frames[insert+1:], an.Frames[insert:])
		an.Frames[insert] = *gv.clipboard
		gv.frame = insert
		a.markGaniDirty(a.docs[a.active])
	}
	if btn("gReverse", "recycle", "Reverse Frames", false) {
		if !movie {
			a.ganiSnapshot(an, gv)
			for i, j := 0, len(an.Frames)-1; i < j; i, j = i+1, j-1 {
				an.Frames[i], an.Frames[j] = an.Frames[j], an.Frames[i]
			}
			a.markGaniDirty(a.docs[a.active])
		}
	}
	xp = play.Min.X + 305
	if movie {
		xp = play.Min.X + 377
	}
	if btn("gUndo", "undo", "Undo", false) {
		a.ganiUndo(an, gv)
	}
	if btn("gRedo", "redo", "Redo", false) {
		a.ganiRedo(an, gv)
	}
}

func fillRoundRect(c *ui.Context, r image.Rectangle, radius int, col color.NRGBA) {
	if r.Empty() {
		return
	}
	if radius < 0 {
		radius = 0
	}
	defer clip.RRect{Rect: r, NW: radius, NE: radius, SE: radius, SW: radius}.Push(c.Ops()).Pop()
	ui.Fill(c.Ops(), r, col)
}

type movieThumbKey struct {
	an       *gani.Animation
	revision int
	size     image.Point
	metric   unit.Metric
	style    theme.Metrics
	palette  *theme.Palette
}

// cachedMovieThumb records a frame preview once and replays it until the animation, card size or appearance changes.
func (a *App) cachedMovieThumb(c *ui.Context, box image.Rectangle, an *gani.Animation, gv *ganiView, frame int) {
	if box.Empty() {
		return
	}
	if key := (movieThumbKey{an, a.ganiRevision, box.Size(), c.Gtx.Metric, c.Metrics, c.Th}); key != gv.thumbKey || gv.thumbs == nil || len(gv.thumbs) >= 512 {
		gv.thumbKey, gv.thumbs = key, map[int]op.CallOp{}
	}
	call, ok := gv.thumbs[frame]
	if !ok {
		frameOps := c.Gtx.Ops
		c.Gtx.Ops = new(op.Ops)
		macro := op.Record(c.Gtx.Ops)
		a.drawMovieThumb(c, image.Rectangle{Max: box.Size()}, an, frame)
		call, c.Gtx.Ops = macro.Stop(), frameOps
		gv.thumbs[frame] = call
	}
	defer op.Offset(box.Min).Push(c.Ops()).Pop()
	call.Add(c.Ops())
}

// drawMovieThumb paints a read-only movie frame preview at half scale, like
// the old canvas timeline previews.
func (a *App) drawMovieThumb(c *ui.Context, box image.Rectangle, an *gani.Animation, frame int) {
	if box.Empty() || len(an.MovieItems) == 0 {
		return
	}
	defer clip.Rect(box).Push(c.Ops()).Pop()
	var bounds image.Rectangle
	for i := range an.MovieItems {
		bounds = bounds.Union(a.movieItemBounds(c, an, &an.MovieItems[i], frame, image.Rectangle{}, 1))
	}
	if bounds.Empty() {
		return
	}
	scale := min(float32(box.Dx()-4)/float32(bounds.Dx()), float32(box.Dy()-4)/float32(bounds.Dy()), 0.75)
	center := f32.Pt(float32(box.Min.X+box.Max.X)/2, float32(box.Min.Y+box.Max.Y)/2)
	offset := center.Sub(f32.Pt(float32(bounds.Min.X+bounds.Max.X)/2, float32(bounds.Min.Y+bounds.Max.Y)/2).Mul(scale))
	at := func(x, y int) image.Point {
		return image.Pt(int(math.Round(float64(float32(x)*scale+offset.X))), int(math.Round(float64(float32(y)*scale+offset.Y))))
	}
	var canvas *image.RGBA
	paste := func(img image.Image, src, dst image.Rectangle) {
		if canvas == nil {
			canvas = image.NewRGBA(image.Rectangle{Max: box.Size()})
		}
		xdraw.NearestNeighbor.Scale(canvas, image.Rectangle{Min: at(dst.Min.X, dst.Min.Y), Max: at(dst.Max.X, dst.Max.Y)}.Sub(box.Min), img, src, xdraw.Over, nil)
	}
	flush := func() {
		if canvas != nil {
			ui.DrawImage(c.Ops(), canvas, box, true)
			canvas = nil
		}
	}
	defer flush()
	type thumbItem struct {
		it     *gani.MovieItem
		layer  int
		state  map[string]string
		dx, dy float64
	}
	items := make([]thumbItem, 0, len(an.MovieItems))
	for i := range an.MovieItems {
		it := &an.MovieItems[i]
		state, dx, dy := movieState(it, frame)
		if v, ok := state["visible"]; ok && v == "false" {
			continue
		}
		item := thumbItem{it: it, state: state, dx: dx, dy: dy}
		if v, ok := state["layer"]; ok {
			item.layer, _ = strconv.Atoi(v)
		}
		items = append(items, item)
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].layer != items[j].layer {
			return items[i].layer < items[j].layer
		}
		return items[i].it.ID < items[j].it.ID
	})
	for _, ti := range items {
		it, state := ti.it, ti.state
		ox, oy := int(ti.dx), int(ti.dy)
		switch strings.ToUpper(it.Kind) {
		case "TEXT":
			flush()
			p := at(ox, oy)
			a.drawMovieTextItem(c, state, p.X, p.Y, 1, float64(scale))
		case "SPRITE":
			idx := 0
			if v, ok := state["sprite #"]; ok {
				idx, _ = strconv.Atoi(v)
			}
			sp := an.Sprites[idx]
			if sp == nil {
				continue
			}
			img := an.ImageFor(sp)
			if img == nil {
				continue
			}
			src := image.Rect(sp.Left, sp.Top, sp.Left+sp.Width, sp.Top+sp.Height)
			paste(img, src, image.Rect(ox, oy, ox+sp.Width, oy+sp.Height))
		case "SOUND":
		default:
			name := firstNonEmpty(state["ani"], "idle")
			dir := 2
			if v, ok := state["dir"]; ok {
				dir, _ = strconv.Atoi(v)
			}
			dir = clamp(dir, 0, 3)
			sub := a.movieAni(name)
			if sub == nil {
				a.drawMovieFallbackActor(func(t *gani.Animation, x, y, dir, _ int) {
					if img, area := gani.RenderFrame(t, 0, dir, 1); !area.Empty() {
						paste(img, img.Bounds(), area.Add(image.Pt(x, y)))
					}
				}, an, state, frame, ox, oy, dir, 1)
				continue
			}
			f := movieSubFrame(it, sub, frame)
			skip := map[string]bool{"ATTR1": true, "ATTR2": true, "ATTR3": true, "HORSE": true}
			ax, ay := ox, oy
			if bb := gani.FrameBounds(sub, f, dir); !bb.Empty() {
				ax = ox - (bb.Min.X + bb.Dx()/2)
				ay = oy - (bb.Min.Y + bb.Dy()/2)
			}
			restore := applyMovieDefaults(sub, state)
			if img, area := gani.RenderFrame(sub, f, dir, 1, skip); !area.Empty() {
				paste(img, img.Bounds(), area.Add(image.Pt(ax, ay)))
			}
			restore()
		}
	}
}

func (a *App) ganiUndo(an *gani.Animation, gv *ganiView) {
	if len(gv.undo) == 0 {
		return
	}
	gv.redo = append(gv.redo, an.Clone())
	prev := gv.undo[len(gv.undo)-1]
	gv.undo = gv.undo[:len(gv.undo)-1]
	if len(gv.undoDesc) > 0 {
		gv.undoDesc = gv.undoDesc[:len(gv.undoDesc)-1]
	}
	*docSlot(a, gv) = prev
}

func (a *App) ganiRedo(an *gani.Animation, gv *ganiView) {
	if len(gv.redo) == 0 {
		return
	}
	gv.undo = append(gv.undo, an.Clone())
	gv.undoDesc = append(gv.undoDesc, "Redo")
	nxt := gv.redo[len(gv.redo)-1]
	gv.redo = gv.redo[:len(gv.redo)-1]
	*docSlot(a, gv) = nxt
}

func docSlot(a *App, gv *ganiView) **gani.Animation {
	d := a.docs[a.active]
	return &d.Gani
}
