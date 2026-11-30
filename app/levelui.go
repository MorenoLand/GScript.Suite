package app

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/fsutil"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/theme"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

var iconWhite = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}

func px(gtx interface{ Metric() }) int { return 0 }

// drawLevel renders the complete level-editor screen.
func (a *App) drawLevel(c *ui.Context, r image.Rectangle) {
	ed := a.activeLevel()
	if ed == nil {
		a.drawEmpty(c, r)
		return
	}
	y := r.Min.Y
	toolbarH := c.Gtx.Metric.Dp(unit.Dp(51))
	tabsH := c.Gtx.Metric.Dp(unit.Dp(32))
	levelBarH := c.Gtx.Metric.Dp(unit.Dp(39))
	statusH := c.Gtx.Metric.Dp(unit.Dp(24))

	a.drawMainToolbar(c, image.Rect(r.Min.X, y, r.Max.X, y+toolbarH))
	y += toolbarH
	a.drawDocTabs(c, image.Rect(r.Min.X, y, r.Max.X, y+tabsH))
	y += tabsH
	a.drawLevelToolbar(c, image.Rect(r.Min.X, y, r.Max.X, y+levelBarH))
	y += levelBarH

	body := image.Rect(r.Min.X, y, r.Max.X, r.Max.Y-statusH)
	a.drawLevelBody(c, body, ed)
	a.drawStatusBar(c, image.Rect(r.Min.X, r.Max.Y-statusH, r.Max.X, r.Max.Y), ed)
}

// drawMainToolbar mirrors makeToolbarHTML from the Suite.
func (a *App) drawMainToolbar(c *ui.Context, r image.Rectangle) {
	ui.MarkRect("toolbar", r)
	ui.Fill(c.Ops(), r, c.Th.Panel)
	ui.Fill(c.Ops(), image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), c.Th.Border)
	pad := c.Gtx.Metric.Dp(unit.Dp(8))
	gap := c.Gtx.Metric.Dp(unit.Dp(4))
	bs := c.Gtx.Metric.Dp(unit.Dp(34))
	bh := r.Dy() - c.Gtx.Metric.Dp(unit.Dp(17))
	x := r.Min.X + pad
	y := r.Min.Y + pad
	icon := func(name string) image.Image { return a.icon(name, iconWhite) }
	addBtn := func(id, iconName, tip string, active bool) bool {
		br := image.Rect(x, y, x+bs, y+bh)
		ui.MarkRect("mainToolbar:"+id, br)
		x += bs + gap
		return c.Button(a.bs(id), br, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: icon(iconName), IconSize: 16, Active: active, Tooltip: tip})
	}
	sepN := 0
	addSep := func() {
		ui.MarkRect(fmt.Sprintf("mainToolbar:sep:%d", sepN), image.Rect(x+4, r.Min.Y+8, x+5, r.Max.Y-8))
		sepN++
		ui.Fill(c.Ops(), image.Rect(x+4, r.Min.Y+8, x+5, r.Max.Y-8), c.Th.PanelDark)
		x += 9 + gap
	}

	ed := a.activeLevel()
	if addBtn("new", "file", "New - create a blank file", false) {
		a.closeModals()
		a.showNewFile = true
	}
	if addBtn("open", "folder-open", "Open file", false) {
		a.closeModals()
		a.openNativeFile()
	}
	if addBtn("openDefault", "book", "Open Default", false) {
		a.closeModals()
		a.showDefaults = true
		a.defaultTab = 1
		if a.active >= 0 && a.active < len(a.docs) && a.docs[a.active].Kind == KindGani {
			a.defaultTab = 0
		}
	}
	if addBtn("save", "save", "Save (Ctrl+S)", false) {
		a.saveActive()
	}
	if addBtn("saveAs", "save-as", "Save As", false) {
		a.closeModals()
		a.saveAsActive()
	}
	if addBtn("saveAll", "save-all", "Save All", false) {
		a.saveAll()
	}
	addSep()
	if addBtn("workingDir", "folder", "Set Working Directory", false) {
		a.chooseWorkingDirectory()
	}
	addSep()

	// Color scheme dropdown.
	csR := image.Rect(x, y, x+bs, y+bs)
	a.menuTrig = append(a.menuTrig, csR)
	if addBtn("colorScheme", "palette", "Color Scheme", a.menu == "theme") {
		if a.menu == "theme" {
			a.menu = ""
		} else {
			a.menu = "theme"
			a.menuRect = image.Rect(csR.Min.X, csR.Max.Y+2, csR.Min.X+150, csR.Max.Y+2+430)
		}
	}
	// Background colour swatch, level documents only.
	if ed != nil {
		bgR := image.Rect(x-gap, r.Min.Y+8, x-gap+60, r.Min.Y+40)
		ui.MarkRect("mainToolbar:bg", bgR)
		x = bgR.Max.X + 8
		ui.Raised(c.Ops(), bgR, color.NRGBA{R: 0, G: 0, B: 0, A: 255}, c.Th.BorderLight, c.Th.Border)
		swatch := image.Rect(bgR.Min.X+1, bgR.Min.Y+1, bgR.Max.X-1, bgR.Max.Y-1)
		ui.Fill(c.Ops(), swatch, a.voidColor)
		ui.Stroke(c.Ops(), swatch, 1, c.Th.Border)
		if info, reg := a.area("bgColor").Update(c.Gtx, bgR, pointer.CursorPointer); info.Clicked {
			a.openColorDialog("Canvas Background / Void Color", a.voidColor, func(col color.NRGBA) { a.voidColor = col; a.saveSettings() })
		} else if info.Hover {
			ui.Stroke(c.Ops(), bgR, 1, c.Th.BorderHover)
			reg()
		} else {
			reg()
		}
	}
	addSep()
	if addBtn("closeAll", "times", "Close All", false) {
		a.docs = nil
		a.active = -1
	}
	if addBtn("reset", "recycle", "Reset Editor", false) {
		if ed != nil && ed.Path != "" {
			if ne, err := level.Open(ed.Path); err == nil {
				ed.Level = ne.Level
				ed.Tileset = ne.Tileset
				ed.Dirty = false
				a.status = "Reloaded " + ed.Name
			}
		} else if an, gv, d := a.activeGani(); an != nil && d != nil && d.GaniPath != "" {
			data, err := os.ReadFile(d.GaniPath)
			if err == nil {
				if na, err := gani.Parse(data); err == nil {
					d.Gani = na
					d.GaniDirty = false
					gv.frame = 0
					d.Title = filepath.Base(d.GaniPath)
					a.status = "Reloaded " + d.Title
				}
			}
		}
	}
	addSep()
	if addBtn("settings", "gear", "Settings", a.showSettings) {
		was := a.showSettings
		a.closeModals()
		a.showSettings = !was
		a.settingsTab = 0
	}
	if runtime.GOOS == "js" && addBtn("about", "circle-info", "About / Changelog (F1)", a.showAbout) {
		a.toggleAbout()
	}
	if runtime.GOOS != "js" && addBtn("update", "sync", "Check for Updates", a.update != nil) && a.update == nil {
		a.checkUpdate(true, 0)
	}
	addSep()
	if a.active >= 0 && a.docs[a.active].Kind == KindGani {
		if collabVisible && addBtn("collab", "layer-group", "Collab - edit together in real time via P2P", false) {
			a.status = "P2P collaboration is ready on the native networking layer"
		}
		if addBtn("exportAnim", "npc-export", "Export Animation (GIF / MP4 / WebM)", a.showGaniExport) {
			a.openGaniExport()
		}
	} else if ed != nil && collabVisible {
		if addBtn("collab", "layer-group", "Collab - edit together in real time via P2P", false) {
			a.status = "P2P collaboration is ready on the native networking layer"
		}
	}

	if runtime.GOOS == "js" {
		ty := r.Min.Y + 9
		tx := x
		for _, t := range a.utilityButtons() {
			tr := image.Rect(tx, ty, tx+32, ty+32)
			ui.MarkRect("mainToolbar:"+t.id, tr)
			tx += 32
			if c.Button(a.bs(t.id), tr, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: t.icon, IconSize: t.size, SmoothIcon: t.smooth, Tooltip: t.tip}) {
				t.act()
			}
		}
		ui.Fill(c.Ops(), image.Rect(tx+4, r.Min.Y+8, tx+5, r.Min.Y+42), c.Th.Border)
		x = tx + 9
	}

	// Right aligned Player + Play, level editor only.
	if ed != nil {
		playW := c.Gtx.Metric.Dp(unit.Dp(65))
		playerW := c.Gtx.Metric.Dp(unit.Dp(79))
		rx := r.Max.X - pad
		playR := image.Rect(rx-playW, y, rx, y+bs)
		rx -= playW + gap
		playerR := image.Rect(rx-playerW, y, rx, y+bs)
		ui.MarkRect("mainToolbar:play", playR)
		ui.MarkRect("mainToolbar:player", playerR)
		playLabel := "\u25b6 Play"
		playTip := "Play Mode (F4)"
		if a.playMode {
			playLabel = "\u25a0 Stop"
			playTip = "Stop Play Mode (F4)"
		}
		if c.Button(a.bs("play"), playR, playLabel, ui.ButtonOptions{Kind: ui.ButtonToolbar, Tooltip: playTip}) {
			if a.playMode {
				a.playMode = false
			} else {
				a.togglePlay()
			}
		}
		if c.Button(a.bs("player"), playerR, "Player", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: assets.IconTinted("user", 32, iconWhite), IconSize: 14, Tooltip: "Player Settings"}) {
			a.closeModals()
			a.playerBackup = a.player
			a.showPlayer = true
		}
	} else if an, gv, doc := a.activeGani(); an != nil && gv != nil {
		mw := c.Gtx.Metric.Dp(unit.Dp(118))
		mx := r.Max.X - pad - mw
		if minX := c.Gtx.Metric.Dp(unit.Dp(842)); mx < minX {
			mx = minX
		}
		mr := image.Rect(mx, y, mx+mw, y+c.Gtx.Metric.Dp(unit.Dp(35)))
		label := "\u2192 Movie Mode"
		tip := "Switch to Movie Mode"
		if an.Movie {
			label = "\u2192 Sprite Mode"
			tip = "Switch to Sprite Mode"
		}
		if c.Button(a.bs("movieMode"), mr, label, ui.ButtonOptions{Kind: ui.ButtonToolbar, Tooltip: tip, Active: an.Movie}) {
			a.ganiMoviePrompt(an, gv, doc)
		}
	}
}

func (a *App) drawDocTabs(c *ui.Context, r image.Rectangle) {
	ui.MarkRect("tabs", r)
	a.tabsBottom = r.Max.Y
	items := make([]ui.TabItem, len(a.docs))
	for i, d := range a.docs {
		items[i] = ui.TabItem{Title: d.Title, Closable: true, Icon: docIcon(d)}
	}
	action := c.TabBar(&a.tabBar, r, items, a.active)
	switch {
	case action == -1:
	case action >= 0:
		a.active = action
		a.status = a.docs[a.active].Title
	case action <= -1000:
		n := -action - 1000
		from, to := n/100, n%100
		a.moveDoc(from, to)
	case action <= -2:
		idx := -2 - action
		a.closeDoc(idx)
	}
}

func docIcon(d *Doc) image.Image {
	switch d.Kind {
	case KindLevel:
		if img, err := assets.Image("icons/rcfiles_nw.png"); err == nil {
			return img
		}
	case KindGani:
		if img, err := assets.Image("icons/actor_glyph.png"); err == nil {
			return img
		}
		if img := assets.IconTinted("user", 32, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}); img != nil {
			return img
		}
	case KindSetshape:
		if img, err := assets.Image("icons/setshape.png"); err == nil {
			return img
		}
	case KindLevelGen:
		if img, err := assets.Image("icons/levelgen.png"); err == nil {
			return img
		}
	case KindParticle:
		if img, err := assets.Image("icons/particleemu.png"); err == nil {
			return img
		}
	case KindBeautify, KindScript:
		if img := assets.IconTinted("code", 32, color.NRGBA{R: 224, G: 224, B: 224, A: 255}); img != nil {
			return img
		}
	}
	return nil
}

