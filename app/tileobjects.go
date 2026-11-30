package app

import (
	"encoding/json"
	"image"
	"image/color"
	"io"
	"runtime"
	"strings"

	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

const (
	tileDlgNone = iota
	tileDlgNewGroup
	tileDlgDeleteGroup
	tileDlgNewObject
	tileDlgNoSelection
)

type tileObjectFile struct {
	Order   []string            `json:"order"`
	Objects map[string][]string `json:"objects"`
	Data    level.TileObjectSet `json:"data"`
}

func (a *App) ensureTileObjects() {
	if a.tileObjInit {
		return
	}
	a.tileObjInit = true
	lib, err := level.BuiltinTileObjects()
	if err != nil || lib == nil {
		lib = &level.TileObjectLibrary{Groups: level.TileObjectSet{}, ObjectOrder: map[string][]string{}}
	}
	a.tileObjs = lib.Groups
	a.tileNames = lib.ObjectOrder
	if a.tileNames == nil {
		a.tileNames = map[string][]string{}
	}
	a.tileBuiltin = map[string]bool{}
	for g, objs := range a.tileObjs {
		for n := range objs {
			a.tileBuiltin[g+"/"+n] = true
		}
	}
	if a.tileObjs["Default"] == nil {
		a.tileObjs["Default"] = level.TileObjectGroup{}
	}
	a.tileGroups = []string{"Default"}
	for _, g := range lib.GroupOrder {
		if g != "Default" && a.tileObjs[g] != nil {
			a.tileGroups = append(a.tileGroups, g)
		}
	}
	a.mergeTileObjectStore()
	a.normalizeTileSelection()
}

func (a *App) mergeTileObjectStore() {
	data := a.readTileObjectsStore()
	if len(data) == 0 {
		return
	}
	var store tileObjectFile
	if json.Unmarshal(data, &store) != nil || store.Data == nil {
		return
	}
	for _, g := range store.Order {
		if g == "" {
			continue
		}
		a.ensureTileGroup(g)
		for _, n := range store.Objects[g] {
			a.ensureTileObjectName(g, n)
		}
		for n, o := range store.Data[g] {
			if o == nil {
				continue
			}
			a.ensureTileObjectName(g, n)
			a.tileObjs[g][n] = o
		}
	}
	for g, objs := range store.Data {
		a.ensureTileGroup(g)
		for n, o := range objs {
			if o == nil {
				continue
			}
			a.ensureTileObjectName(g, n)
			a.tileObjs[g][n] = o
		}
	}
}

func (a *App) ensureTileGroup(name string) {
	if name == "" {
		return
	}
	if a.tileObjs == nil {
		a.tileObjs = level.TileObjectSet{}
	}
	if a.tileObjs[name] == nil {
		a.tileObjs[name] = level.TileObjectGroup{}
		for _, g := range a.tileGroups {
			if g == name {
				return
			}
		}
		a.tileGroups = append(a.tileGroups, name)
	}
	if a.tileNames == nil {
		a.tileNames = map[string][]string{}
	}
	if a.tileNames[name] == nil {
		a.tileNames[name] = nil
	}
}

func (a *App) ensureTileObjectName(group, name string) {
	if name == "" {
		return
	}
	a.ensureTileGroup(group)
	for _, n := range a.tileNames[group] {
		if n == name {
			return
		}
	}
	a.tileNames[group] = append(a.tileNames[group], name)
}

func (a *App) normalizeTileSelection() {
	if len(a.tileGroups) == 0 {
		a.tileGroups = []string{"Default"}
	}
	if a.tileObjs == nil {
		a.tileObjs = level.TileObjectSet{}
	}
	if a.tileObjs[a.tileGroups[0]] == nil {
		a.tileObjs[a.tileGroups[0]] = level.TileObjectGroup{}
	}
	if a.tileGroup < 0 || a.tileGroup >= len(a.tileGroups) {
		a.tileGroup = 0
	}
	g := a.tileGroups[a.tileGroup]
	names := a.tileNames[g]
	found := false
	for _, n := range names {
		if n == a.tileObjName {
			found = true
			break
		}
	}
	if !found {
		if len(names) > 0 {
			a.tileObjName = names[0]
		} else {
			a.tileObjName = ""
		}
	}
}

func (a *App) currentTileObject() *level.TileObject {
	a.normalizeTileSelection()
	g := a.tileGroups[a.tileGroup]
	return a.tileObjs[g][a.tileObjName]
}

func (a *App) drawTileObjectsPanel(c *ui.Context, r image.Rectangle, ed *level.Editor) {
	a.ensureTileObjects()
	a.normalizeTileSelection()
	x := r.Min.X + 8
	w := r.Dx() - 16
	y := r.Min.Y + 8
	text := color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}
	labelR := image.Rect(x, y, x+w, y+18)
	ui.MarkRect("tile.group.label", labelR)
	c.Text(labelR, "Group:", 12, text, ui.AlignStart)
	y += 22
	groupRow := image.Rect(x, y, x+w, y+30)
	groupCombo := image.Rect(groupRow.Min.X, groupRow.Min.Y, groupRow.Min.X+173, groupRow.Min.Y+30)
	ui.MarkRect("tile.group", groupCombo)
	group := a.tileGroups[a.tileGroup]
	a.dropdownButton(c, "tileObjGroup", groupCombo, group, a.tileGroups, a.tileGroup, func(i int) {
		a.tileGroup = i
		a.tileObjName = ""
		a.normalizeTileSelection()
	})
	addG := image.Rect(groupRow.Min.X+177, groupRow.Min.Y, groupRow.Min.X+211, groupRow.Min.Y+30)
	delG := image.Rect(groupRow.Min.X+215, groupRow.Min.Y, groupRow.Min.X+249, groupRow.Min.Y+30)
	ui.MarkRect("tile.groupAdd", addG)
	ui.MarkRect("tile.groupDelete", delG)
	panelBtn := color.NRGBA{R: 0x35, G: 0x35, B: 0x35, A: 255}
	btnBorder := color.NRGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 255}
	btnText := color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}
	btn := func(id string, br image.Rectangle, bg, border, fg color.NRGBA, iconName, label string) bool {
		info, reg := a.area(id).Update(c.Gtx, br, pointer.CursorPointer)
		if info.Hover {
			bg = color.NRGBA{R: uint8(min(255, int(bg.R)+16)), G: uint8(min(255, int(bg.G)+16)), B: uint8(min(255, int(bg.B)+16)), A: 255}
		}
		ui.Bevel(c.Ops(), br, bg, border, info.Pressed && info.Hover)
		ic := a.icon(iconName, fg)
		tw := 0
		if label != "" {
			tw = c.Fonts.Measure(c.Gtx, label, 12, "chevyray", 1<<20, ui.AlignStart).X
		}
		if ic != nil {
			total := 16
			if label != "" {
				total = 16 + 4 + tw
			}
			x := br.Min.X + (br.Dx()-total)/2
			iy := br.Min.Y + (br.Dy()-16)/2
			ui.DrawImage(c.Ops(), ic, image.Rect(x, iy, x+16, iy+16), true)
			if label != "" {
				c.TextMid(image.Rect(x+20, br.Min.Y, br.Max.X, br.Max.Y), label, 12, fg, ui.AlignStart)
			}
		} else if label != "" {
			c.TextMid(br, label, 12, fg, ui.AlignCenter)
		}
		reg()
		return info.Clicked
	}
	if btn("tileGroupAdd", addG, panelBtn, btnBorder, btnText, "plus", "") {
		a.tileDlg = tileDlgNewGroup
		a.tileDlgName = ui.InputState{}
		c.Gtx.Execute(key.FocusCmd{Tag: &a.tileDlgName.Editor})
	}
	if btn("tileGroupDelete", delG, panelBtn, btnBorder, btnText, "trash", "") {
		if group != "Default" {
			a.tileDlg = tileDlgDeleteGroup
		}
	}
	y += 36
	labelR = image.Rect(x, y, x+w, y+18)
	ui.MarkRect("tile.object.label", labelR)
	c.Text(labelR, "Object:", 12, text, ui.AlignStart)
	y += 22
	names := a.tileNames[group]
	objItems := names
	objSel := 0
	objValue := ""
	if len(names) == 0 {
		objItems = []string{"— empty —"}
		objValue = "— empty —"
	} else {
		for i, n := range names {
			if n == a.tileObjName {
				objSel = i
				objValue = n
			}
		}
	}
	objRow := image.Rect(x, y, x+w, y+32)
	objCombo := image.Rect(objRow.Min.X, objRow.Min.Y, objRow.Min.X+173, objRow.Min.Y+32)
	ui.MarkRect("tile.object", objCombo)
	a.dropdownButton(c, "tileObjName", objCombo, objValue, objItems, objSel, func(i int) {
		if len(names) > 0 && i < len(names) {
			a.tileObjName = names[i]
		}
	})
	addO := image.Rect(objRow.Min.X+177, objRow.Min.Y, objRow.Min.X+211, objRow.Min.Y+32)
	delO := image.Rect(objRow.Min.X+215, objRow.Min.Y, objRow.Min.X+249, objRow.Min.Y+32)
	ui.MarkRect("tile.objectAdd", addO)
	ui.MarkRect("tile.objectDelete", delO)
	if btn("tileObjAdd", addO, panelBtn, btnBorder, btnText, "plus", "") {
		if a.selection.Active {
			a.tileDlg = tileDlgNewObject
			a.tileDlgName = ui.InputState{}
			c.Gtx.Execute(key.FocusCmd{Tag: &a.tileDlgName.Editor})
		} else {
			a.tileDlg = tileDlgNoSelection
		}
	}
	if a.tileObjName != "" && !a.tileBuiltin[group+"/"+a.tileObjName] {
		if btn("tileObjDelete", delO, panelBtn, btnBorder, btnText, "trash", "") {
			a.deleteTileObject()
		}
	}
	y += 38
	preview := image.Rect(x, y, x+w, y+126)
	ui.MarkRect("tile.preview", preview)
	a.drawTileObjectPreview(c, preview, ed, a.currentTileObject())
	y += 132
	useR := image.Rect(x, y, x+w, y+22)
	ui.MarkRect("tile.useStamp", useR)
	if btn("tileUseObject", useR, color.NRGBA{R: 0x44, G: 0x72, B: 0xc4, A: 255}, color.NRGBA{R: 0x30, G: 0x60, B: 0xa0, A: 255}, iconWhite, "", "Use as Stamp") {
		a.useTileObjectStamp(ed)
	}
	y += 28
	expR := image.Rect(x, y, x+123, y+26)
	impR := image.Rect(x+127, y, x+249, y+26)
	ui.MarkRect("tile.export", expR)
	ui.MarkRect("tile.import", impR)
	if btn("tileExportObjects", expR, panelBtn, btnBorder, btnText, "npc-export", "Export") {
		a.exportTileObjects()
	}
	if btn("tileImportObjects", impR, panelBtn, btnBorder, btnText, "file-import", "Import") {
		a.importTileObjects()
	}
}

