package app

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"io"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"gioui.org/io/pointer"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type tilesetDialog struct {
	order               bool
	ed                  *level.Editor
	sel, script, scroll int
	wheel               ui.WheelArea
	form                *tiledefForm
}

type tiledefForm struct {
	index                       int
	visible, overlay, picking   bool
	image, prefix, x, y, filter ui.InputState
	start                       level.Tiledef
	images                      []string
	scroll                      int
	wheel                       ui.WheelArea
}

type tiledefJSON struct {
	Img        string `json:"img"`
	LevelStart string `json:"levelstart"`
	Type       int    `json:"type"`
	X          int    `json:"x"`
	Y          int    `json:"y"`
	Visible    *bool  `json:"visible,omitempty"`
}

func marshalTiledefs(defs []level.Tiledef) []byte {
	list := []tiledefJSON{}
	for _, d := range defs {
		entry := tiledefJSON{Img: d.Image, LevelStart: d.Prefix, X: d.X, Y: d.Y, Visible: &d.Visible}
		if d.Overlay {
			entry.Type = 2
		}
		list = append(list, entry)
	}
	data, _ := json.MarshalIndent(list, "", "  ")
	return data
}

func parseTiledefs(data []byte) ([]level.Tiledef, error) {
	var list []tiledefJSON
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	var defs []level.Tiledef
	for _, e := range list {
		defs = append(defs, level.Tiledef{Image: e.Img, Prefix: e.LevelStart, Overlay: e.Type == 2, X: e.X, Y: e.Y, Visible: e.Visible == nil || *e.Visible})
	}
	return defs, nil
}

// pickFile asks for one file and hands its name and contents to done on the UI thread.
func (a *App) pickFile(done func(name string, data []byte), exts ...string) {
	deliver := func(name string, data []byte) {
		a.queueUI(func() { done(name, data) })
		if a.win != nil {
			a.win.Invalidate()
		}
	}
	if runtime.GOOS == "js" {
		pickJSONFile(strings.Join(exts, ","), deliver)
		return
	}
	ex := a.explorer
	if ex == nil {
		a.status = "Open dialog unavailable"
		return
	}
	go func() {
		rc, err := chooseFile(ex, exts...)
		if err != nil || rc == nil {
			return
		}
		defer rc.Close()
		data, err := io.ReadAll(rc)
		if err != nil {
			return
		}
		name := "file"
		if f, ok := rc.(interface{ Name() string }); ok {
			name = filepath.Base(f.Name())
		}
		deliver(name, data)
	}()
}

func (a *App) addTilesetFile(ed *level.Editor, name string, data []byte) {
	if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
		a.status = name + " could not be read as an image"
		return
	}
	if slices.Contains(bundledTilesets, strings.ToLower(name)) {
		assets.SetCustomImage(name, data)
	} else if !a.setTileset(name, data) {
		a.status = name + " is loaded until the app closes: it could not be stored"
	}
	if err := ed.SetTileset(name); err != nil {
		a.status = name + " could not be used: " + err.Error()
	}
}

func (a *App) refreshTileset(ed *level.Editor) {
	assets.ForgetImages(ed.TilesetName)
	ed.ReloadTileset()
	a.status = "Refreshed " + ed.TilesetName
}

func (a *App) deleteTileset(ed *level.Editor) {
	name := ed.TilesetName
	if slices.Contains(bundledTilesets, name) {
		a.status = name + " ships with the app"
		return
	}
	a.setTileset(name, nil)
	_ = ed.SetTileset(a.tilesetNames()[0])
	a.status = "Removed " + name
}

func (a *App) moveTileset(name string, step int) {
	names := a.tilesetNames()
	i := slices.Index(names, name)
	if j := i + step; i >= 0 && j >= 0 && j < len(names) {
		names[i], names[j] = names[j], names[i]
		a.tilesetOrder = names
	}
}

func (a *App) chooseWorkingDirectory() {
	pickFolder(func(dir string) {
		a.queueUI(func() { a.setWorkingDirectory(dir) })
		if a.win != nil {
			a.win.Invalidate()
		}
	})
}

func (a *App) setWorkingDirectory(dir string) {
	if dir == "" {
		return
	}
	assets.SetWorkspace(dir)
	a.movieGanis = nil
	a.ganiRevision++
	a.ensureTilesets()
	for _, d := range a.docs {
		if d.Level != nil {
			d.Level.LoadMembers()
			d.Level.ReloadTileset()
		}
	}
	a.libraryAt = a.libraryAt.AddDate(-1, 0, 0)
	a.status = "Working directory: " + filepath.Base(dir)
	a.saveSettings()
}

