package app

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type levelKey struct{ action, label, def string }

// levelKeyDefs lists the level editor shortcuts; entries without an action are section headings.
var levelKeyDefs = []levelKey{
	{label: "Editor"},
	{"undo", "Undo", "ctrl+z"}, {"redo", "Redo", "ctrl+y"}, {"save", "Save", "ctrl+s"}, {"copy", "Copy", "ctrl+c"}, {"cut", "Cut", "ctrl+x"}, {"paste", "Paste", "ctrl+v"},
	{"delete", "Delete", "Delete"}, {"playMode", "Play Mode", "F4"}, {"about", "About", "F1"}, {"settings", "Settings", "F2"},
	{"selectTool", "Select Tool", "s"}, {"drawTool", "Draw Tool", "d"}, {"eraseTool", "Erase Tool", "e"}, {"fillTool", "Flood Fill Tool", "f"},
	{"toggleGrid", "Toggle Grid", "g"}, {"centerView", "Center View", "c"}, {"snapGrid", "Snap to Grid", "m"}, {"swapTiles", "Swap Primary/Secondary Tile", "x"},
	{label: "Play Mode"},
	{"openChat", "Open Chat", "Enter"}, {"debugInfo", "Debug Info", "1"}, {"debugOverlay", "Debug Overlay", "2"}, {"editBypass", "Edit Bypass", "3"}, {"grab", "Grab/Interact", "e"}, {"hide", "Hide/Unhide", "e"},
}

var refKeyNames = map[key.Name]string{
	key.NameDeleteForward: "Delete", key.NameDeleteBackward: "Backspace", key.NameEscape: "Escape", key.NameReturn: "Enter", key.NameEnter: "Enter", key.NameSpace: " ", key.NameTab: "Tab",
	key.NameUpArrow: "ArrowUp", key.NameDownArrow: "ArrowDown", key.NameLeftArrow: "ArrowLeft", key.NameRightArrow: "ArrowRight", key.NameHome: "Home", key.NameEnd: "End", key.NamePageUp: "PageUp", key.NamePageDown: "PageDown",
}

func (a *App) levelBinding(action string) string {
	if b := a.levelKeys[action]; b != "" {
		return b
	}
	for _, d := range levelKeyDefs {
		if d.action == action {
			return d.def
		}
	}
	return ""
}

func refKeyName(name key.Name) string {
	if s, ok := refKeyNames[name]; ok {
		return s
	}
	if s := string(name); len(s) == 1 {
		return strings.ToLower(s)
	}
	return string(name)
}

// refBinding writes a key press the way level shortcuts are stored.
func refBinding(ke key.Event) string {
	out := ""
	for _, m := range []struct {
		mod  key.Modifiers
		name string
	}{{key.ModShortcut, "ctrl+"}, {key.ModShift, "shift+"}, {key.ModAlt, "alt+"}} {
		if ke.Modifiers&m.mod != 0 {
			out += m.name
		}
	}
	return out + refKeyName(ke.Name)
}

func splitBinding(binding string) (mods key.Modifiers, name string) {
	if binding == "+" {
		return 0, "+"
	}
	parts := strings.Split(binding, "+")
	for _, p := range parts[:len(parts)-1] {
		mods |= map[string]key.Modifiers{"ctrl": key.ModShortcut, "shift": key.ModShift, "alt": key.ModAlt}[strings.ToLower(p)]
	}
	return mods, parts[len(parts)-1]
}

func matchBinding(ke key.Event, binding string) bool {
	mods, name := splitBinding(binding)
	if binding == "+" || binding == "-" {
		return string(ke.Name) == binding
	}
	return name != "" && ke.Modifiers&(key.ModShortcut|key.ModShift|key.ModAlt) == mods && strings.EqualFold(refKeyName(ke.Name), name)
}

func (a *App) levelKeyIs(ke key.Event, action string) bool {
	return matchBinding(ke, a.levelBinding(action))
}