func (a *App) drawLevelToolbar(c *ui.Context, r image.Rectangle) {
	ui.MarkRect("levelbar", r)
	ui.Fill(c.Ops(), r, c.Th.PanelHeader)
	ui.Fill(c.Ops(), image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), c.Th.PanelDark)
	ed := a.activeLevel()
	if ed == nil {
		return
	}
	bs := c.Gtx.Metric.Dp(unit.Dp(34))
	y := r.Min.Y + 2
	x := r.Min.X + 2
	gap := 2
	icon := func(name string) image.Image {
		return a.icon(name, iconWhite)
	}
	add := func(id, iconName, tip string, active bool) bool {
		br := image.Rect(x, y, x+bs, y+bs)
		ui.MarkRect("levelToolbar:"+id, br)
		x += bs + gap
		switch id {
		case "functions", "selectionFilter", "view":
			a.menuTrig = append(a.menuTrig, br)
		}
		return c.Button(a.bs(id), br, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: icon(iconName), IconSize: 16, Active: active, Tooltip: tip})
	}
	sepN := 0
	sep := func() {
		ui.MarkRect(fmt.Sprintf("levelToolbar:sep:%d", sepN), image.Rect(x+4, r.Min.Y+2, x+5, r.Max.Y-2))
		sepN++
		ui.Fill(c.Ops(), image.Rect(x+4, r.Min.Y+2, x+5, r.Max.Y-2), c.Th.PanelDark)
		x += 9 + gap
	}
	if add("toolSelect", "mouse-pointer", a.levelTip("Select", "selectTool"), ed.Tool == level.ToolSelect) {
		ed.Tool = level.ToolSelect
	}
	if add("toolDraw", "pencil", a.levelTip("Draw", "drawTool"), ed.Tool == level.ToolDraw) {
		ed.Tool = level.ToolDraw
	}
	if add("toolEraser", "eraser", a.levelTip("Eraser", "eraseTool"), ed.Tool == level.ToolEraser) {
		ed.Tool = level.ToolEraser
	}
	if add("toolFill", "fill", a.levelTip("Flood Fill", "fillTool"), ed.Tool == level.ToolFill) {
		ed.Tool = level.ToolFill
	}
	sep()
	if add("editLinks", "link", "Edit Links", false) {
		a.status = "Select a link to edit"
	}
	if add("newLink", "link-plus", "Add Link at Selection", false) {
		a.status = "Link created"
	}
	sep()
	if add("editSigns", "sign", "Edit Signs", false) {
		a.status = "Select a sign to edit"
	}
	if add("newSign", "sign-plus", "Add Sign at Selection", false) {
		a.status = "Sign created"
	}
	sep()
	if add("undo", "undo", "Undo (Ctrl+Z)", false) {
		ed.Undo()
	}
	if add("redo", "redo", "Redo (Ctrl+Y)", false) {
		ed.Redo()
	}
	if add("cut", "scissors", "Cut (Ctrl+X)", false) {
		a.copySelection(true)
	}
	if add("copy", "copy", "Copy (Ctrl+C)", false) {
		a.copySelection(false)
	}
	if add("paste", "paste", "Paste (Ctrl+V)", false) {
		a.pasteSelection()
	}
	if add("delete", "trash", "Delete (Del)", false) {
		a.deleteSelection()
	}
	if add("exportNPC", "npc-export", "Export selected NPC as .npc file", false) {
		a.exportNPC()
	}
	sep()
	if add("functions", "screwdriver-wrench", "Miscellaneous Functions", a.menu == "functions") {
		if a.menu == "functions" {
			a.menu = ""
		} else {
			a.menu = "functions"
			a.menuRect = image.Rect(x-bs-gap, r.Min.Y+2+bs, x-bs-gap+134, r.Min.Y+2+bs+88)
		}
	}
	if add("screenshot", "camera", "Screenshot", false) {
		a.exportScreenshot()
	}
	sep()
	if add("selectionFilter", "object-group", "Selection Filter", a.menu == "selectFilter") {
		if a.menu == "selectFilter" {
			a.menu = ""
		} else {
			a.menu = "selectFilter"
			a.menuRect = image.Rect(x-bs-gap, r.Min.Y+2+bs, x-bs-gap+120, r.Min.Y+2+bs+88)
		}
	}
	if add("view", "eye", "Visibility", a.menu == "visibility") {
		if a.menu == "visibility" {
			a.menu = ""
		} else {
			a.menu = "visibility"
			a.menuRect = image.Rect(x-bs-gap, r.Min.Y+2+bs, x-bs-gap+120, r.Min.Y+2+bs+200)
		}
	}
	sep()
	ui.DrawIcon(c.Ops(), assets.IconTinted("layer-group", 32, iconWhite), image.Rect(x, r.Min.Y+12, x+16, r.Min.Y+28))
	ui.MarkRect("levelToolbar:layerIcon", image.Rect(x, r.Min.Y+12, x+16, r.Min.Y+28))
	x += 16 + gap
	layerR := image.Rect(x, r.Min.Y+4, x+44, r.Min.Y+34)
	ui.MarkRect("levelToolbar:layerInput", layerR)
	ui.Sunken(c.Ops(), layerR, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
	c.TextMid(layerR, strconv.Itoa(ed.Layer), c.Metrics.BodySize, c.Th.Text, ui.AlignCenter)
	if info, reg := a.area("layerSpin").Update(c.Gtx, layerR, pointer.CursorPointer); info.Clicked {
		ed.Layer++
		if ed.Layer >= len(ed.Level.Layers) {
			ed.Layer = 0
		}
	} else if info.Hover {
		ui.Stroke(c.Ops(), layerR, 1, c.Th.BorderHover)
		reg()
	} else {
		reg()
	}
	x += 44
	upR := image.Rect(x, r.Min.Y+4, x+28, r.Min.Y+34)
	ui.MarkRect("levelToolbar:layerUp", upR)
	if c.Button(a.bs("layerUp"), upR, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: icon("chevron-up"), IconSize: 16, Tooltip: "Layer Up"}) {
		if ed.Layer < len(ed.Level.Layers)-1 {
			ed.Layer++
		}
	}
	x += 28
	downR := image.Rect(x, r.Min.Y+4, x+28, r.Min.Y+34)
	ui.MarkRect("levelToolbar:layerDown", downR)
	if c.Button(a.bs("layerDown"), downR, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: icon("chevron-down"), IconSize: 16, Tooltip: "Layer Down"}) {
		if ed.Layer > 0 {
			ed.Layer--
		}
	}
	x += 28 + gap
	fadeR := image.Rect(x, y, x+bs, y+bs)
	ui.MarkRect("levelToolbar:fade", fadeR)
	if c.Button(a.bs("fadeLayers"), fadeR, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: icon("eye-low-vision"), IconSize: 16, Active: ed.Fade, Tooltip: "Fade Inactive Layers"}) {
		ed.Fade = !ed.Fade
	}
}

func (a *App) drawLevelBody(c *ui.Context, r image.Rectangle, ed *level.Editor) {
	split := c.Gtx.Metric.Dp(unit.Dp(4))
	leftW := a.leftWidth
	if leftW < 180 {
		leftW = 180
	}
	rightW := a.rightWidth
	if rightW < 180 {
		rightW = 180
	}
	if leftW+rightW+split*2 > r.Dx()-200 {
		leftW = r.Dx() / 4
		rightW = r.Dx() / 4
	}
	left := image.Rect(r.Min.X, r.Min.Y, r.Min.X+leftW, r.Max.Y)
	splitL := image.Rect(left.Max.X, r.Min.Y, left.Max.X+split, r.Max.Y)
	right := image.Rect(r.Max.X-rightW, r.Min.Y, r.Max.X, r.Max.Y)
	splitR := image.Rect(right.Min.X-split, r.Min.Y, right.Min.X, r.Max.Y)
	center := image.Rect(splitL.Max.X, r.Min.Y, splitR.Min.X, r.Max.Y)

	ui.MarkRect("left", left)
	ui.MarkRect("center", center)
	ui.MarkRect("right", right)
	a.drawObjectLibrary(c, left, ed)
	if d := c.Splitter(&a.leftSplitter, splitL, true); d != 0 {
		a.leftWidth += d
	}
	if d := c.Splitter(&a.rightSplitter, splitR, true); d != 0 {
		a.rightWidth -= d
	}
	a.drawRightTabs(c, right, ed)
	a.drawCanvas(c, center, ed)
}

func (a *App) drawObjectLibrary(c *ui.Context, r image.Rectangle, ed *level.Editor) {
	FillRect(c, r, c.Th.Panel)
	ui.Fill(c.Ops(), image.Rect(r.Max.X-1, r.Min.Y, r.Max.X, r.Max.Y), c.Th.Border)
	headerH := c.Gtx.Metric.Dp(unit.Dp(27))
	ui.MarkRect("left.header", image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+headerH))
	header := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+headerH)
	ui.Fill(c.Ops(), header, color.NRGBA{R: 0x44, G: 0x72, B: 0xc4, A: 0xff})
	ui.Fill(c.Ops(), image.Rect(r.Min.X, header.Max.Y-2, r.Max.X, header.Max.Y), color.NRGBA{R: 0x6f, G: 0xa8, B: 0xdc, A: 0xff})
	c.TextMid(image.Rect(r.Min.X, r.Min.Y, r.Max.X-1, r.Min.Y+headerH-2), "Saved Objects", c.Metrics.BodySize, c.Th.Accent, ui.AlignCenter)

	fieldH := c.Gtx.Metric.Dp(unit.Dp(49))
	fy := r.Min.Y + headerH
	folderArea := image.Rect(r.Min.X, fy, r.Max.X, fy+fieldH)
	ui.Fill(c.Ops(), folderArea, c.Th.PanelHeader)
	ui.Fill(c.Ops(), image.Rect(r.Min.X, folderArea.Max.Y-1, r.Max.X, folderArea.Max.Y), c.Th.Border)
	folder := image.Rect(r.Min.X+8, fy+9, r.Min.X+161, fy+39)
	ui.Sunken(c.Ops(), folder, c.Th.InputBg, c.Th.BorderLight, c.Th.Border)
	folderName, folderColor := "No folder loaded", c.Th.TextDim
	if dir := assets.Workspace(); dir != "" {
		folderName, folderColor = filepath.Base(dir), c.Th.Text
	}
	c.TextMid(image.Rect(folder.Min.X+8, folder.Min.Y, folder.Max.X-4, folder.Max.Y), folderName, c.Metrics.BodySize, folderColor, ui.AlignStart)
	if c.Button(a.bs("objLibFolder"), image.Rect(r.Min.X+169, fy+8, r.Min.X+201, fy+40), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("folder", iconWhite), IconSize: 16, Tooltip: "Load objects folder"}) {
		a.chooseWorkingDirectory()
	}
	if c.Button(a.bs("objLibExport"), image.Rect(r.Min.X+209, fy+8, r.Min.X+241, fy+40), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("npc-export", iconWhite), IconSize: 16, Tooltip: "Export selected NPC as .npc file"}) {
		a.exportNPC()
	}
	y := fy + fieldH + 8
	if c.Gtx.Now.Sub(a.libraryAt) > 5*time.Second {
		a.libraryAt, a.library = c.Gtx.Now, a.library[:0]
		for _, f := range assets.ListFiles("objects") {
			if low := strings.ToLower(f); strings.HasSuffix(low, ".npc") || strings.HasSuffix(low, ".txt") {
				a.library = append(a.library, libraryEntry{f, objectThumb(f)})
			}
		}
	}
	for _, entry := range a.library {
		f, thumb := entry.file, entry.thumb
		itemH := 28
		if thumb != nil {
			itemH = 34
		}
		item := image.Rect(r.Min.X+8, y, r.Max.X-9, y+itemH)
		info, reg := a.area("obj:"+f).Update(c.Gtx, item, pointer.CursorPointer)
		ui.Fill(c.Ops(), item, c.Th.InputBg)
		if a.objectSel == f {
			ui.Fill(c.Ops(), item, color.NRGBA{R: 0x2a, G: 0x4a, B: 0x6a, A: 0xff})
		} else if info.Hover {
			ui.Fill(c.Ops(), item, c.Th.PanelRaised)
		}
		ui.Stroke(c.Ops(), item, 1, color.NRGBA{R: 0x33, G: 0x33, B: 0x33, A: 0xff})
		if thumb != nil {
			ui.DrawImage(c.Ops(), thumb, image.Rect(item.Min.X+6, item.Min.Y+5, item.Min.X+30, item.Min.Y+29), true)
		}
		tx := item.Min.X + 6
		if thumb != nil {
			tx = item.Min.X + 34
		}
		c.TextMid(image.Rect(tx, item.Min.Y, item.Max.X-6, item.Max.Y), strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)), c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
		y = item.Max.Y
		if info.Pressed {
			a.objectDrag = f
			a.objectDragMoved = false
			a.objectSel = f
			a.status = "Drag " + filepath.Base(f) + " onto the level"
		}
		if info.Dragging {
			a.objectDragMoved = true
		}
		if info.Released && a.objectDrag == f {
			abs := info.Position.Add(item.Min)
			a.dropOrArm(ed, "obj:"+f, abs, filepath.Base(f))
			a.objectDrag = ""
		}
		reg()
	}
	_ = y
}

type libraryEntry struct {
	file  string
	thumb image.Image
}

func objectThumb(file string) image.Image {
	data, err := assets.Read(file)
	if err != nil {
		return nil
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToUpper(line), "IMAGE ") {
			name := strings.TrimSpace(line[6:])
			if img, err := assets.Image("images/" + name); err == nil {
				return img
			}
		}
	}
	return nil
}

func (a *App) drawPaletteGhost(c *ui.Context, window image.Rectangle) {
	if !(a.stampArmed || a.paletteDragFrom && a.paletteDragMoved) || a.paletteSel.Empty() || !a.paletteDragPos.In(a.canvasRect.Intersect(window)) {
		return
	}
	ed := a.activeLevel()
	if ed == nil || ed.Tileset == nil {
		return
	}
	at := a.paletteDragPos.Sub(a.canvasRect.Min)
	tx, ty, _ := ed.SelectedTileCoords(at.X, at.Y)
	ui.WithClip(c.Ops(), a.canvasRect, func() {
		ui.WithOpacity(c.Ops(), 0.7, func() {
			drawTiles(c, ed, a.stampTiles(ed), a.paletteSel.Dx(), tx, ty, a.canvasRect.Min.Add(image.Pt(ed.PanX, ed.PanY)))
		})
	})
}

func drawTiles(c *ui.Context, ed *level.Editor, tiles []int, w, x, y int, origin image.Point) {
	cell := level.Scaled(16, ed.Scale())
	for i, tile := range tiles {
		if tile >= 0 {
			tx, ty := float64(x+i%w), float64(y+i/w)
			p := origin.Add(ed.SurfacePoint(tx, ty, tx+0.5, ty+0.5))
			ui.DrawSubImage(c.Ops(), ed.Tileset, ed.TileRect(tile), image.Rectangle{Min: p, Max: p.Add(image.Pt(cell, cell))}, true)
		}
	}
}

// stampTiles returns the tile palette selection row by row.
func (a *App) stampTiles(ed *level.Editor) []int {
	cols := ed.TileColumns()
	tiles := make([]int, 0, a.paletteSel.Dx()*a.paletteSel.Dy())
	for y := range a.paletteSel.Dy() {
		for x := range a.paletteSel.Dx() {
			tiles = append(tiles, ed.Selected+x+y*cols)
		}
	}
	return tiles
}

// startFloatingStamp turns the armed palette selection into a floating selection.
func (a *App) startFloatingStamp(ed *level.Editor, tx, ty int) {
	a.floatTiles(ed, a.stampTiles(ed), a.paletteSel.Dx(), tx, ty)
}

// floatTiles shows tiles as a movable, resizable selection that is written to the level once released.
func (a *App) floatTiles(ed *level.Editor, tiles []int, w, tx, ty int) {
	a.commitFloatingStamp()
	a.moveTiles, a.moveW, a.moveH, a.resizeOrig = tiles, w, len(tiles)/w, nil
	a.selection = level.Selection{Active: true, X1: tx, Y1: ty, X2: tx + a.moveW - 1, Y2: ty + a.moveH - 1}
	a.floatEd, a.stampArmed, a.pasteActive = ed, false, false
	a.status = fmt.Sprintf("Placing %dx%d tiles - drag to move, click outside to apply", a.moveW, a.moveH)
}

func (a *App) commitFloatingStamp() {
	ed := a.floatEd
	if ed == nil || !a.selection.Active || a.moveTiles == nil {
		a.floatEd = nil
		return
	}
	x1, y1, _, _ := a.selection.Normalized()
	ed.Snapshot()
	for i, tile := range a.moveTiles {
		if x, y := x1+i%a.moveW, y1+i/a.moveW; tile >= 0 && x >= 0 && y >= 0 && x < ed.Level.Width && y < ed.Level.Height {
			ed.PlaceTile(x, y, tile)
		}
	}
	ed.Dirty = true
	ed.Touch()
	a.cancelFloatingStamp()
	a.status = "Placed tiles"
}

func (a *App) cancelFloatingStamp() {
	a.floatEd, a.moveTiles, a.resizeOrig, a.selection = nil, nil, nil, level.Selection{}
	a.movingSel, a.resizingSel = false, false
}