func (a *App) drawTileObjectPreview(c *ui.Context, r image.Rectangle, ed *level.Editor, obj *level.TileObject) {
	ui.Fill(c.Ops(), r, color.NRGBA{A: 255})
	if obj == nil || ed == nil || ed.Tileset == nil || obj.Width <= 0 || obj.Height <= 0 {
		return
	}
	scale := min(r.Dx()/obj.Width, r.Dy()/obj.Height)
	if scale < 1 {
		scale = 1
	}
	w, h := obj.Width*scale, obj.Height*scale
	art := image.Rect(r.Min.X+(r.Dx()-w)/2, r.Min.Y+(r.Dy()-h)/2, r.Min.X+(r.Dx()-w)/2+w, r.Min.Y+(r.Dy()-h)/2+h)
	ui.MarkRect("tile.previewArt", art)
	ui.WithClip(c.Ops(), r, func() {
		for y := 0; y < obj.Height; y++ {
			for x := 0; x < obj.Width; x++ {
				idx := 0
				if y < len(obj.Tiles) && x < len(obj.Tiles[y]) {
					idx = obj.Tiles[y][x]
					if idx < 0 {
						idx = 0
					}
				}
				src := ed.TileRect(idx)
				dst := image.Rect(art.Min.X+x*scale, art.Min.Y+y*scale, art.Min.X+(x+1)*scale, art.Min.Y+(y+1)*scale)
				ui.DrawSubImage(c.Ops(), ed.Tileset, src, dst, true)
			}
		}
	})
}