func (a *App) applyDialogTiledefs() {
	ed := a.tsDlg.ed
	_, missing := ed.ApplyTiledefs()
	ed.Touch()
	if len(missing) > 0 {
		a.status = "Tile definition image not found: " + strings.Join(missing, ", ")
	}
}

func (a *App) openTiledefForm(index int, start level.Tiledef) {
	a.tsDlg.form = &tiledefForm{index: index, visible: start.Visible, overlay: start.Overlay, start: start}
}

func tiledefImages(custom []string) []string {
	seen := map[string]bool{}
	var names []string
	for _, file := range slices.Concat(assets.WorkspaceFiles(), assets.ListFiles("images"), custom) {
		name := filepath.Base(file)
		switch strings.ToLower(filepath.Ext(name)) {
		case ".png", ".gif", ".bmp", ".jpg", ".jpeg", ".mng":
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}
	slices.SortFunc(names, func(x, y string) int { return strings.Compare(strings.ToLower(x), strings.ToLower(y)) })
	return names
}

func (a *App) dialogFrame(c *ui.Context, r image.Rectangle, id, title string) image.Rectangle {
	bar := image.Rect(r.Min.X+2, r.Min.Y+2, r.Max.X-2, r.Min.Y+c.Gtx.Metric.Dp(unit.Dp(34)))
	ui.MarkRect(id, r)
	ui.Fill(c.Ops(), r, c.Th.DialogBg)
	ui.Stroke(c.Ops(), r, 2, c.Th.Border)
	ui.Fill(c.Ops(), bar, c.Th.DialogTitle)
	c.TextMid(image.Rect(bar.Min.X+10, bar.Min.Y, bar.Max.X, bar.Max.Y), title, 13, c.Th.Text, ui.AlignStart)
	return image.Rect(r.Min.X+2, bar.Max.Y, r.Max.X-2, r.Max.Y-2)
}

func (a *App) dialogButton(c *ui.Context, id string, r image.Rectangle, label string) bool {
	ui.MarkRect(id, r)
	return c.Button(a.bs(id), r, label, ui.ButtonOptions{Kind: ui.ButtonDialog})
}

func (a *App) drawTilesetDialog(c *ui.Context, window image.Rectangle) {
	if a.tsDlg == nil {
		return
	}
	a.modalBlockOnly(c, window)
	a.modalBackdrop(c, window)
	if a.tsDlg.order {
		a.drawTilesetOrder(c, window)
		return
	}
	a.drawTiledefs(c, window)
	if a.tsDlg != nil && a.tsDlg.form != nil {
		_, block := a.area("tiledefBlock").Update(c.Gtx, window, pointer.CursorDefault)
		block()
		a.modalBackdrop(c, window)
		if a.tsDlg.form.picking {
			a.drawTiledefPicker(c, window)
		} else {
			a.drawTiledefForm(c, window)
		}
	}
}

func (a *App) drawTilesetOrder(c *ui.Context, window image.Rectangle) {
	d := a.tsDlg
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	r := centered(window, dp(300), dp(300))
	body := a.dialogFrame(c, r, "tilesetOrderDialog", "Order Tilesets")
	list := image.Rect(body.Min.X, body.Min.Y, body.Max.X-dp(40), body.Max.Y-dp(40))
	ui.Fill(c.Ops(), list, c.Th.InputBg)
	names, rowH := a.tilesetNames(), dp(24)
	d.scroll = max(0, min(d.scroll+d.wheel.Update(c.Gtx, list).Y, len(names)*rowH-list.Dy()))
	for i, name := range names {
		row := image.Rect(list.Min.X, list.Min.Y+i*rowH-d.scroll, list.Max.X, list.Min.Y+(i+1)*rowH-d.scroll)
		if row.Min.Y < list.Min.Y || row.Max.Y > list.Max.Y {
			continue
		}
		id := "tsOrder:" + strconv.Itoa(i)
		ui.MarkRect(id, row)
		info, reg := a.area(id).Update(c.Gtx, row, pointer.CursorPointer)
		reg()
		if name == d.ed.TilesetName {
			ui.Fill(c.Ops(), row, color.NRGBA{R: 0x2a, G: 0x4a, B: 0x6a, A: 0xff})
		}
		c.TextMid(image.Rect(row.Min.X+dp(10), row.Min.Y, row.Max.X, row.Max.Y), name, 12, c.Th.Text, ui.AlignStart)
		if info.Clicked {
			_ = d.ed.SetTileset(name)
		}
	}
	x := list.Max.X + dp(6)
	for i, spec := range []struct {
		id, icon, tip string
		step          int
	}{{"tsOrderUp", "chevron-up", "Move Up", -1}, {"tsOrderDown", "chevron-down", "Move Down", 1}} {
		br := image.Rect(x, list.Min.Y+dp(8+i*34), x+dp(28), list.Min.Y+dp(36+i*34))
		ui.MarkRect(spec.id, br)
		if c.Button(a.bs(spec.id), br, "", ui.ButtonOptions{Kind: ui.ButtonToolbar, Icon: a.icon(spec.icon, iconWhite), IconSize: 16, Tooltip: spec.tip}) {
			a.moveTileset(d.ed.TilesetName, spec.step)
		}
	}
	if a.dialogButton(c, "tsOrderClose", image.Rect(body.Max.X-dp(80), body.Max.Y-dp(32), body.Max.X-dp(8), body.Max.Y-dp(8)), "Close") {
		a.tsDlg = nil
	}
}

func (a *App) drawTiledefs(c *ui.Context, window image.Rectangle) {
	d := a.tsDlg
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	r := centered(window, dp(560), dp(324))
	body := a.dialogFrame(c, r, "tiledefDialog", "Tile Definitions")
	widths := []int{56, 0, 130, 70, 36, 36}
	widths[1] = body.Dx() - dp(56+130+70+36+36)
	cells := func(y, h int) []image.Rectangle {
		x, out := body.Min.X, []image.Rectangle{}
		for i, w := range widths {
			if i != 1 {
				w = dp(w)
			}
			out = append(out, image.Rect(x+dp(6), y, x+w-dp(2), y+h))
			x += w
		}
		return out
	}
	headH, rowH := dp(22), dp(22)
	ui.Fill(c.Ops(), image.Rect(body.Min.X, body.Min.Y, body.Max.X, body.Min.Y+headH), c.Th.PanelHeader)
	for i, cell := range cells(body.Min.Y, headH) {
		c.TextMid(cell, []string{"Visible", "Image", "Prefix", "Type", "X", "Y"}[i], 11, c.Th.TextDim, ui.AlignStart)
	}
	list := image.Rect(body.Min.X, body.Min.Y+headH, body.Max.X, body.Max.Y-dp(44))
	ui.Fill(c.Ops(), list, c.Th.InputBg)
	var scripts []level.ScriptTiledef
	for _, s := range d.ed.ScriptTiledefs() {
		if s.Applies {
			scripts = append(scripts, s)
		}
	}
	count := len(d.ed.Tiledefs) + len(scripts)
	d.scroll = max(0, min(d.scroll+d.wheel.Update(c.Gtx, list).Y, count*rowH-list.Dy()))
	for i := range count {
		row := image.Rect(list.Min.X, list.Min.Y+i*rowH-d.scroll, list.Max.X, list.Min.Y+(i+1)*rowH-d.scroll)
		if row.Min.Y < list.Min.Y || row.Max.Y > list.Max.Y {
			continue
		}
		n := i - len(d.ed.Tiledefs)
		var def level.Tiledef
		fg, selected, id := c.Th.Text, i == d.sel, "tiledef:"+strconv.Itoa(i)
		if n < 0 {
			def = d.ed.Tiledefs[i]
		} else {
			def, fg, selected = scripts[n].Tiledef, c.Th.TextDim, n == d.script
		}
		ui.MarkRect(id, row)
		info, reg := a.area(id).Update(c.Gtx, row, pointer.CursorPointer)
		reg()
		if selected {
			ui.Fill(c.Ops(), row, color.NRGBA{R: 0x3a, G: 0x4a, B: 0x5a, A: 0xff})
		}
		cs := cells(row.Min.Y, rowH)
		kind, x, y := "Default", "-", "-"
		if def.Overlay {
			kind, x, y = "Overlay", strconv.Itoa(def.X), strconv.Itoa(def.Y)
		}
		for j, s := range []string{def.Image, def.Prefix, kind, x, y} {
			c.TextMid(cs[j+1], s, 11, fg, ui.AlignStart)
		}
		if n < 0 {
			box := image.Rect(cs[0].Min.X+dp(10), row.Min.Y, cs[0].Min.X+dp(26), row.Max.Y)
			if v := c.Checkbox(a.bs("tiledefVisible:"+strconv.Itoa(i)), box, "", def.Visible); v != def.Visible {
				d.ed.Tiledefs[i].Visible = v
				a.applyDialogTiledefs()
			}
		} else {
			c.TextMid(cs[0], "NPC", 11, fg, ui.AlignStart)
		}
		if info.Clicked || info.Double {
			if n < 0 {
				d.sel, d.script = i, -1
			} else {
				d.sel, d.script = -1, n
			}
		}
		if info.Double {
			if n < 0 {
				a.openTiledefForm(i, def)
			} else {
				a.openTiledefForm(-1, def)
			}
		}
	}
	x := body.Min.X + dp(8)
	button := func(id, label string) bool {
		br := image.Rect(x, body.Max.Y-dp(34), x+dp(68), body.Max.Y-dp(8))
		x += dp(74)
		return a.dialogButton(c, id, br, label)
	}
	selected := d.sel >= 0 && d.sel < len(d.ed.Tiledefs)
	if button("tiledefAdd", "Add") {
		a.openTiledefForm(-1, level.Tiledef{Visible: true})
	}
	if button("tiledefEdit", "Edit") && selected {
		a.openTiledefForm(d.sel, d.ed.Tiledefs[d.sel])
	}
	if button("tiledefImport", "Import") {
		a.pickFile(func(name string, data []byte) {
			if defs, err := parseTiledefs(data); err != nil {
				a.status = name + " is not a tile definition list"
			} else if a.tsDlg == d {
				d.ed.Tiledefs, d.sel = defs, -1
				a.applyDialogTiledefs()
			}
		}, ".json")
	}
	if button("tiledefExport", "Export") {
		a.exportFile("tiledefs.json", marshalTiledefs(d.ed.Tiledefs))
	}
	if button("tiledefDelete", "Delete") && selected {
		d.ed.Tiledefs = slices.Delete(slices.Clone(d.ed.Tiledefs), d.sel, d.sel+1)
		d.sel = min(d.sel, len(d.ed.Tiledefs)-1)
		a.applyDialogTiledefs()
	}
	if a.dialogButton(c, "tiledefClose", image.Rect(body.Max.X-dp(76), body.Max.Y-dp(34), body.Max.X-dp(8), body.Max.Y-dp(8)), "Close") {
		a.tsDlg = nil
	}
}

func (a *App) drawTiledefForm(c *ui.Context, window image.Rectangle) {
	d, f := a.tsDlg, a.tsDlg.form
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	r := centered(window, dp(440), dp(200))
	body := a.dialogFrame(c, r, "tiledefForm", "Edit Tile Definition")
	row := func(i int) image.Rectangle {
		return image.Rect(body.Min.X+dp(14), body.Min.Y+dp(12+i*36), body.Max.X-dp(14), body.Min.Y+dp(38+i*36))
	}
	label := func(at image.Rectangle, x int, s string) {
		c.TextMid(image.Rect(at.Min.X+dp(x), at.Min.Y, at.Min.X+dp(x+60), at.Max.Y), s, 12, c.Th.TextDim, ui.AlignStart)
	}
	first, second, third := row(0), row(1), row(2)
	label(first, 0, "Image:")
	name, _ := c.Input(&f.image, image.Rect(first.Min.X+dp(60), first.Min.Y, first.Max.X-dp(76), first.Max.Y), f.start.Image, "")
	if a.dialogButton(c, "tiledefBrowse", image.Rect(first.Max.X-dp(68), first.Min.Y, first.Max.X, first.Max.Y), "Browse") {
		f.images, f.picking, f.scroll = tiledefImages(a.customTilesetNames()), true, 0
	}
	label(second, 0, "Prefix:")
	prefix, _ := c.Input(&f.prefix, image.Rect(second.Min.X+dp(60), second.Min.Y, second.Max.X, second.Max.Y), f.start.Prefix, "")
	label(third, 0, "Type:")
	kinds, kind := []string{"0 - Default Style", "2 - Overlay"}, 0
	if f.overlay {
		kind = 1
	}
	a.dropdownButton(c, "tiledefType", image.Rect(third.Min.X+dp(60), third.Min.Y, third.Min.X+dp(220), third.Max.Y), kinds[kind], kinds, kind, func(i int) { f.overlay = i == 1 })
	label(third, 232, "X:")
	xs, _ := c.Input(&f.x, image.Rect(third.Min.X+dp(252), third.Min.Y, third.Min.X+dp(308), third.Max.Y), strconv.Itoa(f.start.X), "")
	label(third, 320, "Y:")
	ys, _ := c.Input(&f.y, image.Rect(third.Min.X+dp(340), third.Min.Y, third.Max.X, third.Max.Y), strconv.Itoa(f.start.Y), "")
	ok := image.Rect(body.Max.X-dp(164), body.Max.Y-dp(34), body.Max.X-dp(94), body.Max.Y-dp(8))
	if a.dialogButton(c, "tiledefOK", ok, "OK") {
		if name = strings.TrimSpace(name); name != "" {
			x, _ := strconv.Atoi(strings.TrimSpace(xs))
			y, _ := strconv.Atoi(strings.TrimSpace(ys))
			def := level.Tiledef{Image: name, Prefix: strings.TrimSpace(prefix), Overlay: f.overlay, X: x, Y: y, Visible: f.visible}
			if f.index >= 0 && f.index < len(d.ed.Tiledefs) {
				d.ed.Tiledefs[f.index] = def
			} else {
				d.ed.Tiledefs = append(d.ed.Tiledefs, def)
			}
			a.applyDialogTiledefs()
		}
		d.form = nil
	}
	if a.dialogButton(c, "tiledefCancel", ok.Add(image.Pt(dp(78), 0)), "Cancel") {
		d.form = nil
	}
}

func (a *App) drawTiledefPicker(c *ui.Context, window image.Rectangle) {
	f := a.tsDlg.form
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	r := centered(window, dp(320), window.Dy()*70/100)
	body := a.dialogFrame(c, r, "tiledefPicker", "Pick Image")
	filter, changed := c.Input(&f.filter, image.Rect(body.Min.X+dp(8), body.Min.Y+dp(6), body.Max.X-dp(8), body.Min.Y+dp(32)), "", "Filter...")
	if changed {
		f.scroll = 0
	}
	var rows []string
	for _, name := range f.images {
		if strings.Contains(strings.ToLower(name), strings.ToLower(filter)) {
			rows = append(rows, name)
		}
	}
	list, rowH := image.Rect(body.Min.X, body.Min.Y+dp(38), body.Max.X, body.Max.Y-dp(40)), dp(24)
	f.scroll = max(0, min(f.scroll+f.wheel.Update(c.Gtx, list).Y, len(rows)*rowH-list.Dy()))
	for i := f.scroll / rowH; i < len(rows); i++ {
		row := image.Rect(list.Min.X, list.Min.Y+i*rowH-f.scroll, list.Max.X-dp(10), list.Min.Y+(i+1)*rowH-f.scroll)
		if row.Min.Y >= list.Max.Y {
			break
		}
		if row.Min.Y < list.Min.Y || row.Max.Y > list.Max.Y {
			continue
		}
		id := "tiledefPick:" + strconv.Itoa(i)
		ui.MarkRect(id, row)
		info, reg := a.area(id).Update(c.Gtx, row, pointer.CursorPointer)
		reg()
		if info.Hover {
			ui.Fill(c.Ops(), row, color.NRGBA{R: 0x3a, G: 0x4a, B: 0x5a, A: 0xff})
		}
		c.TextMid(image.Rect(row.Min.X+dp(10), row.Min.Y, row.Max.X, row.Max.Y), rows[i], 12, c.Th.Text, ui.AlignStart)
		if info.Clicked {
			f.image.Editor.SetText(rows[i])
			f.picking = false
		}
	}
	f.scroll = c.Scrollbar(a.bs("tiledefPickScroll"), image.Rect(list.Max.X-dp(10), list.Min.Y, list.Max.X, list.Max.Y), f.scroll, len(rows)*rowH, list.Dy())
	if a.dialogButton(c, "tiledefPickCancel", image.Rect(body.Max.X-dp(80), body.Max.Y-dp(32), body.Max.X-dp(8), body.Max.Y-dp(8)), "Cancel") {
		f.picking = false
	}
}