func (a *App) drawSelectionTiles(c *ui.Context, canvas image.Rectangle, ed *level.Editor) {
	if !a.selection.Active || a.moveTiles == nil || ed.Tileset == nil || a.floatEd != ed && !a.movingSel && !a.resizingSel {
		return
	}
	x1, y1, _, _ := a.selection.Normalized()
	opacity := float32(0.7)
	if a.floatEd == ed {
		opacity = 1
	}
	tiles, w := a.selectionTiles()
	ui.WithOpacity(c.Ops(), opacity, func() {
		drawTiles(c, ed, tiles, w, x1, y1, canvas.Min.Add(image.Pt(ed.PanX, ed.PanY)))
	})
}

// selectionTiles returns the tiles shown while a selection floats, moves or resizes.
func (a *App) selectionTiles() ([]int, int) {
	if !a.resizingSel || a.resizeOrig == nil {
		return a.moveTiles, a.moveW
	}
	x1, y1, x2, y2 := a.selection.Normalized()
	w := x2 - x1 + 1
	tiles := make([]int, w*(y2-y1+1))
	for i := range tiles {
		tiles[i] = a.resizeOrig[(i/w%a.resizeOH)*a.resizeOW+i%w%a.resizeOW]
	}
	return tiles, w
}

func (a *App) dropOrArm(ed *level.Editor, id string, at image.Point, label string) {
	a.pendingBuiltin, a.stampArmed = id, false
	a.status = "Click the level to place " + label
	if at.In(a.canvasRect) {
		if tx, ty, ok := ed.SelectedTileCoords(at.X-a.canvasRect.Min.X, at.Y-a.canvasRect.Min.Y); ok {
			a.placeBuiltin(ed, id, tx, ty)
			a.pendingBuiltin = ""
		}
	}
}

func libraryObject(file string, tx, ty int) (levelfmt.Object, bool) {
	data, err := assets.Read(file)
	if err != nil {
		return levelfmt.Object{}, false
	}
	imageName, code := parseNPCFile(string(data))
	return levelfmt.Object{Type: levelfmt.ObjNPC, X: float64(tx), Y: float64(ty), Image: imageName, Code: code}, true
}

// parseNPCFile reads the image and script of a .npc file; other text is taken whole as the script.
func parseNPCFile(text string) (image, code string) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	start, end := -1, len(lines)
	for i, line := range lines {
		switch trimmed := strings.TrimSpace(line); {
		case image == "" && start < 0 && strings.HasPrefix(strings.ToUpper(trimmed), "IMAGE "):
			image = strings.TrimSpace(trimmed[6:])
		case start < 0 && trimmed == "SERVERCODE":
			start = i
		case start >= 0 && end == len(lines) && trimmed == "SERVERCODEEND":
			end = i
		}
	}
	if !strings.HasPrefix(text, "NPC") {
		return image, text
	}
	if start < 0 {
		return image, ""
	}
	return image, strings.TrimSpace(strings.Join(lines[start+1:end], "\n"))
}

func drawVerticalLabel(c *ui.Context, tr image.Rectangle, name string, col color.NRGBA) {
	pt := c.Fonts.Measure(c.Gtx, name, c.Metrics.BodySize, c.Metrics.FontName, 1<<20, ui.AlignStart)
	tw, th := pt.X, pt.Y
	x := tr.Min.X + (tr.Dx()+th)/2
	y := tr.Min.Y + (tr.Dy()-tw)/2
	defer op.Offset(image.Pt(x, y)).Push(c.Ops()).Pop()
	defer op.Affine(f32.Affine2D{}.Rotate(f32.Point{}, math.Pi/2)).Push(c.Ops()).Pop()
	c.Text(image.Rect(0, 0, tw+2, th+2), name, c.Metrics.BodySize, col, ui.AlignStart)
}

func (a *App) drawRightTabs(c *ui.Context, r image.Rectangle, ed *level.Editor) {
	FillRect(c, r, c.Th.Panel)
	tabW := c.Gtx.Metric.Dp(unit.Dp(35))
	content := image.Rect(r.Min.X, r.Min.Y, r.Max.X-tabW, r.Max.Y)
	bar := image.Rect(r.Max.X-tabW, r.Min.Y, r.Max.X, r.Max.Y)
	ui.MarkRect("right.content", content)
	ui.MarkRect("right.bar", bar)
	ui.Fill(c.Ops(), bar, c.Th.PanelHeader)
	tabs := []struct {
		name string
		y, h int
	}{
		{"Tileset", 2, 61},
		{"Tile Objects", 64, 88},
		{"Built-In Objects", 154, 110},
		{"Layers", 266, 64},
	}
	for i, spec := range tabs {
		name := spec.name
		tr := image.Rect(bar.Min.X+3, bar.Min.Y+c.Gtx.Metric.Dp(unit.Dp(spec.y)), bar.Max.X-2, bar.Min.Y+c.Gtx.Metric.Dp(unit.Dp(spec.y+spec.h)))
		ui.MarkRect("rtab."+name, tr)
		info, reg := a.area("rtab:"+name).Update(c.Gtx, tr, pointer.CursorPointer)
		if i == a.rightTab {
			FillRect(c, tr, c.Th.Panel)
		} else if info.Hover {
			FillRect(c, tr, c.Th.TabHoverBg)
		}
		col := c.Th.TabText
		if i == a.rightTab {
			col = c.Th.TabActiveText
		}
		drawVerticalLabel(c, tr, name, col)
		reg()
		if info.Clicked {
			a.rightTab = i
		}
	}
	switch a.rightTab {
	case 0:
		a.drawTilesetPanel(c, content, ed)
	case 1:
		a.drawTileObjectsPanel(c, content, ed)
	case 2:
		a.drawBuiltInPanel(c, content, ed)
	case 3:
		a.drawLayersPanel(c, content, ed)
	}
}

func (a *App) drawTilesetPanel(c *ui.Context, r image.Rectangle, ed *level.Editor) {
	rowH := c.Gtx.Metric.Dp(unit.Dp(49))
	top := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+rowH)
	ui.MarkRect("tileset.top", top)
	ui.Fill(c.Ops(), top, c.Th.PanelHeader)
	ui.Fill(c.Ops(), image.Rect(top.Min.X, top.Max.Y-1, top.Max.X, top.Max.Y), c.Th.Border)
	bs := c.Gtx.Metric.Dp(unit.Dp(32))
	bx := top.Min.X + 8
	if c.Button(a.bs("tilesetOrder"), image.Rect(bx, top.Min.Y+8, bx+bs, top.Min.Y+8+bs), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: assets.IconTinted("list", 32, iconWhite), IconSize: 16, Tooltip: "Edit Tileset Order"}) {
		a.tsDlg = &tilesetDialog{order: true, ed: ed}
	}
	combo := image.Rect(bx+bs+4, top.Min.Y+8, top.Max.X-8, top.Min.Y+8+bs)
	tilesetNames := a.tilesetNames()
	tilesetSel := 0
	for i, n := range tilesetNames {
		if n == ed.TilesetName {
			tilesetSel = i
		}
	}
	a.dropdownButton(c, "tilesetCombo", combo, ed.TilesetName, tilesetNames, tilesetSel, func(i int) {
		_ = ed.SetTileset(tilesetNames[i])
	})

	row2 := image.Rect(r.Min.X, top.Max.Y, r.Max.X, top.Max.Y+rowH)
	ui.MarkRect("tileset.row2", row2)
	ui.Fill(c.Ops(), row2, c.Th.PanelHeader)
	ui.Fill(c.Ops(), image.Rect(row2.Min.X, row2.Max.Y-1, row2.Max.X, row2.Max.Y), c.Th.Border)
	tcombo := image.Rect(row2.Min.X+8, row2.Min.Y+8, row2.Min.X+149, row2.Min.Y+8+bs)
	typeNames := []string{"Type 0", "Type 1", "Type 5 (Terrain)"}
	typeVals := []int{0, 1, 5}
	typeSel := 0
	for i, v := range typeVals {
		if v == ed.TilesetType {
			typeSel = i
		}
	}
	a.dropdownButton(c, "tilesetType", tcombo, typeNames[typeSel], typeNames, typeSel, func(i int) {
		ed.TilesetType = typeVals[i]
		ed.Level.TilesetType = ed.TilesetType
	})
	ax := row2.Min.X + 153
	for _, spec := range []struct{ id, ico, tip string }{
		{"refreshTileset", "sync", "Refresh Tileset"},
		{"loadTileset", "folder-open", "Load Tileset"},
		{"deleteTileset", "trash", "Delete Tileset"},
	} {
		if c.Button(a.bs(spec.id), image.Rect(ax, row2.Min.Y+8, ax+bs, row2.Min.Y+8+bs), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: assets.IconTinted(spec.ico, 32, c.Th.Text), IconSize: 16, Tooltip: spec.tip}) {
			switch spec.id {
			case "refreshTileset":
				a.refreshTileset(ed)
			case "loadTileset":
				a.pickFile(func(name string, data []byte) { a.addTilesetFile(ed, name, data) }, ".png", ".gif")
			default:
				a.deleteTileset(ed)
			}
		}
		ax += bs + 4
	}

	selH := c.Gtx.Metric.Dp(unit.Dp(37))
	selBar := image.Rect(r.Min.X, r.Max.Y-selH, r.Max.X, r.Max.Y)
	ui.MarkRect("tileset.selbar", selBar)
	palette := image.Rect(r.Min.X+4, row2.Max.Y+4, r.Max.X-4, selBar.Min.Y-4)
	ui.MarkRect("tileset.palette", palette)
	a.drawTilesetPalette(c, palette, ed)
	ui.Fill(c.Ops(), selBar, c.Th.PanelHeader)
	ui.Fill(c.Ops(), image.Rect(selBar.Min.X, selBar.Min.Y, selBar.Max.X, selBar.Min.Y+1), c.Th.Border)
	if c.Button(a.bs("tilesetEdit"), image.Rect(selBar.Min.X+2, selBar.Min.Y+2, selBar.Min.X+34, selBar.Min.Y+34), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: assets.IconTinted("th", 32, iconWhite), IconSize: 16, Tooltip: "Tile Definitions"}) {
		a.tsDlg = &tilesetDialog{ed: ed, sel: -1, script: -1}
	}
	zr := image.Rect(selBar.Min.X+42, selBar.Min.Y+14, selBar.Min.X+172, selBar.Min.Y+22)
	shown := math.Min(a.tilesetZoom, 4)
	if z := c.Slider(&a.tilesetZoomSlider, zr, shown, 1, 4); z != shown {
		a.tilesetZoom = math.Round(z*2) / 2
	}
	c.Text(image.Rect(selBar.Min.X+180, selBar.Min.Y+9, selBar.Min.X+214, selBar.Min.Y+27), fmt.Sprintf("%gx", a.tilesetZoom), c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	// Selected tile preview with swap control.
	box := image.Rect(selBar.Max.X-44, selBar.Min.Y+2, selBar.Max.X-2, selBar.Min.Y+34)
	ui.Fill(c.Ops(), box, c.Th.InputBg)
	ui.Stroke(c.Ops(), box, 1, c.Th.Border)
	primary := image.Rect(box.Min.X+22, box.Min.Y+4, box.Min.X+38, box.Min.Y+20)
	ui.MarkRect("tileset.previewPrimary", primary)
	ed.TilePreview(c, primary, ed.Primary)
	priInfo, priReg := a.area("tilesetPrimary").Update(c.Gtx, primary, pointer.CursorPointer)
	priReg()
	if priInfo.Double {
		ed.Primary = 0
		ed.Selected = 0
		a.paletteSel = image.Rect(0, 0, 1, 1)
		a.status = "Primary tile reset"
	}
	secondary := image.Rect(box.Min.X+4, box.Min.Y+12, box.Min.X+20, box.Min.Y+28)
	ui.MarkRect("tileset.previewSecondary", secondary)
	ed.TilePreview(c, secondary, ed.Secondary)
	secInfo, secReg := a.area("tilesetSecondary").Update(c.Gtx, secondary, pointer.CursorPointer)
	secReg()
	if secInfo.Double {
		ed.Secondary = 0
		a.status = "Secondary tile reset"
	} else if secInfo.Clicked {
		a.swapSelectedTiles(ed)
	}
	sw := image.Rect(box.Max.X-15, box.Max.Y-15, box.Max.X-1, box.Max.Y-1)
	sinfo, sreg := a.area("tilesetSwap").Update(c.Gtx, sw, pointer.CursorPointer)
	ui.Fill(c.Ops(), sw, color.NRGBA{R: 0x2a, G: 0x2a, B: 0x2a, A: 0xdd})
	c.TextMid(sw, "\u21c5", 10, c.Th.Text, ui.AlignCenter)
	sreg()
	if sinfo.Clicked {
		a.swapSelectedTiles(ed)
	}
}

func (a *App) swapSelectedTiles(ed *level.Editor) {
	if ed == nil {
		return
	}
	if ed.Primary < 0 {
		ed.Primary = 0
	}
	if ed.Secondary < 0 {
		ed.Secondary = 0
	}
	ed.Primary, ed.Secondary = ed.Secondary, ed.Primary
	ed.Selected = ed.Primary
	if ed.Tileset != nil {
		cols := ed.TileColumns()
		col, row := ed.Primary%cols, ed.Primary/cols
		a.paletteSel = image.Rect(col, row, col+1, row+1)
	}
	a.status = "Swapped primary/secondary tile"
}