func (a *App) useTileObjectStamp(ed *level.Editor) {
	obj := a.currentTileObject()
	if obj == nil || obj.Width <= 0 || obj.Height <= 0 {
		a.status = "No tile object selected"
		return
	}
	tiles := make([]int, obj.Width*obj.Height)
	for y := 0; y < obj.Height; y++ {
		for x := 0; x < obj.Width; x++ {
			idx := 0
			if y < len(obj.Tiles) && x < len(obj.Tiles[y]) {
				idx = obj.Tiles[y][x]
				if idx < 0 {
					idx = 0
				}
			}
			tiles[y*obj.Width+x] = idx
		}
	}
	a.clipboard = &tileClip{w: obj.Width, h: obj.Height, layer: ed.Layer, layers: [][]int{tiles}}
	a.pasteActive = true
	a.pendingBuiltin = ""
	a.status = "Tile object ready to stamp"
}

func (a *App) deleteTileObject() {
	group := a.tileGroups[a.tileGroup]
	if a.tileObjName == "" || a.tileObjs[group][a.tileObjName] == nil {
		return
	}
	if a.tileBuiltin[group+"/"+a.tileObjName] {
		return
	}
	delete(a.tileObjs[group], a.tileObjName)
	for i, n := range a.tileNames[group] {
		if n == a.tileObjName {
			a.tileNames[group] = append(a.tileNames[group][:i], a.tileNames[group][i+1:]...)
			break
		}
	}
	a.tileObjName = ""
	a.normalizeTileSelection()
	a.saveTileObjects()
}