// levelKeyFilters asks the window for every key bound to a level shortcut.
func (a *App) levelKeyFilters() (out []key.Filter) {
	for _, d := range levelKeyDefs {
		if d.action == "" {
			continue
		}
		for _, binding := range []string{a.levelBinding(d.action), d.def} {
			mods, name := splitBinding(binding)
			names := []key.Name{key.Name(strings.ToUpper(name))}
			if len(name) > 1 {
				names = []key.Name{key.Name(name)}
				for gio, ref := range refKeyNames {
					if strings.EqualFold(ref, name) {
						names = append(names, gio)
					}
				}
			} else if name == " " {
				names = []key.Name{key.NameSpace}
			}
			for _, n := range names {
				out = append(out, key.Filter{Name: n, Required: mods})
			}
		}
	}
	return out
}

func fmtBinding(binding string) string {
	if binding == "" {
		return "—"
	}
	mods, name := splitBinding(binding)
	out := ""
	for _, m := range []struct {
		mod  key.Modifiers
		name string
	}{{key.ModShortcut, "Ctrl+"}, {key.ModShift, "Shift+"}, {key.ModAlt, "Alt+"}} {
		if mods&m.mod != 0 {
			out += m.name
		}
	}
	switch {
	case name == " ":
		return out + "Space"
	case strings.EqualFold(name, "escape"):
		return out + "Esc"
	case strings.EqualFold(name, "delete"):
		return out + "Del"
	case len(name) > 1:
		return out + strings.ToUpper(name[:1]) + name[1:]
	}
	return out + name
}

func (a *App) levelTip(label, action string) string {
	return fmt.Sprintf("%s (%s)", label, fmtBinding(a.levelBinding(action)))
}

// handleLevelKey runs a level editor shortcut and swallows keys that were rebound away from their action.
func (a *App) handleLevelKey(ke key.Event) bool {
	if ke.State != key.Press || a.active < 0 || a.active >= len(a.docs) || a.docs[a.active].Kind != KindLevel || a.anyModal() || a.linkPick != nil {
		return false
	}
	ed := a.docs[a.active].Level
	if a.playMode {
		switch {
		case a.levelKeyIs(ke, "playMode"):
			a.togglePlay()
		case ke.Name == key.NameF4:
		default:
			return false
		}
		return true
	}
	run := map[string]func(){
		"undo": func() { ed.Undo() }, "redo": func() { ed.Redo() }, "save": a.saveActive, "delete": a.deleteSelection, "playMode": a.togglePlay,
		"copy": func() { a.copySelection(false) }, "cut": func() { a.copySelection(true) }, "paste": a.pasteSelection,
		"about":      func() { a.closeModals(); a.showAbout = true },
		"settings":   func() { a.closeModals(); a.showSettings = true },
		"selectTool": func() { ed.Tool = level.ToolSelect }, "drawTool": func() { ed.Tool = level.ToolDraw }, "eraseTool": func() { ed.Tool = level.ToolEraser }, "fillTool": func() { ed.Tool = level.ToolFill },
		"toggleGrid": func() { ed.ShowGrid = !ed.ShowGrid }, "centerView": func() { ed.CenterPending = true }, "snapGrid": func() { ed.Snap = !ed.Snap }, "swapTiles": func() { a.swapSelectedTiles(ed) },
	}
	for _, d := range levelKeyDefs {
		if f := run[d.action]; f != nil && a.levelKeyIs(ke, d.action) {
			f()
			return true
		}
	}
	for _, d := range levelKeyDefs {
		if run[d.action] != nil && matchBinding(ke, d.def) {
			return true
		}
	}
	return false
}

var playTileColors = map[int]uint32{0: 0xa0a0a0, 22: 0xff0000, 20: 0xff8c00, 21: 0xb4ff00, 2: 0xff00c8, 3: 0x00b4ff, 4: 0x00dcdc, 5: 0x00b4b4, 6: 0x00a03c, 7: 0xc85000, 8: 0x50a0ff, 9: 0x0050b4, 10: 0x0050b4, 11: 0x0064dc, 12: 0xff5000}