func (a *App) drawTilesetPalette(c *ui.Context, r image.Rectangle, ed *level.Editor) {
	if ed.Tileset == nil {
		return
	}
	a.paletteRect = r
	ui.Fill(c.Ops(), r, c.Th.InputBg)
	cellPx := max(1, int(16*a.tilesetZoom))
	tsW := ed.Tileset.Bounds().Dx() * cellPx / 16
	tsH := ed.Tileset.Bounds().Dy() * cellPx / 16
	maxX := tsW - r.Dx()
	maxY := tsH - r.Dy()
	if maxX < 0 {
		maxX = 0
	}
	if maxY < 0 {
		maxY = 0
	}
	info, reg := a.area("tilesetPalette").Update(c.Gtx, r, pointer.CursorPointer)
	if delta := info.Scroll.X + info.Scroll.Y; delta != 0 {
		switch {
		case info.Ctrl:
			a.stepTilesetZoom(delta)
		case info.Shift || info.Alt:
			a.tilesetScroll += delta
		default:
			a.tilesetHScroll += delta
		}
	}
	cols := max(1, ed.Tileset.Bounds().Dx()/16)
	rows := max(1, ed.Tileset.Bounds().Dy()/16)
	tileAt := func(local image.Point) (int, int, bool) {
		col := (local.X + a.tilesetHScroll) / max(1, cellPx)
		row := (local.Y + a.tilesetScroll) / max(1, cellPx)
		if col < 0 || row < 0 || col >= cols || row >= rows {
			return 0, 0, false
		}
		return col, row, true
	}
	if info.RightClick {
		if col, row, ok := tileAt(info.Position); ok {
			ed.Secondary = row*ed.TileColumns() + col
			a.status = "Secondary tile " + strconv.Itoa(ed.Secondary)
		}
	}
	syncSelection := func(col0, row0, col1, row1 int) {
		if col0 > col1 {
			col0, col1 = col1, col0
		}
		if row0 > row1 {
			row0, row1 = row1, row0
		}
		col0 = clamp(col0, 0, cols-1)
		col1 = clamp(col1, 0, cols-1)
		row0 = clamp(row0, 0, rows-1)
		row1 = clamp(row1, 0, rows-1)
		a.paletteSel = image.Rect(col0, row0, col1+1, row1+1)
		ed.Selected = row0*ed.TileColumns() + col0
		ed.BrushW = col1 - col0 + 1
		ed.BrushH = row1 - row0 + 1
	}
	if info.Pressed && info.Button == pointer.ButtonPrimary && !a.paletteDragging && !a.paletteDragFrom {
		a.stampArmed = false
		if col, row, ok := tileAt(info.Position); ok {
			inSel := !a.paletteSel.Empty() && image.Pt(col, row).In(a.paletteSel)
			if inSel {
				a.paletteDragFrom = true
				a.paletteDragMoved = false
				a.paletteDragging = false
				a.paletteDragStart, a.paletteKeep = image.Pt(col, row), a.paletteSel
			} else {
				a.paletteDragFrom = false
				a.paletteDragging = true
				a.paletteDragStart, a.paletteKeep = image.Pt(col, row), image.Rectangle{}
				syncSelection(col, row, col, row)
			}
		}
	}
	if info.Double {
		if col, row, ok := tileAt(info.Position); ok {
			ed.Primary = row*ed.TileColumns() + col
			a.paletteSel = image.Rect(col, row, col+1, row+1)
			a.status = "Primary tile " + strconv.Itoa(ed.Primary)
		}
	}
	if info.Dragging {
		if !a.paletteKeep.Empty() && (a.paletteDragFrom || a.paletteDragging) {
			if col, row, ok := tileAt(info.Position); !info.Position.Add(r.Min).In(r) {
				if a.paletteDragging {
					syncSelection(a.paletteKeep.Min.X, a.paletteKeep.Min.Y, a.paletteKeep.Max.X-1, a.paletteKeep.Max.Y-1)
				}
				a.paletteDragFrom, a.paletteDragMoved, a.paletteDragging = true, true, false
			} else if ok && a.paletteDragFrom && !a.paletteDragMoved && image.Pt(col, row) != a.paletteDragStart {
				a.paletteDragFrom, a.paletteDragging = false, true
			}
		}
		if a.paletteDragFrom {
			a.paletteDragPos = info.Position.Add(r.Min)
		}
		if a.paletteDragging {
			if col, row, ok := tileAt(info.Position); ok {
				syncSelection(a.paletteDragStart.X, a.paletteDragStart.Y, col, row)
			}
		}
	}
	if info.Released {
		if a.paletteDragging {
			a.paletteDragging = false
			a.stampArmed = true
			a.paletteDragPos = info.Position.Add(r.Min)
			a.status = fmt.Sprintf("%dx%d tiles selected - click the level to place", ed.BrushW, ed.BrushH)
		} else if a.paletteDragFrom && !a.paletteSel.Empty() {
			abs := info.Position.Add(r.Min)
			a.paletteDragPos, a.stampArmed = abs, true
			a.status = fmt.Sprintf("%dx%d tiles selected - click the level to place", ed.BrushW, ed.BrushH)
			if a.paletteDragMoved && abs.In(a.canvasRect) {
				if tx, ty, ok := ed.SelectedTileCoords(abs.X-a.canvasRect.Min.X, abs.Y-a.canvasRect.Min.Y); ok {
					ed.Snapshot()
					ed.Paint(tx, ty, ed.Selected)
					a.status = fmt.Sprintf("Placed %dx%d tiles", ed.BrushW, ed.BrushH)
					a.stampArmed = false
				}
			}
		}
		a.paletteDragFrom = false
		a.paletteDragMoved = false
	}
	if info.Clicked && !a.paletteDragging && a.paletteSel.Dx() == 1 && a.paletteSel.Dy() == 1 && !a.stampArmed {
		if ed.Tool == level.ToolDraw {
			a.status = fmt.Sprintf("Tile %d selected", ed.Selected)
		} else {
			a.status = fmt.Sprintf("Tile %d selected - click the level to place", ed.Selected)
		}
	}
	if a.paletteSel.Empty() {
		col, row := ed.Selected%ed.TileColumns(), ed.Selected/ed.TileColumns()
		a.paletteSel = image.Rect(col, row, col+1, row+1)
	}
	if a.tilesetScroll > maxY {
		a.tilesetScroll = maxY
	}
	if a.tilesetScroll < 0 {
		a.tilesetScroll = 0
	}
	if a.tilesetHScroll > maxX {
		a.tilesetHScroll = maxX
	}
	if a.tilesetHScroll < 0 {
		a.tilesetHScroll = 0
	}
	ui.WithClip(c.Ops(), r, func() {
		ox := r.Min.X - a.tilesetHScroll
		oy := r.Min.Y - a.tilesetScroll
		ui.DrawImage(c.Ops(), ed.Tileset, image.Rect(ox, oy, ox+tsW, oy+tsH), true)
		markRect := func(sel image.Rectangle, col color.NRGBA, w int) {
			if sel.Empty() {
				return
			}
			mr := image.Rect(ox+sel.Min.X*cellPx, oy+sel.Min.Y*cellPx, ox+sel.Max.X*cellPx, oy+sel.Max.Y*cellPx)
			if mr.Overlaps(r) {
				ui.Stroke(c.Ops(), mr, w, col)
			}
		}
		if info.Hover {
			if hc, hr, ok := tileAt(info.Position); ok {
				markRect(image.Rect(hc, hr, hc+1, hr+1), color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 90}, 1)
			}
		}
		markRect(a.paletteSel, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 230}, 2)
		markRect(a.paletteSel, color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 200}, 1)
	})
	reg()
	if maxY > 0 {
		a.tilesetScroll = clamp(c.Scrollbar(a.bs("tilesetVSB"), image.Rect(r.Max.X-7, r.Min.Y, r.Max.X, r.Max.Y), a.tilesetScroll, tsH, r.Dy()), 0, maxY)
	}
	if maxX > 0 {
		a.tilesetHScroll = clamp(c.ScrollbarH(a.bs("tilesetHSB"), image.Rect(r.Min.X, r.Max.Y-7, r.Max.X, r.Max.Y), a.tilesetHScroll, tsW, r.Dx()), 0, maxX)
	}
}

func (a *App) stepTilesetZoom(delta int) {
	factors := []float64{1, 2, 3, 4, 6, 8}
	next := a.tilesetZoom
	for i := range factors {
		if delta < 0 && factors[i] > a.tilesetZoom {
			next = factors[i]
			break
		}
		if v := factors[len(factors)-1-i]; delta > 0 && v < a.tilesetZoom {
			next = v
			break
		}
	}
	a.tilesetZoom = next
}