func (a *App) addTileGroup(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	if a.tileObjs[name] != nil {
		return
	}
	a.tileObjs[name] = level.TileObjectGroup{}
	a.tileNames[name] = nil
	a.tileGroups = append(a.tileGroups, name)
	a.tileGroup = len(a.tileGroups) - 1
	a.tileObjName = ""
	a.saveTileObjects()
}

func (a *App) deleteTileGroup() {
	group := a.tileGroups[a.tileGroup]
	if group == "Default" {
		return
	}
	delete(a.tileObjs, group)
	delete(a.tileNames, group)
	for i, g := range a.tileGroups {
		if g == group {
			a.tileGroups = append(a.tileGroups[:i], a.tileGroups[i+1:]...)
			break
		}
	}
	a.tileGroup = 0
	a.tileObjName = ""
	a.normalizeTileSelection()
	a.saveTileObjects()
}

func (a *App) addTileObjectFromSelection(name string) {
	name = strings.TrimSpace(name)
	ed := a.activeLevel()
	if name == "" || ed == nil || !a.selection.Active {
		return
	}
	x1, y1, x2, y2 := a.selection.Normalized()
	w, h := x2-x1+1, y2-y1+1
	obj := &level.TileObject{Width: w, Height: h}
	for y := 0; y < h; y++ {
		row := make([]int, w)
		for x := 0; x < w; x++ {
			row[x] = ed.Level.GetTile(ed.Layer, x1+x, y1+y)
		}
		obj.Tiles = append(obj.Tiles, row)
	}
	group := a.tileGroups[a.tileGroup]
	a.ensureTileGroup(group)
	a.ensureTileObjectName(group, name)
	a.tileObjs[group][name] = obj
	a.tileObjName = name
	a.saveTileObjects()
	a.status = "Saved tile object " + name
}

func (a *App) saveTileObjects() {
	store := tileObjectFile{Order: a.tileGroups, Objects: a.tileNames, Data: a.tileObjs}
	data, err := json.Marshal(store)
	if err != nil {
		return
	}
	a.writeTileObjectsStore(data)
}

func (a *App) exportTileObjects() {
	out := map[string]level.TileObjectGroup{}
	for g, objs := range a.tileObjs {
		for n, o := range objs {
			if a.tileBuiltin[g+"/"+n] {
				continue
			}
			if out[g] == nil {
				out[g] = level.TileObjectGroup{}
			}
			out[g][n] = o
		}
	}
	if len(out) == 0 {
		a.status = "No custom tile objects to export"
		return
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return
	}
	if runtime.GOOS == "js" {
		downloadFile("tileobjects.json", data)
	} else {
		a.saveBytesNative("tileobjects.json", data)
	}
}

func (a *App) importTileObjects() {
	if a.explorer != nil && runtime.GOOS != "js" {
		ex := a.explorer
		go func() {
			rc, err := chooseFile(ex, ".json")
			if err != nil || rc == nil {
				return
			}
			data, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return
			}
			a.queueUI(func() {
				a.mergeTileObjectsJSON(data)
				a.win.Invalidate()
			})
		}()
		return
	}
	pickJSONFile(".json", func(name string, data []byte) {
		a.queueUI(func() {
			a.mergeTileObjectsJSON(data)
			a.win.Invalidate()
		})
	})
}

func (a *App) mergeTileObjectsJSON(data []byte) {
	var plain map[string]level.TileObjectGroup
	if json.Unmarshal(data, &plain) == nil && plain != nil {
		for g, objs := range plain {
			a.ensureTileGroup(g)
			for n, o := range objs {
				if o == nil {
					continue
				}
				a.ensureTileObjectName(g, n)
				a.tileObjs[g][n] = o
				a.tileGroup = indexOfString(a.tileGroups, g)
				a.tileObjName = n
			}
		}
		a.normalizeTileSelection()
		a.saveTileObjects()
		a.status = "Imported tile objects"
		return
	}
	var store tileObjectFile
	if json.Unmarshal(data, &store) == nil && store.Data != nil {
		for _, g := range store.Order {
			a.ensureTileGroup(g)
		}
		for g, objs := range store.Data {
			a.ensureTileGroup(g)
			for n, o := range objs {
				if o == nil {
					continue
				}
				a.ensureTileObjectName(g, n)
				a.tileObjs[g][n] = o
			}
		}
		a.normalizeTileSelection()
		a.saveTileObjects()
		a.status = "Imported tile objects"
		return
	}
	a.status = "Invalid tile object file"
}