// drawPlayDebug draws the collision overlay and mouse tile and returns the text they add to the debug line.
func (a *App) drawPlayDebug(c *ui.Context, r image.Rectangle, ed *level.Editor, zoom float64) (extra string) {
	pass := pointer.PassOp{}.Push(c.Ops())
	info, _ := a.area("playDebugMouse").Update(c.Gtx, r, pointer.CursorDefault)
	pass.Pop()
	defer clip.Rect(r).Push(c.Ops()).Pop()
	origin := r.Min.Add(image.Pt(ed.PanX, ed.PanY))
	at := func(x0, y0, x1, y1 float64) image.Rectangle {
		return image.Rect(int(x0*zoom), int(y0*zoom), int(x1*zoom), int(y1*zoom)).Add(origin)
	}
	box := func(rect image.Rectangle, rgb uint32, fill, line uint8) {
		col := rgbColor(rgb)
		col.A = fill
		ui.Fill(c.Ops(), rect, col)
		col.A = line
		ui.Stroke(c.Ops(), rect, 1, col)
	}
	if a.playColDebug {
		step := level.Scaled(16, zoom)
		x0, y0 := max(0, -ed.PanX/step-1), max(0, -ed.PanY/step-1)
		for ty := y0; ty <= min(ed.Level.Height-1, y0+r.Dy()/step+3); ty++ {
			for tx := x0; tx <= min(ed.Level.Width-1, x0+r.Dx()/step+3); tx++ {
				has := false
				for li := range ed.Level.Layers {
					has = has || ed.Level.GetTile(li, tx, ty) >= 0
				}
				if !has {
					continue
				}
				kind := ed.TileTypeAt(float64(tx*16), float64(ty*16))
				rgb, ok := playTileColors[kind]
				if !ok {
					rgb = 0xc8c8c8
				}
				cell := at(float64(tx*16), float64(ty*16), float64(tx*16+16), float64(ty*16+16))
				box(cell, rgb, 64, 204)
				size := unit.Sp(max(6, 16*0.55) * float64(zoom))
				c.TextMid(cell.Add(image.Pt(1, 1)), fmt.Sprint(kind), size, color.NRGBA{A: 178}, ui.AlignCenter)
				c.TextMid(cell, fmt.Sprint(kind), size, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, ui.AlignCenter)
			}
		}
		for _, o := range ed.Level.Objects {
			o = ed.Placed(o)
			ox, oy := o.X*16, o.Y*16
			solid := func(x, y, w, h float64) { box(at(x, y, x+w, y+h), 0xa000ff, 51, 230) }
			switch o.Type {
			case levelfmt.ObjChest:
				solid(ox, oy, 32, 32)
			case levelfmt.ObjNPC:
				switch sh := parseNPCShape(o.Code); {
				case sh.kind == 2:
					for ty := range sh.h {
						for tx := range sh.w {
							if i := ty*sh.w + tx; i < len(sh.tiles) && sh.tiles[i] != 0 {
								solid(ox+float64(tx*16), oy+float64(ty*16), 16, 16)
							}
						}
					}
				case sh.kind == 1:
					solid(ox, oy, float64(sh.w), float64(sh.h))
				case strings.Contains(strings.ToLower(o.Code), "showcharacter"):
					solid(ox+8, oy+2, 32, 46)
				default:
					w, h := npcSize(o)
					solid(ox, oy, w, h)
				}
			case levelfmt.ObjLink:
				box(at(ox, oy, ox+float64(max(o.Width, 1)*16), oy+float64(max(o.Height, 1)*16)), 0xffdc00, 38, 230)
			}
		}
		col := color.NRGBA{G: 255, A: 230}
		ui.Stroke(c.Ops(), at(a.playX-8, a.playY, a.playX+8, a.playY+14), 1, col)
	}
	for _, o := range ed.Level.Objects {
		if o.Type == levelfmt.ObjLink && a.playX+8 > o.X*16 && a.playX-8 < (o.X+float64(max(o.Width, 1)))*16 && a.playY+14 > o.Y*16 && a.playY < (o.Y+float64(max(o.Height, 1)))*16 {
			target := o.NextLevel
			if target == "" {
				target = "?"
			}
			extra = "  LINK:" + target
			break
		}
	}
	if a.playMouseTile && info.Hover {
		wx, wy := float64(info.Position.X-ed.PanX)/float64(zoom), float64(info.Position.Y-ed.PanY)/float64(zoom)
		tx, ty := float64(int(wx)/16*16), float64(int(wy)/16*16)
		ui.Stroke(c.Ops(), at(tx, ty, tx+16, ty+16), 1, color.NRGBA{R: 255, G: 255, A: 255})
		extra += fmt.Sprintf("  mouse tile:%d (%.2f,%.2f)", ed.TileTypeAt(wx, wy), wx/16, wy/16)
	}
	return extra
}