func (a *App) drawBuiltInPanel(c *ui.Context, r image.Rectangle, ed *level.Editor) {
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	group := image.Rect(r.Min.X+16, r.Min.Y+16, r.Min.X+16+233, r.Min.Y+16+275)
	ui.Fill(c.Ops(), group, c.Th.Panel)
	ui.Stroke(c.Ops(), group, 1, c.Th.Border)
	c.Text(image.Rect(group.Min.X+9, group.Min.Y+9, group.Max.X-8, group.Min.Y+27), "Built-In Objects", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	y := group.Min.Y + 35
	gw := 106
	gh := 79
	gap := 4
	objs := []struct {
		id, label, img string
	}{
		{"placeBaddy", "Baddy", "baddy.png"},
		{"placeNPC", "NPC", "npc.png"},
		{"placeCharacter", "Character", "no.png"},
		{"placeChest", "Chest", "chest.png"},
		{"placeSign", "Sign", "sign.png"},
		{"placeLink", "Link", ""},
	}
	for i, o := range objs {
		col := i % 2
		row := i / 2
		h := gh
		if row > 0 {
			h = 68
		}
		br := image.Rect(group.Min.X+9+col*(gw+gap), y+row*(gh+gap), group.Min.X+9+col*(gw+gap)+gw, y+row*(gh+gap)+h)
		active := a.pendingBuiltin == o.id
		blocked, dimmed := zeldaBlocked(ed, o.id), float32(1)
		if blocked && o.id != "placeCharacter" {
			dimmed = 0.35
		}
		if c.Button(a.bs(o.id), br, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Active: active, ActiveFill: color.NRGBA{R: 0x2a, G: 0x4a, B: 0x6a, A: 0xff}, Disabled: blocked}) && !blocked {
			a.dropOrArm(ed, o.id, a.bs(o.id).Area.LastPos(), o.label)
		}
		img, err := assets.Image("images/" + o.img)
		var src image.Rectangle
		size := image.Pt(22, 22)
		switch {
		case o.id == "placeCharacter":
			if img, src, _ = level.Opponent(level.OpponentCharacter); !src.Empty() {
				size.X = 22 * src.Dx() / src.Dy()
			}
		case o.id == "placeLink":
			img, size = a.icon("arrow-right", iconWhite), image.Pt(16, 16)
		case err == nil:
			if src = img.Bounds(); o.id == "placeBaddy" {
				size.Y = 22 * src.Dy() / src.Dx()
			}
		}
		top := br.Min.Y + (br.Dy()-size.Y-4-16)/2
		icon := image.Rect(0, 0, size.X, size.Y).Add(image.Pt(br.Min.X+(br.Dx()-size.X)/2, top))
		ui.MarkRect(o.id+".icon", icon)
		ui.WithOpacity(c.Ops(), dimmed, func() {
			switch {
			case img == nil:
			case o.id == "placeLink":
				ui.DrawIcon(c.Ops(), img, icon)
			case o.id == "placeCharacter":
				ui.DrawSubImage(c.Ops(), img, src, icon, true)
			default:
				ui.DrawImage(c.Ops(), img, icon, true)
			}
			c.TextMid(image.Rect(br.Min.X, icon.Max.Y+4, br.Max.X, icon.Max.Y+20), o.label, c.Metrics.BodySize, c.Th.Text, ui.AlignCenter)
		})
	}
	ui.MarkRect("builtin.group", group)
	var npcs []int
	for i, o := range ed.Level.Objects {
		if o.Type == levelfmt.ObjNPC {
			npcs = append(npcs, i)
		}
	}
	rowH := dp(20)
	listH := min(max(1, len(npcs))*rowH, max(rowH, min(dp(200)-dp(23), r.Max.Y-group.Max.Y-dp(8)-dp(36+23+10))))
	npcGroup := image.Rect(group.Min.X, group.Max.Y+dp(8), group.Max.X, group.Max.Y+dp(8)+dp(36+23+10)+listH)
	ui.MarkRect("builtin.npcGroup", npcGroup)
	ui.Fill(c.Ops(), npcGroup, c.Th.Panel)
	ui.Stroke(c.Ops(), npcGroup, 1, c.Th.Border)
	npcTitle := image.Rect(npcGroup.Min.X+9, npcGroup.Min.Y+11, npcGroup.Max.X-49, npcGroup.Min.Y+29)
	ui.MarkRect("builtin.npcTitle", npcTitle)
	c.Text(npcTitle, "NPCs in Level", c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	refresh := image.Rect(npcGroup.Max.X-43, npcGroup.Min.Y+9, npcGroup.Max.X-9, npcGroup.Min.Y+31)
	ui.MarkRect("builtin.npcRefresh", refresh)
	if c.Button(a.bs("refreshNPCList"), refresh, "", ui.ButtonOptions{Kind: ui.ButtonSmall, Icon: a.icon("sync", iconWhite), IconSize: 12, Tooltip: "Refresh"}) {
		a.status = "Refreshed NPC list"
	}
	table := image.Rect(npcGroup.Min.X+10, npcGroup.Min.Y+36, npcGroup.Max.X-10, npcGroup.Min.Y+59)
	ui.MarkRect("builtin.npcTable", table)
	ui.Fill(c.Ops(), table, c.Th.PanelHeader)
	ui.Stroke(c.Ops(), table, 1, c.Th.Border)
	xs := []int{table.Min.X + 6, table.Min.X + 59, table.Min.X + 111}
	for i, h := range []string{"X", "Y", "Image"} {
		c.TextMid(image.Rect(xs[i], table.Min.Y, table.Max.X-3, table.Max.Y), h, c.Metrics.SmallSize, c.Th.TextDim, ui.AlignStart)
	}
	list := image.Rect(table.Min.X, table.Max.Y, table.Max.X, table.Max.Y+listH)
	ui.MarkRect("builtin.npcList", list)
	ui.Fill(c.Ops(), list, c.Th.PanelDark)
	ui.Stroke(c.Ops(), list, 1, c.Th.Border)
	if len(npcs) == 0 {
		c.TextMid(image.Rect(xs[0], list.Min.Y, list.Max.X-3, list.Max.Y), "No NPCs", c.Metrics.SmallSize, c.Th.TextDim, ui.AlignStart)
		return
	}
	maxScroll := max(0, len(npcs)*rowH-listH)
	delta, wheel := a.area("npcList.scroll").UpdateScroll(c.Gtx, list)
	a.npcScroll = clamp(a.npcScroll+delta, 0, maxScroll)
	ui.WithClip(c.Ops(), list, func() {
		for n, i := range npcs {
			o := ed.Level.Objects[i]
			row := image.Rect(list.Min.X, list.Min.Y+n*rowH-a.npcScroll, list.Max.X, list.Min.Y+(n+1)*rowH-a.npcScroll)
			if row.Max.Y <= list.Min.Y || row.Min.Y >= list.Max.Y {
				continue
			}
			info, reg := a.area(fmt.Sprintf("npcRow%d", i)).Update(c.Gtx, row.Intersect(list), pointer.CursorPointer)
			if a.selectedObject == i {
				ui.Fill(c.Ops(), row, color.NRGBA{R: 0x2a, G: 0x4a, B: 0x6a, A: 0xff})
			}
			c.TextMid(image.Rect(xs[0], row.Min.Y, xs[1]-3, row.Max.Y), fmt.Sprintf("%g", o.X), c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
			c.TextMid(image.Rect(xs[1], row.Min.Y, xs[2]-3, row.Max.Y), fmt.Sprintf("%g", o.Y), c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
			ui.WithClip(c.Ops(), image.Rect(xs[2], row.Min.Y, list.Max.X-3, row.Max.Y), func() {
				c.TextMid(image.Rect(xs[2], row.Min.Y, xs[2]+2000, row.Max.Y), o.Image, c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
			})
			if info.Clicked {
				z := ed.Scale()
				a.selectedObject, a.selectedObjects = i, map[int]bool{i: true}
				at := ed.Placed(o)
				ed.PanX, ed.PanY = a.canvasRect.Dx()/2-level.Scaled(int(at.X*16), z), a.canvasRect.Dy()/2-level.Scaled(int(at.Y*16), z)
			}
			if info.Double && a.active >= 0 && a.active < len(a.docs) {
				a.openNPCEditor(a.docs[a.active], i)
			}
			reg()
		}
	})
	wheel()
	if maxScroll > 0 {
		a.npcScroll = clamp(c.Scrollbar(a.bs("npcListBar"), image.Rect(list.Max.X-7, list.Min.Y, list.Max.X, list.Max.Y), a.npcScroll, len(npcs)*rowH, listH), 0, maxScroll)
	}
}

func (a *App) drawLayersPanel(c *ui.Context, r image.Rectangle, ed *level.Editor) {
	top := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+35)
	ui.MarkRect("layers.toolbar", top)
	ui.Fill(c.Ops(), top, c.Th.PanelHeader)
	ui.Fill(c.Ops(), image.Rect(top.Min.X, top.Max.Y-1, top.Max.X, top.Max.Y), c.Th.Border)
	addR := image.Rect(top.Min.X+6, top.Min.Y+5, top.Min.X+50, top.Min.Y+29)
	delR := image.Rect(top.Min.X+54, top.Min.Y+5, top.Min.X+113, top.Min.Y+29)
	ui.MarkRect("layers.add", addR)
	ui.MarkRect("layers.delete", delR)
	if c.Button(a.bs("addLayer"), addR, "Add", ui.ButtonOptions{Kind: ui.ButtonSmall}) {
		ed.Level.Layers = append(ed.Level.Layers, ed.Level.NewLayer())
		ed.Layer = len(ed.Level.Layers) - 1
		ed.Dirty = true
		ed.Touch()
	}
	if c.Button(a.bs("deleteLayer"), delR, "Delete", ui.ButtonOptions{Kind: ui.ButtonSmall}) {
		if len(ed.Level.Layers) > 1 && ed.Layer >= 0 && ed.Layer < len(ed.Level.Layers) {
			li := ed.Layer
			ed.Level.Layers = append(ed.Level.Layers[:li], ed.Level.Layers[li+1:]...)
			if ed.Layer >= len(ed.Level.Layers) {
				ed.Layer = len(ed.Level.Layers) - 1
			}
			ed.Dirty = true
			ed.Touch()
		}
	}
	list := image.Rect(r.Min.X, top.Max.Y, r.Max.X, r.Max.Y)
	ui.Fill(c.Ops(), list, c.Th.Panel)
	ui.MarkRect("layers.list", list)
	content := image.Rect(list.Min.X+4, list.Min.Y+4, list.Max.X-4, list.Max.Y-4)
	rowH := 78
	rowsH := len(ed.Level.Layers)*rowH + max(0, len(ed.Level.Layers)-1)*3
	maxScroll := rowsH - content.Dy()
	if maxScroll < 0 {
		maxScroll = 0
	}
	a.layersMax = maxScroll
	a.layersArea = content
	info, reg := a.area("layersList").Update(c.Gtx, content, pointer.CursorDefault)
	if info.Scroll.Y != 0 {
		a.layersScroll.Offset += info.Scroll.Y
	}
	reg()
	a.layersScroll.Clamp(maxScroll)
	y := content.Min.Y - a.layersScroll.Offset
	defer a.scrollBar(c, "layersBar", image.Rect(content.Min.X, content.Min.Y, list.Max.X, content.Max.Y), &a.layersScroll.Offset, rowsH)
	if preview := (thumbSource{ed, ed.Revision()}); a.thumbsFor != preview || len(a.thumbs) != len(ed.Level.Layers) {
		a.thumbsFor, a.thumbs = preview, a.thumbs[:0]
		for i := range ed.Level.Layers {
			a.thumbs = append(a.thumbs, paint.NewImageOp(ed.LayerThumb(i)))
		}
	}
	for i := 0; i < len(ed.Level.Layers); i++ {
		row := image.Rect(content.Min.X, y, content.Max.X, y+rowH)
		ui.MarkRect(fmt.Sprintf("layers.row:%d", i), row)
		if row.Overlaps(content) {
			ri, rreg := a.area(fmt.Sprintf("layer:%d", i)).Update(c.Gtx, row, pointer.CursorPointer)
			if ri.Scroll.Y != 0 {
				a.layersScroll.Offset += ri.Scroll.Y
				if a.layersScroll.Offset < 0 {
					a.layersScroll.Offset = 0
				}
				if a.layersScroll.Offset > maxScroll {
					a.layersScroll.Offset = maxScroll
				}
			}
			if i == ed.Layer {
				ui.Fill(c.Ops(), row, color.NRGBA{R: 0x1e, G: 0x3a, B: 0x5f, A: 0xff})
				ui.Stroke(c.Ops(), row, 1, color.NRGBA{R: 0x44, G: 0x72, B: 0xc4, A: 0xff})
			} else {
				ui.Fill(c.Ops(), row, c.Th.Panel)
				ui.Stroke(c.Ops(), row, 1, c.Th.Border)
			}
			box := image.Rect(row.Min.X+7, row.Min.Y+(rowH-13+1)/2, row.Min.X+20, row.Min.Y+(rowH-13+1)/2+13)
			ui.MarkRect(fmt.Sprintf("layers.vis:%d", i), box)
			if i < len(ed.Visible) && ed.Visible[i] {
				ui.Fill(c.Ops(), box, color.NRGBA{R: 0x00, G: 0x75, B: 0xff, A: 0xff})
				ui.CheckMark(c.Ops(), box, iconWhite)
			} else {
				ui.Fill(c.Ops(), box, c.Th.InputBg)
				ui.Stroke(c.Ops(), box, 1, c.Th.BorderHover)
			}
			thumb := image.Rect(row.Min.X+26, row.Min.Y+6, row.Min.X+92, row.Min.Y+72)
			ui.MarkRect(fmt.Sprintf("layers.thumb:%d", i), thumb)
			ui.Fill(c.Ops(), thumb, c.Th.PanelDark)
			if i < len(a.thumbs) {
				ui.DrawImageOp(c.Ops(), a.thumbs[i], image.Rect(0, 0, 64, 64), thumb.Inset(1), true)
			}
			ui.Stroke(c.Ops(), thumb, 1, c.Th.PanelDark)
			c.TextMid(image.Rect(thumb.Max.X+6, row.Min.Y, row.Max.X-35, row.Max.Y), fmt.Sprintf("Layer %d", i), c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
			ui.MarkRect(fmt.Sprintf("layers.label:%d", i), image.Rect(thumb.Max.X+6, row.Min.Y, row.Max.X-35, row.Max.Y))
			up := image.Rect(row.Max.X-29, row.Min.Y+18, row.Max.X-7, row.Min.Y+38)
			down := image.Rect(row.Max.X-29, row.Min.Y+40, row.Max.X-7, row.Min.Y+60)
			ui.MarkRect(fmt.Sprintf("layers.up:%d", i), up)
			ui.MarkRect(fmt.Sprintf("layers.down:%d", i), down)
			if a.layerArrow(c, fmt.Sprintf("layerUp:%d", i), up, "chevron-up") {
				if i < len(ed.Level.Layers)-1 {
					ed.Level.Layers[i], ed.Level.Layers[i+1] = ed.Level.Layers[i+1], ed.Level.Layers[i]
					if ed.Layer == i {
						ed.Layer = i + 1
					} else if ed.Layer == i+1 {
						ed.Layer = i
					}
					ed.Dirty = true
					ed.Touch()
				}
			}
			if a.layerArrow(c, fmt.Sprintf("layerDown:%d", i), down, "chevron-down") {
				if i > 0 {
					ed.Level.Layers[i], ed.Level.Layers[i-1] = ed.Level.Layers[i-1], ed.Level.Layers[i]
					if ed.Layer == i {
						ed.Layer = i - 1
					} else if ed.Layer == i-1 {
						ed.Layer = i
					}
					ed.Dirty = true
					ed.Touch()
				}
			}
			if ri.Clicked {
				if ri.Position.In(box.Sub(row.Min)) {
					if i < len(ed.Visible) {
						ed.Visible[i] = !ed.Visible[i]
						ed.Touch()
					}
				} else {
					ed.Layer = i
				}
			}
			rreg()
		}
		y += rowH + 3
	}
}

func (a *App) layerArrow(c *ui.Context, id string, rect image.Rectangle, iconName string) bool {
	info, reg := a.area(id).Update(c.Gtx, rect, pointer.CursorPointer)
	fill := c.Th.PanelHeader
	if info.Hover {
		fill = c.Th.PanelRaised
	}
	ui.Fill(c.Ops(), rect, fill)
	ui.Stroke(c.Ops(), rect, 1, c.Th.Border)
	ui.DrawIcon(c.Ops(), a.icon(iconName, iconWhite), image.Rect(rect.Min.X+5, rect.Min.Y+4, rect.Max.X-5, rect.Max.Y-4))
	reg()
	return info.Clicked
}

const characterScript = `// NPC Created by Stefan Knorr
function onCreated() {
    // Initialize the attributes
    showcharacter();
    this.nick = "Bob";
    this.headimg = "head0.png";
    this.shieldimg = "shield1.png";
    this.bodyimg = "body.png";
    this.colors[0] = "orange";
    this.colors[1] = "white";
    this.colors[2] = "blue";
    this.colors[3] = "red";
    this.colors[4] = "black";
    shieldpower = 1;
    this.dir = 2;
}`

func (a *App) pendingObject(id string, x, y int) (levelfmt.Object, bool) {
	o := levelfmt.Object{X: float64(x), Y: float64(y)}
	if file, ok := strings.CutPrefix(id, "obj:"); ok {
		return libraryObject(file, x, y)
	}
	switch id {
	case "clone":
		o = a.pendingClone
		o.X, o.Y = float64(x), float64(y)
	case "placeBaddy":
		o.Type = levelfmt.ObjBaddy
	case "placeNPC":
		o.Type = levelfmt.ObjNPC
	case "placeChest":
		o.Type, o.ItemName = levelfmt.ObjChest, "greenrupee"
	case "placeSign":
		o.Type = levelfmt.ObjSign
	case "placeLink":
		o.Type, o.Width, o.Height, o.NextX, o.NextY = levelfmt.ObjLink, 2, 2, "0", "0"
	case "placeCharacter":
		o.Type, o.Code = levelfmt.ObjNPC, characterScript
	default:
		return o, false
	}
	return o, true
}

func (a *App) placeBuiltin(ed *level.Editor, id string, x, y int) {
	if zeldaBlocked(ed, id) {
		return
	}
	o, ok := a.pendingObject(id, x, y)
	if !ok {
		return
	}
	ed.Snapshot()
	for i := len(ed.Level.Objects) - 1; i >= 0; i-- {
		if at := ed.Placed(ed.Level.Objects[i]); image.Pt(x*16, y*16).In(level.ObjectBounds(at).Add(image.Pt(int(at.X*16), int(at.Y*16)))) {
			ed.Level.Objects = append(ed.Level.Objects[:i], ed.Level.Objects[i+1:]...)
			break
		}
	}
	ed.AddObject(o)
	a.selectedObject, a.selectedObjects = -1, nil
	if file, isLibrary := strings.CutPrefix(id, "obj:"); isLibrary {
		a.status = "Placed " + filepath.Base(file)
		return
	}
	if id == "clone" {
		a.status = "Placed copy"
		return
	}
	a.status = "Placed " + strings.TrimPrefix(id, "place")
	if o.Type != levelfmt.ObjNPC {
		a.openObjectEditor(ed, x, y)
	} else if a.active >= 0 && a.active < len(a.docs) {
		a.openNPCEditor(a.docs[a.active], len(ed.Level.Objects)-1)
	}
}

func objectScreenRect(ed *level.Editor, o levelfmt.Object, r image.Rectangle, z float64) image.Rectangle {
	return level.ScaledRect(objectPixelBounds(o), z).Add(ed.ObjectOrigin(o, r, z))
}

func drawObjectHighlight(c *ui.Context, ed *level.Editor, o levelfmt.Object, canvas image.Rectangle) {
	z := ed.Scale()
	area, cell := objectScreenRect(ed, o, canvas, z), level.Scaled(16, z)
	stroke, fill := color.NRGBA{R: 255, G: 105, B: 180, A: 255}, color.NRGBA{R: 255, G: 105, B: 180, A: 89}
	switch o.Type {
	case levelfmt.ObjSign:
		stroke, fill = color.NRGBA{R: 255, A: 255}, color.NRGBA{R: 255, A: 64}
	case levelfmt.ObjLink:
		stroke, fill = color.NRGBA{R: 255, G: 215, A: 255}, color.NRGBA{R: 255, G: 215, A: 64}
	}
	mark := func(r image.Rectangle) {
		ui.Fill(c.Ops(), r, fill)
		ui.Stroke(c.Ops(), r, 2, stroke)
	}
	if sh := parseNPCShape(o.Code); o.Type == levelfmt.ObjNPC && sh.kind == 2 {
		for i, v := range sh.tiles {
			if v != 0 && sh.w > 0 {
				mark(image.Rect(0, 0, cell, cell).Add(area.Min).Add(image.Pt(i%sh.w*cell, i/sh.w*cell)))
			}
		}
		return
	}
	mark(area)
	if o.Type == levelfmt.ObjLink {
		mx, my := (area.Min.X+area.Max.X)/2, (area.Min.Y+area.Max.Y)/2
		for _, p := range []image.Point{area.Min, {mx, area.Min.Y}, {area.Max.X, area.Min.Y}, {area.Max.X, my}, area.Max, {mx, area.Max.Y}, {area.Min.X, area.Max.Y}, {area.Min.X, my}} {
			handle := image.Rect(p.X-3, p.Y-3, p.X+3, p.Y+3)
			ui.Fill(c.Ops(), handle, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			ui.Stroke(c.Ops(), handle, 1, stroke)
		}
	}
}

func (a *App) objectIndexAt(ed *level.Editor, p image.Point, r image.Rectangle, z float64) int {
	reach, past := level.Scaled(2048, z), level.Scaled(128, z)
	best, near := -1, image.Rect(p.X-reach, p.Y-reach, p.X+past+1, p.Y+past+1)
	for i := len(ed.Level.Objects) - 1; i >= 0; i-- {
		if ed.ObjectOrigin(ed.Level.Objects[i], r, z).In(near) && p.In(objectScreenRect(ed, ed.Level.Objects[i], r, z)) && (best < 0 || objectRank(ed.Level.Objects[i].Type) < objectRank(ed.Level.Objects[best].Type)) {
			best = i
		}
	}
	return best
}

// objectDragPoint is the pointer in level tiles, floored to whole tiles when snap is on.
func (a *App) objectDragPoint(ed *level.Editor, p image.Point) (float64, float64) {
	x, y := ed.LevelPoint(p.X, p.Y)
	if ed.Snap {
		x, y = math.Floor(x), math.Floor(y)
	}
	return x, y
}

func (a *App) drawCanvas(c *ui.Context, r image.Rectangle, ed *level.Editor) {
	controlsH := c.Gtx.Metric.Dp(unit.Dp(31))
	canvas := image.Rect(r.Min.X, r.Min.Y+1, r.Max.X, r.Max.Y-controlsH)
	a.canvasRect = canvas
	ui.MarkRect("canvas", canvas)
	if ed.CenterPending {
		ed.CenterView(canvas.Dx(), canvas.Dy())
		ed.CenterPending = false
	}
	bypass := a.playMode && a.playBypass && ed == a.playingLevel
	if bypass {
		a.stepPlay(c, ed)
		defer func(x, y int) { ed.PanX, ed.PanY = x, y }(ed.PanX, ed.PanY)
		ed.PanX, ed.PanY = canvas.Dx()/2-level.Scaled(int(a.playX), ed.Scale()), canvas.Dy()/2-level.Scaled(int(a.playY), ed.Scale())
	}
	ui.Fill(c.Ops(), canvas, a.voidColor)

	info, reg := a.canvasArea.Update(c.Gtx, canvas, pointer.CursorDefault)
	ci := info
	if info.Hover {
		tx, ty, ok := ed.SelectedTileCoords(info.Position.X, info.Position.Y)
		a.hoverTileX, a.hoverTileY, a.hoverTileOK = tx, ty, ok
		if a.stampArmed {
			a.paletteDragPos = info.Position.Add(canvas.Min)
		}
	}
	if info.Scroll.Y != 0 {
		ed.ZoomAt(sign(info.Scroll.Y), info.Position.X, info.Position.Y)
	}
	cancelled := info.RightClick && (a.stampArmed || a.pendingBuiltin != "")
	if cancelled {
		a.stampArmed, a.pendingBuiltin = false, ""
		a.status = "Placement cancelled"
		info.RightClick = false
	}
	if info.Started {
		a.placedPress = false
	}
	if info.PanStarted {
		pan := info.Button != pointer.ButtonSecondary
		if !pan && !cancelled && (a.linkPick == nil || a.active < 0 || a.linkPick.owner != a.docs[a.active]) {
			pan = a.rightPressLevel(ed, canvas, info)
		}
		if pan {
			a.panning = true
			a.panStart = info.Position
			a.panBaseX, a.panBaseY = ed.PanX, ed.PanY
		}
	}
	if info.Panning && a.panning {
		ed.PanX = a.panBaseX + info.Position.X - a.panStart.X
		ed.PanY = a.panBaseY + info.Position.Y - a.panStart.Y
	}
	if info.PanReleased {
		a.panning = false
		if a.floatEd != nil {
			a.movingSel = false
		}
	}
	if a.linkPick != nil && a.active >= 0 && a.active < len(a.docs) && a.linkPick.owner == a.docs[a.active] {
		a.handleLinkPickCanvas(ed, canvas, info)
		info = ui.ClickInfo{}
	}
	if ed.Tool == level.ToolTerrain && info.Button != pointer.ButtonTertiary {
		a.terrainInput(ed, info)
		info = ui.ClickInfo{}
	}
	if (info.Pressed || info.Started) && !a.placedPress {
		c.Gtx.Execute(key.FocusCmd{Tag: a})
		c.Gtx.Execute(key.SoftKeyboardCmd{Show: true})
		tx, ty, ok := ed.SelectedTileCoords(info.Position.X, info.Position.Y)
		if ok {
			a.hoverTileX, a.hoverTileY = tx, ty
			a.canvasConsumed = false
			if a.stampArmed && (ed.Tool != level.ToolSelect || ed.Tileset != nil && !a.grabsSelection(ed, info.Position, tx, ty) && a.objectIndexAt(ed, info.Position.Add(canvas.Min), canvas, ed.Scale()) < 0) {
				if ed.Tool == level.ToolSelect {
					a.startFloatingStamp(ed, tx, ty)
				} else {
					ed.Snapshot()
					ed.Paint(tx, ty, ed.Selected)
					a.painting, a.stamping = true, true
					a.lastPaintX, a.lastPaintY = tx, ty
					a.status = fmt.Sprintf("Placed %dx%d tiles", ed.BrushW, ed.BrushH)
				}
				a.canvasConsumed, a.placedPress = true, true
			} else if a.pendingBuiltin != "" {
				a.placeBuiltin(ed, a.pendingBuiltin, tx, ty)
				a.pendingBuiltin = ""
				a.canvasConsumed, a.placedPress = true, true
			} else if ed.Tool == level.ToolSelect && info.Started {
				abs := info.Position.Add(canvas.Min)
				if idx := a.objectIndexAt(ed, abs, canvas, ed.Scale()); idx >= 0 {
					kept := true
					if info.Shift || info.Ctrl {
						if a.selectedObjects == nil {
							a.selectedObjects = map[int]bool{}
						}
						if a.selectedObjects[idx] {
							delete(a.selectedObjects, idx)
							kept = false
							if a.selectedObject == idx {
								a.selectedObject = -1
							}
						} else {
							a.selectedObjects[idx] = true
						}
					} else if !a.selectedObjects[idx] {
						a.selectedObjects = map[int]bool{idx: true}
					}
					if kept {
						a.selectedObjects[idx] = true
						a.selectedObject = idx
						a.objDragActive = true
						a.objDragAnchor = idx
						a.objDragMoved = false
						rawX, rawY := a.objectDragPoint(ed, info.Position)
						a.objDragPress = abs
						obj := ed.Level.Objects[idx]
						a.objDragOff = [2]float64{rawX - obj.X, rawY - obj.Y}
						a.objDragStart = map[int][2]float64{}
						for i := range a.selectedObjects {
							if i >= 0 && i < len(ed.Level.Objects) {
								o := ed.Level.Objects[i]
								a.objDragStart[i] = [2]float64{o.X, o.Y}
							}
						}
					}
					a.selection.Active = false
					a.canvasConsumed, a.placedPress = true, true
					a.status = "Selected object"
				} else {
					a.selectedObject = -1
					a.selectedObjects = nil
					if len(ed.Level.Objects) > 0 {
						a.status = fmt.Sprintf("no object at %v rect %v", abs, objectScreenRect(ed, ed.Level.Objects[0], canvas, ed.Scale()))
					}
				}
			}
			if !a.canvasConsumed {
				switch ed.Tool {
				case level.ToolDraw:
					if !a.painting {
						ed.Snapshot()
						a.painting = true
						a.lastPaintX, a.lastPaintY = -999, -999
					}
					if tx != a.lastPaintX || ty != a.lastPaintY {
						ed.Paint(tx, ty, ed.Selected)
						a.lastPaintX, a.lastPaintY = tx, ty
					}
				case level.ToolEraser:
					if !a.painting {
						ed.Snapshot()
						a.painting = true
						a.lastPaintX, a.lastPaintY = -999, -999
					}
					if tx != a.lastPaintX || ty != a.lastPaintY {
						ed.Erase(tx, ty)
						a.lastPaintX, a.lastPaintY = tx, ty
					}
				case level.ToolSelect:
					if !a.selecting {
						if h := a.selectionHandleAt(ed, info.Position.X, info.Position.Y); h != 0 {
							a.selecting = true
							a.resizingSel = true
							a.resizeHandle = h
							a.resizeStartTX, a.resizeStartTY = tx, ty
							a.resizeSelX1, a.resizeSelY1 = a.selection.X1, a.selection.Y1
							a.resizeSelX2, a.resizeSelY2 = a.selection.X2, a.selection.Y2
							if a.floatEd == nil {
								a.captureMoveTiles(ed)
							}
							a.resizeOrig = append([]int(nil), a.moveTiles...)
							a.resizeOW, a.resizeOH = a.moveW, a.moveH
							a.canvasConsumed = true
						} else {
							x1, y1, x2, y2 := a.selection.Normalized()
							if a.selection.Active && tx >= x1 && tx <= x2 && ty >= y1 && ty <= y2 {
								a.selecting = true
								a.movingSel = true
								a.moveStartX, a.moveStartY = tx, ty
								a.moveSelX1, a.moveSelY1 = a.selection.X1, a.selection.Y1
								a.moveSelX2, a.moveSelY2 = a.selection.X2, a.selection.Y2
								if a.floatEd == nil {
									a.captureMoveTiles(ed)
								}
								a.canvasConsumed = true
							} else {
								a.commitFloatingStamp()
								a.selecting = true
								a.pendingSel = true
								a.pendingSelX, a.pendingSelY = tx, ty
								a.pendingMouse = info.Position
								a.selection = level.Selection{}
								a.moveTiles = nil
								a.resizeOrig = nil
							}
						}
					} else if !a.movingSel && !a.resizingSel {
						a.selection.X2, a.selection.Y2 = tx, ty
					}
				case level.ToolFill:
					if !a.painting {
						ed.Snapshot()
						a.painting = true
						ed.Fill(tx, ty, ed.Selected)
					}
				}
			}
		}
	}
	if moved := info.Position.Add(canvas.Min).Sub(a.objDragPress); (info.Dragging || info.Pressed) && a.objDragActive && len(a.objDragStart) > 0 && (a.objDragMoved || absInt(moved.X)+absInt(moved.Y) >= c.Gtx.Metric.Dp(unit.Dp(4))) {
		anchor := a.objDragStart[a.objDragAnchor]
		rawX, rawY := a.objectDragPoint(ed, info.Position)
		nx, ny := rawX-a.objDragOff[0], rawY-a.objDragOff[1]
		if ed.Snap {
			nx, ny = math.Round(nx), math.Round(ny)
		}
		dx, dy := nx-anchor[0], ny-anchor[1]
		minX, maxX := anchor[0], anchor[0]
		minY, maxY := anchor[1], anchor[1]
		for _, st := range a.objDragStart {
			minX = math.Min(minX, st[0])
			maxX = math.Max(maxX, st[0])
			minY = math.Min(minY, st[1])
			maxY = math.Max(maxY, st[1])
		}
		dx = math.Max(-minX, math.Min(float64(ed.Level.Width-1)-maxX, dx))
		dy = math.Max(-minY, math.Min(float64(ed.Level.Height-1)-maxY, dy))
		if dx != 0 || dy != 0 {
			if !a.objDragMoved {
				ed.Snapshot()
				a.objDragMoved = true
			}
			for i, st := range a.objDragStart {
				if i >= 0 && i < len(ed.Level.Objects) {
					ed.Level.Objects[i].X = st[0] + dx
					ed.Level.Objects[i].Y = st[1] + dy
				}
			}
			ed.Dirty = true
			ed.Touch()
		}
	}
	if info.Released && a.objDragActive {
		if a.objDragMoved {
			a.status = "Moved objects"
		}
		a.objDragActive = false
		a.objDragStart = nil
	}
	if info.Dragging && info.Button == pointer.ButtonTertiary {
		ed.PanX += info.DragDelta.X
		ed.PanY += info.DragDelta.Y
	}
	if info.Dragging && a.painting {
		if tx, ty, ok := ed.SelectedTileCoords(info.Position.X, info.Position.Y); ok {
			tool := ed.Tool
			if a.stamping {
				tool = level.ToolDraw
			}
			switch tool {
			case level.ToolDraw:
				if tx != a.lastPaintX || ty != a.lastPaintY {
					ed.Paint(tx, ty, ed.Selected)
					a.lastPaintX, a.lastPaintY = tx, ty
				}
			case level.ToolEraser:
				if tx != a.lastPaintX || ty != a.lastPaintY {
					ed.Erase(tx, ty)
					a.lastPaintX, a.lastPaintY = tx, ty
				}
			}
		}
	}
	if info.Released {
		a.painting, a.stamping = false, false
		a.selecting = false
		a.pendingSel = false
		if a.movingSel {
			if a.floatEd == nil {
				a.finalizeSelectionMove(ed)
			}
			a.movingSel = false
		}
		if a.resizingSel {
			if a.floatEd == nil {
				a.finalizeSelectionResize(ed)
			} else {
				tiles, w := a.selectionTiles()
				a.moveTiles, a.moveW, a.moveH, a.resizeOrig = tiles, w, len(tiles)/w, nil
			}
			a.resizingSel = false
		}
	}
	if info.Clicked && !info.Pressed && a.pasteActive {
		if tx, ty, ok := ed.SelectedTileCoords(info.Position.X, info.Position.Y); ok {
			a.commitPaste(ed, tx, ty)
		}
		a.canvasConsumed = true
	}
	if info.Clicked && !info.Pressed {
		if !a.canvasConsumed {
			if tx, ty, ok := ed.SelectedTileCoords(info.Position.X, info.Position.Y); ok {
				switch ed.Tool {
				case level.ToolDraw:
					ed.Snapshot()
					ed.Paint(tx, ty, ed.Selected)
				case level.ToolEraser:
					ed.Snapshot()
					ed.Erase(tx, ty)
				case level.ToolFill:
					ed.Snapshot()
					ed.Fill(tx, ty, ed.Selected)
				}
			}
		}
		a.canvasConsumed = false
	}
	if info.Double {
		if idx := a.objectIndexAt(ed, info.Position.Add(canvas.Min), canvas, ed.Scale()); idx >= 0 {
			a.objDragActive, a.objDragStart, a.selecting, a.pendingSel = false, nil, false, false
			a.selectedObject, a.selectedObjects = idx, map[int]bool{idx: true}
			if ed.Level.Objects[idx].Type == levelfmt.ObjNPC {
				a.openNPCEditor(a.docs[a.active], idx)
			} else {
				a.openObjectEditorAt(ed, idx)
			}
		} else if tx, ty, ok := ed.SelectedTileCoords(info.Position.X, info.Position.Y); ok && !a.canvasConsumed && !a.openNPCScriptAt(tx, ty) {
			a.openObjectEditor(ed, tx, ty)
		}
	}
	if info.Clicked && ed.Tool == level.ToolFill {
		// handled by press already
	}
	if info.Dragging && ed.Tool == level.ToolSelect && a.pendingSel {
		if tx, ty, ok := ed.SelectedTileCoords(info.Position.X, info.Position.Y); ok {
			dx := info.Position.X - a.pendingMouse.X
			if dx < 0 {
				dx = -dx
			}
			dy := info.Position.Y - a.pendingMouse.Y
			if dy < 0 {
				dy = -dy
			}
			if tx != a.pendingSelX || ty != a.pendingSelY || dx+dy >= 4 {
				ed.Snapshot()
				a.pendingSel = false
				a.selection = level.Selection{Active: true, X1: a.pendingSelX, Y1: a.pendingSelY, X2: tx, Y2: ty}
			}
		}
	}
	if (info.Dragging || info.Panning && a.movingSel) && ed.Tool == level.ToolSelect && a.selection.Active && !a.pendingSel {
		if tx, ty, ok := ed.SelectedTileCoords(info.Position.X, info.Position.Y); ok {
			if a.resizingSel {
				dx, dy := tx-a.resizeStartTX, ty-a.resizeStartTY
				x1, y1 := min(a.resizeSelX1, a.resizeSelX2), min(a.resizeSelY1, a.resizeSelY2)
				x2, y2 := max(a.resizeSelX1, a.resizeSelX2), max(a.resizeSelY1, a.resizeSelY2)
				if a.resizeHandle&4 != 0 {
					y1 = min(a.resizeSelY1, a.resizeSelY2) + dy
				}
				if a.resizeHandle&8 != 0 {
					y2 = max(a.resizeSelY1, a.resizeSelY2) + dy
				}
				if a.resizeHandle&1 != 0 {
					x1 = min(a.resizeSelX1, a.resizeSelX2) + dx
				}
				if a.resizeHandle&2 != 0 {
					x2 = max(a.resizeSelX1, a.resizeSelX2) + dx
				}
				nx1, nx2 := min(x1, x2), max(x1, x2)
				ny1, ny2 := min(y1, y2), max(y1, y2)
				a.selection = level.Selection{Active: true, X1: nx1, Y1: ny1, X2: nx2, Y2: ny2}
			} else if a.movingSel {
				dx, dy := tx-a.moveStartX, ty-a.moveStartY
				a.selection.X1, a.selection.Y1 = a.moveSelX1+dx, a.moveSelY1+dy
				a.selection.X2, a.selection.Y2 = a.moveSelX2+dx, a.moveSelY2+dy
			} else if a.floatEd == nil {
				a.selection.X2, a.selection.Y2 = tx, ty
			}
		}
	}
	reg()
	if a.floatEd != nil && (a.floatEd != ed || ed.Tool != level.ToolSelect) {
		a.commitFloatingStamp()
	}

	sel := a.selection
	if !a.selection.Active {
		sel = level.Selection{}
	}
	cur := a.levelCanvasCursor(ed, canvas, ci)
	func() {
		defer clip.Rect(canvas).Push(c.Ops()).Pop()
		cur.Add(c.Ops())
	}()
	level.Render(c, canvas, ed, level.RenderOptions{
		ShowGrid:         ed.ShowGrid,
		ShowLinks:        ed.ShowLinks,
		ShowSigns:        ed.ShowSigns,
		ShowNPCs:         ed.ShowNPCs,
		Fade:             ed.Fade,
		HoverX:           a.hoverTileX,
		HoverY:           a.hoverTileY,
		ShowHover:        a.hoverTileOK && ed.Tool != level.ToolSelect,
		Selection:        &sel,
		SelectionHandles: ed.Tool == level.ToolSelect || a.pasteActive,
		Void:             a.voidColor,
		Smooth:           false,
		ShowPlaceholders: a.showPlaceholders,
		GifAnimations:    a.gifAnimations,
		GifTime:          float64(c.Gtx.Now.UnixNano()) / 1e9,
		HideCharacters:   !a.visChars,
		NickSize:         a.nickFontSize,
		ChatSize:         a.chatFontSize,
		BelowSelection:   func() { a.drawSelectionTiles(c, canvas, ed) },
	})
	if bypass {
		func() {
			defer clip.Rect(canvas).Push(c.Ops()).Pop()
			a.drawPlayPlayer(c, canvas, ed, ed.Scale())
			a.drawPlayEffects(c, canvas, ed, ed.Scale())
			a.drawPlayStatus(c, canvas, ed, ed.Scale())
		}()
	}
	selObjects := a.selectedObjects
	if len(selObjects) == 0 && a.selectedObject >= 0 {
		selObjects = map[int]bool{a.selectedObject: true}
	}
	ui.WithClip(c.Ops(), canvas, func() {
		for idx := range selObjects {
			if idx >= 0 && idx < len(ed.Level.Objects) {
				drawObjectHighlight(c, ed, ed.Level.Objects[idx], canvas)
			}
		}
	})
	if a.pendingBuiltin != "" && a.hoverTileOK {
		if o, ok := a.pendingObject(a.pendingBuiltin, a.hoverTileX, a.hoverTileY); ok {
			ui.WithClip(c.Ops(), canvas, func() {
				ui.WithOpacity(c.Ops(), 0.6, func() {
					level.DrawObject(c, ed.ObjectOrigin(o, canvas, ed.Scale()), o, ed.Scale(), level.RenderOptions{ShowLinks: true, ShowSigns: true, ShowNPCs: true, ShowPlaceholders: true, NickSize: a.nickFontSize, ChatSize: a.chatFontSize})
				})
			})
		}
	}
	if lp := a.linkPick; lp != nil && lp.drag && a.active >= 0 && a.active < len(a.docs) && lp.owner == a.docs[a.active] {
		ui.WithClip(c.Ops(), canvas, func() { a.drawLinkDrag(c, canvas, ed, lp) })
	}
	if a.pasteActive && a.clipboard != nil && ed.Tileset != nil {
		clip := a.clipboard
		px, py := a.hoverTileX, a.hoverTileY
		z := ed.Scale()
		ui.WithClip(c.Ops(), canvas, func() {
			origin := canvas.Min.Add(image.Pt(ed.PanX, ed.PanY))
			drawTiles(c, ed, clip.layers[0], clip.w, px, py, origin)
			at := origin.Add(ed.SurfacePoint(float64(px), float64(py), float64(px)+0.5, float64(py)+0.5))
			ui.Stroke(c.Ops(), image.Rectangle{Min: at, Max: at.Add(image.Pt(clip.w*level.Scaled(16, z), clip.h*level.Scaled(16, z)))}, max(1, int(z/2)), color.NRGBA{R: 0, G: 255, B: 0, A: 220})
		})
	}

	// Canvas overlay buttons.
	ov := c.Gtx.Metric.Dp(unit.Dp(34))
	ox, oy := canvas.Min.X+4, canvas.Min.Y+4
	if c.Button(a.bs("canvasGrid"), image.Rect(ox, oy, ox+ov, oy+ov), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: assets.IconTinted("th", 32, iconWhite), IconSize: 16, Tooltip: a.levelTip("Toggle Grid", "toggleGrid")}) {
		ed.ShowGrid = !ed.ShowGrid
	}
	ox += ov + 4
	if c.Button(a.bs("canvasCenter"), image.Rect(ox, oy, ox+ov, oy+ov), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: assets.IconTinted("crosshairs", 32, iconWhite), IconSize: 16, Tooltip: a.levelTip("Center View", "centerView")}) {
		ed.CenterView(canvas.Dx(), canvas.Dy())
	}
	ox += ov + 4
	if c.Button(a.bs("canvasSnap"), image.Rect(ox, oy, ox+ov, oy+ov), "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: assets.IconTinted("magnet", 32, iconWhite), IconSize: 16, Active: ed.Snap, ActiveFill: color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}, Tooltip: a.levelTip("Snap to Grid", "snapGrid")}) {
		ed.Snap = !ed.Snap
	}
	a.drawTerrainControls(c, canvas, ed)
	if ed.TilesetType == 5 || ed.GMap != nil && ed.GMap.HasTerrain {
		ox += ov + 4
		br := image.Rect(ox, oy, ox+ov, oy+ov)
		ui.MarkRect("canvasTerrain", br)
		if c.Button(a.bs("canvasTerrain"), br, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: assets.IconTinted("mountain", 32, iconWhite), IconSize: 16, Active: ed.Tool == level.ToolTerrain, ActiveFill: color.NRGBA{R: 0x88, G: 0x88, B: 0x88, A: 0xff}, Tooltip: "Terrain Height Controls"}) {
			if ed.Tool == level.ToolTerrain {
				ed.Tool = level.ToolSelect
			} else {
				ed.Tool = level.ToolTerrain
			}
		}
	} else if ed.Tool == level.ToolTerrain {
		ed.Tool = level.ToolSelect
	}

	a.drawCanvasControls(c, image.Rect(r.Min.X, canvas.Max.Y, r.Max.X, r.Max.Y), ed)
}

func (a *App) drawCanvasControls(c *ui.Context, r image.Rectangle, ed *level.Editor) {
	ui.MarkRect("level.controls", r)
	ui.Fill(c.Ops(), r, c.Th.PanelHeader)
	ui.Fill(c.Ops(), image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), c.Th.PanelDark)
	y := r.Min.Y + 7
	label := func(x int, s string) {
		c.Text(image.Rect(r.Min.X+x, y, r.Min.X+x+90, y+18), s, c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
	}
	numBox := func(id string, x int, v *int, minV, maxV int) {
		br := image.Rect(r.Min.X+x, y, r.Min.X+x+29, y+18)
		ui.MarkRect("level.control:"+id, br)
		ui.Sunken(c.Ops(), br, c.Th.Panel, c.Th.BorderLight, c.Th.Border)
		c.TextMid(br, strconv.Itoa(*v), c.Metrics.BodySize, c.Th.Text, ui.AlignCenter)
		if info, reg := a.area(id).Update(c.Gtx, br, pointer.CursorPointer); info.Clicked {
			*v++
			if *v > maxV {
				*v = minV
			}
		} else if info.Hover {
			ui.Stroke(c.Ops(), br, 1, c.Th.BorderHover)
			reg()
		} else {
			reg()
		}
		up := image.Rect(r.Min.X+x+37, r.Min.Y+5, r.Min.X+x+67, r.Min.Y+27)
		dn := image.Rect(r.Min.X+x+75, r.Min.Y+5, r.Min.X+x+105, r.Min.Y+27)
		ui.MarkRect("level.control:"+id+"Up", up)
		ui.MarkRect("level.control:"+id+"Down", dn)
		if c.Button(a.bs(id+"Up"), up, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("chevron-up", iconWhite), IconSize: 16}) {
			*v++
			if *v > maxV {
				*v = maxV
			}
		}
		if c.Button(a.bs(id+"Down"), dn, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon("chevron-down", iconWhite), IconSize: 16}) {
			*v--
			if *v < minV {
				*v = minV
			}
		}
	}
	label(8, "Width:")
	numBox("brushW", 53, &ed.BrushW, 1, 64)
	label(160, "Height:")
	numBox("brushH", 226, &ed.BrushH, 1, 64)

	// Zoom slider.
	zr := image.Rect(r.Min.X+367, r.Min.Y+12, r.Min.X+496, r.Min.Y+20)
	ui.MarkRect("level.control:zoom", zr)
	z := c.Slider(&a.zoomSlider, zr, float64(level.ZoomIndex(ed.Scale())), 0, float64(len(level.Zooms)-1))
	ed.Zoom = level.Zooms[int(math.Round(z))]
	ui.MarkRect("level.control:zoomLabel", image.Rect(r.Min.X+505, y, r.Min.X+520, y+18))
	c.TextMid(image.Rect(r.Min.X+505, y, r.Min.X+560, y+18), fmt.Sprintf("%gx", ed.Zoom), c.Metrics.BodySize, c.Th.Text, ui.AlignStart)
}