func indexOfString(list []string, s string) int {
	for i, v := range list {
		if v == s {
			return i
		}
	}
	return 0
}

func (a *App) drawTileObjectDialog(c *ui.Context, window image.Rectangle) {
	if a.tileDlg == tileDlgNone {
		return
	}
	a.modalBlockOnly(c, window)
	dp := func(v int) int { return c.Gtx.Metric.Dp(unit.Dp(v)) }
	w, h := dp(260), dp(108)
	titleH := dp(20)
	padX, titleY, bodyY, btnY := dp(19), dp(15), dp(35), dp(69)
	switch a.tileDlg {
	case tileDlgDeleteGroup, tileDlgNoSelection:
		w, h = dp(280), dp(109)
		titleH = dp(19)
		padX, titleY, bodyY, btnY = dp(21), dp(17), dp(36), dp(68)
	}
	r := centered(window, w, h)
	ui.MarkRect("tile.prompt", r)
	ui.Fill(c.Ops(), r, color.NRGBA{R: 0x2b, G: 0x2b, B: 0x2b, A: 255})
	ui.Stroke(c.Ops(), r, 1, color.NRGBA{R: 0x40, G: 0x40, B: 0x40, A: 255})
	title := ""
	switch a.tileDlg {
	case tileDlgNewGroup:
		title = "New Group"
	case tileDlgDeleteGroup:
		title = "Delete Group"
	case tileDlgNewObject:
		title = "New Tile Object"
	case tileDlgNoSelection:
		title = "No Selection"
	}
	titleR := image.Rect(r.Min.X+padX, r.Min.Y+titleY, r.Max.X-padX, r.Min.Y+titleY+titleH)
	ui.MarkRect("tile.prompt.title", titleR)
	c.Text(titleR, title, 13, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, ui.AlignStart)
	body := r.Min.Y + bodyY
	if a.tileDlg == tileDlgDeleteGroup {
		group := a.tileGroups[a.tileGroup]
		c.Text(image.Rect(r.Min.X+padX, body, r.Max.X-padX, body+dp(20)), "Delete group \""+group+"\"?", 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, ui.AlignStart)
	} else if a.tileDlg == tileDlgNoSelection {
		c.Text(image.Rect(r.Min.X+padX, body, r.Max.X-padX, body+dp(20)), "Make a tile selection first.", 12, color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 255}, ui.AlignStart)
	} else {
		ir := image.Rect(r.Min.X+padX, body, r.Max.X-padX, body+dp(24))
		ui.MarkRect("tile.prompt.input", ir)
		hint := "Group name"
		if a.tileDlg == tileDlgNewObject {
			hint = "Object name"
		}
		c.Input(&a.tileDlgName, ir, a.tileDlgName.Editor.Text(), hint)
	}
	okW := dp(40)
	if a.tileDlg == tileDlgDeleteGroup {
		okW = dp(61)
	}
	okR := image.Rect(r.Max.X-padX-okW, r.Min.Y+btnY, r.Max.X-padX, r.Min.Y+btnY+dp(24))
	ui.MarkRect("tile.prompt.ok", okR)
	okLabel := "OK"
	if a.tileDlg == tileDlgDeleteGroup {
		okLabel = "Delete"
	}
	if c.Button(a.bs("tileDlgOK"), okR, okLabel, ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		switch a.tileDlg {
		case tileDlgNewGroup:
			a.addTileGroup(a.tileDlgName.Editor.Text())
		case tileDlgDeleteGroup:
			a.deleteTileGroup()
		case tileDlgNewObject:
			a.addTileObjectFromSelection(a.tileDlgName.Editor.Text())
		}
		a.tileDlg = tileDlgNone
	}
	if a.tileDlg == tileDlgDeleteGroup || a.tileDlg == tileDlgNoSelection {
		return
	}
	cancelR := image.Rect(okR.Min.X-dp(8)-dp(61), okR.Min.Y, okR.Min.X-dp(8), okR.Max.Y)
	ui.MarkRect("tile.prompt.cancel", cancelR)
	if c.Button(a.bs("tileDlgCancel"), cancelR, "Cancel", ui.ButtonOptions{Kind: ui.ButtonDialog}) {
		a.tileDlg = tileDlgNone
	}
}