func (a *App) drawStatusBar(c *ui.Context, r image.Rectangle, ed *level.Editor) {
	ui.MarkRect("statusbar", r)
	ui.Fill(c.Ops(), r, c.Th.PanelHeader)
	ui.Fill(c.Ops(), image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), c.Th.PanelDark)
	parts := []string{
		"Mouse: " + fmtPoint(a.hoverTileX, a.hoverTileY),
		"Tile: " + strconv.Itoa(ed.Selected),
		"Selection: " + selectionText(a.selection),
		fmt.Sprintf("Zoom: %g%%", ed.Scale()*100),
	}
	x := r.Min.X + 8
	size := c.Metrics.BodySize
	for i, p := range parts {
		w := c.Fonts.Measure(c.Gtx, p, size, c.Metrics.FontName, 1<<20, ui.AlignStart).X + 16
		ui.MarkRect(fmt.Sprintf("status.part:%d", i), image.Rect(x, r.Min.Y+3, x+w-16, r.Min.Y+21))
		c.TextMid(image.Rect(x, r.Min.Y, x+w, r.Max.Y), p, size, c.Th.Text, ui.AlignStart)
		x += w
	}
	if a.status != "" {
		c.TextMid(image.Rect(x, r.Min.Y, r.Max.X-8, r.Max.Y), a.status, size, c.Th.TextDim, ui.AlignEnd)
	}
}

func selectionText(s level.Selection) string {
	if !s.Active {
		return "(0, 0) -> (0, 0) = (0, 0)"
	}
	x1, y1, x2, y2 := s.Normalized()
	return fmt.Sprintf("(%d, %d) -> (%d, %d) = (%d, %d)", x1, y1, x2, y2, x2-x1+1, y2-y1+1)
}

func (a *App) selectedObjectIndices() []int {
	var out []int
	seen := map[int]bool{}
	add := func(i int) {
		if i >= 0 && !seen[i] {
			seen[i] = true
			out = append(out, i)
		}
	}
	for i := range a.selectedObjects {
		add(i)
	}
	add(a.selectedObject)
	sort.Ints(out)
	return out
}

func (a *App) deleteSelection() {
	ed := a.activeLevel()
	if ed == nil {
		return
	}
	if a.floatEd != nil {
		a.cancelFloatingStamp()
		return
	}
	if idxs := a.selectedObjectIndices(); len(idxs) > 0 {
		ed.Snapshot()
		sort.Sort(sort.Reverse(sort.IntSlice(idxs)))
		for _, i := range idxs {
			if i >= 0 && i < len(ed.Level.Objects) {
				ed.Level.Objects = append(ed.Level.Objects[:i], ed.Level.Objects[i+1:]...)
			}
		}
		ed.Dirty = true
		ed.Touch()
		a.selectedObject = -1
		a.selectedObjects = nil
		a.status = "Deleted objects"
		return
	}
	if !a.selection.Active {
		return
	}
	ed.Snapshot()
	x1, y1, x2, y2 := a.selection.Normalized()
	fill := ed.Primary
	if fill < 0 {
		fill = 0
	}
	for y := y1; y <= y2; y++ {
		for x := x1; x <= x2; x++ {
			ed.ClearTile(x, y, fill)
		}
	}
	ed.Dirty = true
	ed.Touch()
	a.status = "Deleted selection"
}

type tileClip struct {
	w, h   int
	layer  int
	layers [][]int
}

func (a *App) copySelection(cut bool) {
	ed := a.activeLevel()
	if ed == nil {
		return
	}
	if idxs := a.selectedObjectIndices(); len(idxs) > 0 {
		minX, minY := math.Inf(1), math.Inf(1)
		a.objClipboard = nil
		for _, i := range idxs {
			if i < 0 || i >= len(ed.Level.Objects) {
				continue
			}
			o := ed.Level.Objects[i]
			minX = math.Min(minX, o.X)
			minY = math.Min(minY, o.Y)
			a.objClipboard = append(a.objClipboard, o)
		}
		if len(a.objClipboard) == 0 {
			return
		}
		a.objClipOX, a.objClipOY = minX, minY
		if cut {
			ed.Snapshot()
			sort.Sort(sort.Reverse(sort.IntSlice(idxs)))
			for _, i := range idxs {
				if i >= 0 && i < len(ed.Level.Objects) {
					ed.Level.Objects = append(ed.Level.Objects[:i], ed.Level.Objects[i+1:]...)
				}
			}
			ed.Dirty = true
			ed.Touch()
			a.selectedObject = -1
			a.selectedObjects = nil
			a.status = "Cut objects"
		} else {
			a.status = "Copied objects"
		}
		return
	}
	if !a.selection.Active {
		a.status = "Nothing selected"
		return
	}
	x1, y1, x2, y2 := a.selection.Normalized()
	w, h := x2-x1+1, y2-y1+1
	clip := &tileClip{w: w, h: h, layer: ed.Layer}
	tiles := make([]int, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			tiles[y*w+x] = ed.Level.GetTile(ed.Layer, x1+x, y1+y)
		}
	}
	if a.floatEd == ed && a.moveTiles != nil {
		clip.w, clip.h, tiles = a.moveW, a.moveH, slices.Clone(a.moveTiles)
	}
	clip.layers = append(clip.layers, tiles)
	a.clipboard = clip
	if cut && a.floatEd == ed {
		a.cancelFloatingStamp()
		a.status = "Cut selection"
	} else if cut {
		ed.Snapshot()
		fill := ed.Primary
		if fill < 0 {
			fill = 0
		}
		for y := y1; y <= y2; y++ {
			for x := x1; x <= x2; x++ {
				ed.ClearTile(x, y, fill)
			}
		}
		ed.Dirty = true
		ed.Touch()
		a.status = "Cut selection"
	} else {
		a.status = "Copied selection"
	}
}

func (a *App) grabsSelection(ed *level.Editor, p image.Point, tx, ty int) bool {
	x1, y1, x2, y2 := a.selection.Normalized()
	return a.selection.Active && (a.selectionHandleAt(ed, p.X, p.Y) != 0 || tx >= x1 && tx <= x2 && ty >= y1 && ty <= y2)
}

func (a *App) captureMoveTiles(ed *level.Editor) {
	x1, y1, x2, y2 := a.selection.Normalized()
	a.moveW, a.moveH = x2-x1+1, y2-y1+1
	a.moveTiles = make([]int, a.moveW*a.moveH)
	for y := 0; y < a.moveH; y++ {
		for x := 0; x < a.moveW; x++ {
			v := -1
			tx, ty := x1+x, y1+y
			if tx >= 0 && ty >= 0 && tx < ed.Level.Width && ty < ed.Level.Height {
				v = ed.Level.GetTile(ed.Layer, tx, ty)
			}
			a.moveTiles[y*a.moveW+x] = v
		}
	}
}

func (a *App) finalizeSelectionMove(ed *level.Editor) {
	if ed == nil || a.moveTiles == nil || !a.selection.Active {
		a.moveTiles = nil
		return
	}
	ed.Snapshot()
	oldX := min(a.moveSelX1, a.moveSelX2)
	oldY := min(a.moveSelY1, a.moveSelY2)
	newX, newY, _, _ := a.selection.Normalized()
	fill := ed.Primary
	if fill < 0 {
		fill = 0
	}
	for y := 0; y < a.moveH; y++ {
		for x := 0; x < a.moveW; x++ {
			ox, oy := oldX+x, oldY+y
			if ox >= 0 && oy >= 0 && ox < ed.Level.Width && oy < ed.Level.Height {
				ed.ClearTile(ox, oy, fill)
			}
		}
	}
	for y := 0; y < a.moveH; y++ {
		for x := 0; x < a.moveW; x++ {
			nx, ny := newX+x, newY+y
			if nx >= 0 && ny >= 0 && nx < ed.Level.Width && ny < ed.Level.Height {
				ed.PlaceTile(nx, ny, a.moveTiles[y*a.moveW+x])
			}
		}
	}
	ed.Dirty = true
	ed.Touch()
	a.status = "Moved selection"
	a.moveTiles = nil
}

func selectionCursor(handle int) pointer.Cursor {
	switch handle {
	case 5, 10:
		return pointer.CursorNorthWestSouthEastResize
	case 6, 9:
		return pointer.CursorNorthEastSouthWestResize
	case 4, 8:
		return pointer.CursorNorthSouthResize
	case 1, 2:
		return pointer.CursorEastWestResize
	}
	return pointer.CursorDefault
}

func (a *App) levelCanvasCursor(ed *level.Editor, canvas image.Rectangle, info ui.ClickInfo) pointer.Cursor {
	if a.panning || (info.Dragging && (info.Button == pointer.ButtonTertiary || info.Button == pointer.ButtonSecondary)) {
		return pointer.CursorGrabbing
	}
	if a.linkPick != nil && a.linkPick.drag {
		return pointer.CursorCrosshair
	}
	if ed.Tool == level.ToolTerrain {
		return pointer.CursorRowResize
	}
	if ed.Tool == level.ToolSelect {
		if info.Dragging && a.resizingSel {
			return selectionCursor(a.resizeHandle)
		}
		if info.Dragging && a.movingSel {
			return pointer.CursorGrabbing
		}
		if h := a.selectionHandleAt(ed, info.Position.X, info.Position.Y); h != 0 {
			return selectionCursor(h)
		}
		if a.selection.Active {
			x1, y1, x2, y2 := a.selection.Normalized()
			if tx, ty, ok := ed.SelectedTileCoords(info.Position.X, info.Position.Y); ok && tx >= x1 && tx <= x2 && ty >= y1 && ty <= y2 {
				return pointer.CursorAllScroll
			}
		}
		if a.objectIndexAt(ed, info.Position.Add(canvas.Min), canvas, ed.Scale()) >= 0 {
			return pointer.CursorPointer
		}
	}
	return pointer.CursorDefault
}

func (a *App) selectionHandleAt(ed *level.Editor, relX, relY int) int {
	if ed == nil || !a.selection.Active {
		return 0
	}
	x1, y1, x2, y2 := a.selection.Normalized()
	tw := level.Scaled(16, ed.Scale())
	th := tw
	sx := float64(x1*tw + ed.PanX)
	sy := float64(y1*th + ed.PanY)
	ex := float64((x2+1)*tw + ed.PanX)
	ey := float64((y2+1)*th + ed.PanY)
	mx := float64((x1+x2+1)*tw/2 + ed.PanX)
	my := float64((y1+y2+1)*th/2 + ed.PanY)
	handles := [][3]float64{{sx, sy, 5}, {ex, sy, 6}, {sx, ey, 9}, {ex, ey, 10}, {mx, sy, 4}, {mx, ey, 8}, {sx, my, 1}, {ex, my, 2}}
	for _, h := range handles {
		if math.Abs(float64(relX)-h[0]) <= 10 && math.Abs(float64(relY)-h[1]) <= 10 {
			return int(h[2])
		}
	}
	return 0
}

func (a *App) finalizeSelectionResize(ed *level.Editor) {
	if ed == nil || a.resizeOrig == nil || !a.selection.Active {
		a.resizeOrig = nil
		return
	}
	ed.Snapshot()
	oldX := min(a.resizeSelX1, a.resizeSelX2)
	oldY := min(a.resizeSelY1, a.resizeSelY2)
	oldEX := max(a.resizeSelX1, a.resizeSelX2)
	oldEY := max(a.resizeSelY1, a.resizeSelY2)
	newX, newY, newEX, newEY := a.selection.Normalized()
	fill := ed.Primary
	if fill < 0 {
		fill = 0
	}
	for y := oldY; y <= oldEY; y++ {
		for x := oldX; x <= oldEX; x++ {
			if x >= 0 && y >= 0 && x < ed.Level.Width && y < ed.Level.Height {
				ed.ClearTile(x, y, fill)
			}
		}
	}
	for y := 0; y <= newEY-newY; y++ {
		for x := 0; x <= newEX-newX; x++ {
			nx, ny := newX+x, newY+y
			if nx < 0 || ny < 0 || nx >= ed.Level.Width || ny >= ed.Level.Height {
				continue
			}
			ed.PlaceTile(nx, ny, a.resizeOrig[(y%a.resizeOH)*a.resizeOW+(x%a.resizeOW)])
		}
	}
	ed.Dirty = true
	ed.Touch()
	a.status = "Resized selection"
	a.resizeOrig = nil
}

func (a *App) pasteSelection() {
	ed := a.activeLevel()
	if ed == nil {
		return
	}
	if len(a.objClipboard) > 0 {
		ed.Snapshot()
		baseX, baseY := float64(a.hoverTileX), float64(a.hoverTileY)
		if a.hoverTileX < 0 || a.hoverTileY < 0 {
			baseX, baseY = a.objClipOX, a.objClipOY
		}
		a.selectedObjects = map[int]bool{}
		a.selectedObject = -1
		for _, o := range a.objClipboard {
			no := o
			no.X = math.Max(0, math.Min(float64(ed.Level.Width-1), baseX+(o.X-a.objClipOX)))
			no.Y = math.Max(0, math.Min(float64(ed.Level.Height-1), baseY+(o.Y-a.objClipOY)))
			ed.AddObject(no)
			i := len(ed.Level.Objects) - 1
			a.selectedObjects[i] = true
			a.selectedObject = i
		}
		a.status = "Pasted objects"
		return
	}
	if a.clipboard == nil {
		return
	}
	tx, ty := a.hoverTileX, a.hoverTileY
	if !a.hoverTileOK {
		tx, ty, _ = ed.SelectedTileCoords(a.canvasRect.Dx()/2, a.canvasRect.Dy()/2)
	}
	ed.Tool, a.selectedObject, a.selectedObjects = level.ToolSelect, -1, nil
	a.floatTiles(ed, slices.Clone(a.clipboard.layers[0]), a.clipboard.w, tx, ty)
}

func (a *App) commitPaste(ed *level.Editor, px, py int) {
	clip := a.clipboard
	if ed == nil || clip == nil {
		a.pasteActive = false
		return
	}
	ed.Snapshot()
	for _, tiles := range clip.layers {
		for y := 0; y < clip.h; y++ {
			for x := 0; x < clip.w; x++ {
				ed.PlaceTile(px+x, py+y, tiles[y*clip.w+x])
			}
		}
	}
	ed.Dirty = true
	ed.Touch()
	a.pasteActive = false
	a.status = "Pasted selection"
}

func (a *App) saveAsActive() {
	if a.explorer != nil && runtime.GOOS != "js" {
		a.nativeSaveAs()
		return
	}
	a.showSaveAs = true
	a.saveName = ui.InputState{}
}

func (a *App) saveActive() {
	if an, _, d := a.activeGani(); an != nil && d != nil {
		if d.GaniPath == "" {
			a.saveAsActive()
			return
		}
		if _, err := a.saveGaniDoc(d); err != nil {
			a.status = "Save failed: " + err.Error()
			return
		}
		a.status = "Saved " + filepath.Base(d.GaniPath)
		return
	}
	ed := a.activeLevel()
	if ed == nil {
		return
	}
	if ed.Path == "" {
		a.saveAsActive()
		return
	}
	if _, err := ed.Save(); err != nil {
		a.status = "Save failed: " + err.Error()
		return
	}
	a.status = "Saved " + ed.Name
	a.syncDocTitles()
}

func (a *App) saveAll() {
	var failed []string
	for _, d := range a.docs {
		var err error
		if d.Level != nil && d.Level.Path != "" {
			_, err = d.Level.Save()
		} else if d.Gani != nil && d.GaniPath != "" {
			_, err = a.saveGaniDoc(d)
		}
		if err != nil {
			failed = append(failed, err.Error())
		}
	}
	a.status = "Saved all documents"
	if len(failed) > 0 {
		a.status = "Save failed: " + strings.Join(failed, "; ")
	}
	a.syncDocTitles()
}

func (a *App) saveGaniDoc(d *Doc) ([]byte, error) {
	if d == nil || d.Gani == nil || d.GaniPath == "" {
		return nil, fmt.Errorf("gani has no path")
	}
	var data []byte
	if !d.GaniDirty && len(d.Gani.Raw) > 0 {
		data = d.Gani.Raw
	} else {
		data = d.Gani.Encode()
	}
	if err := fsutil.WriteFile(d.GaniPath, data); err != nil {
		return nil, err
	}
	d.GaniDirty = false
	d.Title = filepath.Base(d.GaniPath)
	return data, nil
}

func (a *App) syncDocTitles() {
	for _, d := range a.docs {
		if d.Level != nil {
			if d.Level.Name != "" {
				d.Title = d.Level.Title()
			} else if d.Title = strings.TrimPrefix(d.Title, "*"); d.Level.Dirty {
				d.Title = "*" + d.Title
			}
		}
	}
}

func sign(v int) int {
	if v > 0 {
		return -1
	}
	if v < 0 {
		return 1
	}
	return 0
}

func (a *App) exportNPC() {
	ed := a.activeLevel()
	if ed == nil {
		return
	}
	idx := -1
	if a.selection.Active {
		x1, y1, x2, y2 := a.selection.Normalized()
		for i, o := range ed.Level.Objects {
			if at := ed.Placed(o); o.Type == levelfmt.ObjNPC && int(at.X) >= x1 && int(at.X) <= x2 && int(at.Y) >= y1 && int(at.Y) <= y2 {
				idx = i
				break
			}
		}
	}
	if idx < 0 {
		for i, o := range ed.Level.Objects {
			if o.Type == levelfmt.ObjNPC {
				idx = i
				break
			}
		}
	}
	if idx < 0 {
		a.status = "No NPC to export"
		return
	}
	o := ed.Level.Objects[idx]
	name := strings.TrimSuffix(filepath.Base(o.Image), filepath.Ext(o.Image))
	if name == "" {
		name = "npc"
	}
	path := filepath.Join(CurrentPath(), name+".npc")
	if err := fsutil.WriteFile(path, []byte(o.Code)); err != nil {
		a.status = "NPC export failed: " + err.Error()
		return
	}
	a.status = "Exported " + filepath.Base(path)
}

// FillRect is a small alias used by the editor panels.
func FillRect(c *ui.Context, r image.Rectangle, col color.NRGBA) {
	ui.Fill(c.Ops(), r, col)
}

// VerticalText draws text down a narrow strip.
func VerticalText(c *ui.Context, r image.Rectangle, s string, size unit.Sp, col color.NRGBA) {
	y := r.Min.Y
	for _, ru := range s {
		c.Text(image.Rect(r.Min.X, y, r.Max.X, y+c.Gtx.Metric.Sp(size)+4), string(ru), size, col, ui.AlignCenter)
		y += c.Gtx.Metric.Sp(size) + 2
	}
}

var _ = theme.Default
