package app

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/audio"
	"github.com/MorenoLand/GScript.Suite2/particle"
	"github.com/MorenoLand/GScript.Suite2/script"
	"github.com/MorenoLand/GScript.Suite2/ui"
	"github.com/oligo/gvcode"
)

type particleTool struct {
	system       *particle.System
	preset       int
	zoom         float64
	panX, panY   float64
	grabbed      bool
	grabPan      f32.Point
	bg           color.NRGBA
	area         ui.PointerArea
	last         time.Time
	code         *gvcode.Editor
	assist       *scriptAssist
	showCode     bool
	nodeGraph    bool
	graph        *particleGraph
	synced       string
	syncedFor    *particle.System
	visualScroll int
	visualH      int
	visualWheel  ui.WheelArea
	selected     int
	modSel       int
	modScroll    int
	dirty        bool
	view         *image.RGBA
	viewW        int
	viewH        int
	bound        map[string]particleBinding
}

// stepArrow paints a small solid triangle centred in r.
func stepArrow(ops *op.Ops, r image.Rectangle, up bool, col color.NRGBA) {
	cx, cy, rise := float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2, float32(2.5)
	if !up {
		rise = -rise
	}
	var path clip.Path
	path.Begin(ops)
	path.MoveTo(f32.Pt(cx-4, cy+rise))
	path.LineTo(f32.Pt(cx+4, cy+rise))
	path.LineTo(f32.Pt(cx, cy-rise))
	path.Close()
	paint.FillShape(ops, col, clip.Outline{Path: path.End()}.Op())
}

// particleBinding identifies what a visual editor input is showing.
type particleBinding struct {
	system                         *particle.System
	selected, mod, particles, mods int
}

func (a *App) drawParticle(c *ui.Context, r image.Rectangle) {
	p := &a.tool.particle
	if p.system == nil {
		p.preset = 0
		p.system = particle.New(particle.Presets[0])
		p.zoom = 1
		p.selected = 0
		p.showCode = true
	}
	ui.Fill(c.Ops(), r, c.Th.WindowBg)
	barH := c.Gtx.Metric.Dp(unit.Dp(40))
	top := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+barH)
	ui.Fill(c.Ops(), top, c.Th.PanelHeader)
	ui.Fill(c.Ops(), image.Rect(top.Min.X, top.Max.Y-1, top.Max.X, top.Max.Y), c.Th.Border)
	x := top.Min.X + 8
	btn := func(id, label string, active bool, w int) bool {
		br := image.Rect(x, top.Min.Y+5, x+w, top.Min.Y+29)
		ok := c.Button(a.bs(id), br, label, ui.ButtonOptions{Kind: ui.ButtonToolbar, Active: active, ActiveFill: color.NRGBA{R: 0x44, G: 0x72, B: 0xc4, A: 0xff}, ActiveText: iconWhite, PadX: 1})
		x += w + 8
		return ok
	}
	if btn("peRaw", "Raw GS2", p.showCode, 62) {
		p.showCode = true
		p.nodeGraph = false
	}
	if c.Button(a.bs("peSync"), image.Rect(x, top.Min.Y+5, x+36, top.Min.Y+29), "->", ui.ButtonOptions{Kind: ui.ButtonToolbar, PadX: 1, Tooltip: "Load current raw GS2 into the visual editor"}) {
		a.syncParticleVisual()
	}
	x += 44
	if btn("peVisual", "Visual Editor", !p.showCode && !p.nodeGraph, 86) {
		p.showCode = false
		p.nodeGraph = false
	}
	if btn("pePause", "Pause", !p.system.Emit, 50) {
		p.system.Emit = !p.system.Emit
	}
	if btn("peExport", "Export", false, 58) {
		a.initParticleExport()
	}
	if btn("peStop", "Stop", false, 46) {
		p.system.Emit = false
		p.system.Clear()
	}

	body := image.Rect(r.Min.X, top.Max.Y, r.Max.X, r.Max.Y)
	leftW := body.Dx() / 2
	left := image.Rect(body.Min.X, body.Min.Y, body.Min.X+leftW, body.Max.Y)
	view := image.Rect(left.Max.X, body.Min.Y, body.Max.X, body.Max.Y)
	ui.Fill(c.Ops(), image.Rect(left.Max.X-1, body.Min.Y, left.Max.X, body.Max.Y), c.Th.Border)
	if p.showCode {
		a.drawParticleCode(c, left, p)
	} else if p.nodeGraph {
		a.drawParticleNodeGraph(c, left, p)
	} else {
		a.drawParticleLeft(c, left, p)
	}
	if !p.showCode {
		p.syncCode()
	}
	a.drawParticleView(c, view, p)
}

func (a *App) drawParticleRaw(c *ui.Context, r image.Rectangle, p *particleTool) {
	ui.Fill(c.Ops(), r, c.Th.InputBg)
	ui.Fill(c.Ops(), image.Rect(r.Max.X-1, r.Min.Y, r.Max.X, r.Max.Y), c.Th.Border)
	code := particle.Source(p.system.Config)
	lines := strings.Split(strings.ReplaceAll(code, "\r\n", "\n"), "\n")
	y := r.Min.Y + 2
	numCol := color.NRGBA{R: 0x85, G: 0x85, B: 0x85, A: 0xff}
	for i, line := range lines {
		if y+16 > r.Max.Y {
			break
		}
		c.Text(image.Rect(r.Min.X+2, y, r.Min.X+38, y+16), strconv.Itoa(i+1), 11, numCol, ui.AlignEnd)
		px := r.Min.X + 44
		for _, tok := range particleTokens(line) {
			w := c.Text(image.Rect(px, y, r.Max.X, y+16), tok.text, 12, tok.col, ui.AlignStart).X
			px += w
			if px > r.Max.X {
				break
			}
		}
		y += 16
	}
}

type particleToken struct {
	text string
	col  color.NRGBA
}

func particleTokens(line string) []particleToken {
	white := color.NRGBA{R: 0xd4, G: 0xd4, B: 0xd4, A: 0xff}
	blue := color.NRGBA{R: 0x56, G: 0x9c, B: 0xd6, A: 0xff}
	purple := color.NRGBA{R: 0xc5, G: 0x86, B: 0xc0, A: 0xff}
	yellow := color.NRGBA{R: 0xdc, G: 0xca, B: 0xa8, A: 0xff}
	light := color.NRGBA{R: 0x9c, G: 0xdc, B: 0xfe, A: 0xff}
	number := color.NRGBA{R: 0xb5, G: 0xce, B: 0xa8, A: 0xff}
	str := color.NRGBA{R: 0xce, G: 0x91, B: 0x78, A: 0xff}
	comment := color.NRGBA{R: 0x6a, G: 0x99, B: 0x55, A: 0xff}
	var out []particleToken
	for i := 0; i < len(line); {
		ch := line[i]
		if ch == '/' && i+1 < len(line) && line[i+1] == '/' {
			out = append(out, particleToken{line[i:], comment})
			break
		}
		if ch == '"' {
			j := i + 1
			for j < len(line) {
				if line[j] == '\\' {
					j += 2
					continue
				}
				if line[j] == '"' {
					j++
					break
				}
				j++
			}
			out = append(out, particleToken{line[i:j], str})
			i = j
			continue
		}
		if ch >= '0' && ch <= '9' {
			j := i
			for j < len(line) && (line[j] >= '0' && line[j] <= '9' || line[j] == '.') {
				j++
			}
			out = append(out, particleToken{line[i:j], number})
			i = j
			continue
		}
		if ch == '_' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' {
			j := i
			for j < len(line) && (line[j] == '_' || line[j] >= 'a' && line[j] <= 'z' || line[j] >= 'A' && line[j] <= 'Z' || line[j] >= '0' && line[j] <= '9') {
				j++
			}
			word := line[i:j]
			col := white
			switch word {
			case "with", "if", "else", "for", "true", "false":
				col = blue
			case "findimg":
				col = purple
			case "addLocalModifier":
				col = yellow
			case "emitter":
				col = light
			}
			out = append(out, particleToken{word, col})
			i = j
			continue
		}
		out = append(out, particleToken{string(ch), white})
		i++
	}
	return out
}

func (a *App) drawParticleLeft(c *ui.Context, r image.Rectangle, p *particleTool) {
	ui.Fill(c.Ops(), r, c.Th.WindowBg)
	if d := p.visualWheel.Update(c.Gtx, r); d.Y != 0 {
		p.visualScroll += d.Y
	}
	if p.visualScroll = max(0, p.visualScroll); p.visualH > 0 {
		p.visualScroll = min(p.visualScroll, max(0, p.visualH-r.Dy()))
	}
	content := r
	content.Min.Y -= p.visualScroll
	defer a.scrollBar(c, "peVisualBar", r, &p.visualScroll, p.visualH)
	defer clip.Rect(r).Push(c.Ops()).Pop()
	cfg := &p.system.Config
	// Preset selector.
	presetNames := make([]string, len(particle.Presets))
	for i := range particle.Presets {
		presetNames[i] = particle.Presets[i].Name
	}
	sel := p.preset
	if sel < 0 || sel >= len(presetNames) {
		sel = 0
	}
	top := image.Rect(r.Min.X+8, content.Min.Y+25, r.Max.X-8, content.Min.Y+59)
	a.dropdownButton(c, "pePreset", top, presetNames[sel], presetNames, sel, func(i int) {
		p.preset = i
		p.system = particle.New(particle.Presets[i])
		p.setCode(particle.Source(p.system.Config))
	})
	btn := func(id string, rect image.Rectangle, label string) bool {
		return c.Button(a.bs(id), rect, label, ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 6})
	}
	if btn("peLoadPreset", image.Rect(r.Min.X+8, content.Min.Y+65, r.Min.X+96, content.Min.Y+92), "Load Preset") {
		if p.preset >= 0 && p.preset < len(particle.Presets) {
			p.system = particle.New(particle.Presets[p.preset])
			p.setCode(particle.Source(p.system.Config))
		}
	}
	if btn("pePreviewEditor", image.Rect(r.Min.X+102, content.Min.Y+65, r.Min.X+206, content.Min.Y+92), "Preview Editor") {
		p.showCode = false
	}
	if btn("peNodeGraph", image.Rect(r.Min.X+212, content.Min.Y+65, r.Min.X+352, content.Min.Y+92), "Node Graph (Alpha)") {
		p.nodeGraph = !p.nodeGraph
		p.showCode = false
	}
	cfg = &p.system.Config
	// bind discards an input's text once it belongs to another system, particle or modifier.
	bind := func(id string) {
		if now := (particleBinding{p.system, p.selected, p.modSel, len(p.system.Config.Particles), len(p.system.Config.Modifiers)}); p.bound[id] != now {
			if p.bound == nil {
				p.bound = map[string]particleBinding{}
			}
			delete(a.inputs, id)
			p.bound[id] = now
		}
	}
	box := func(x0, x1, y0, y1 int, title string) {
		ui.Fill(c.Ops(), image.Rect(x0, y0, x1, y1), c.Th.Panel)
		ui.Stroke(c.Ops(), image.Rect(x0, y0, x1, y1), 1, c.Th.Border)
		c.TextMid(image.Rect(x0+8, y0, x1-8, y0+26), title, 13, c.Th.Text, ui.AlignStart)
	}
	columnW := (r.Dx() - 33) / 2
	leftX0, leftX1 := r.Min.X+8, r.Min.X+8+columnW
	rightX0, rightX1 := leftX1+11, leftX1+11+columnW
	boxY0, sectionH := content.Min.Y+113, 640
	box(leftX0, leftX1, boxY0, boxY0+sectionH, "Emitter")
	box(rightX0, rightX1, boxY0, boxY0+sectionH, "Particle Types")
	ui.MarkRect("peEmitterBox", image.Rect(leftX0, boxY0, leftX1, boxY0+sectionH))
	ui.MarkRect("peParticleBox", image.Rect(rightX0, boxY0, rightX1, boxY0+sectionH))
	f2s := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	number := func(id string, box image.Rectangle, value string) {
		v, err := strconv.ParseFloat(value, 64)
		wheel, wheelReg := a.area(id+"Wheel").Update(c.Gtx, box, pointer.CursorDefault)
		wheelReg()
		side, mid := image.Rect(box.Max.X-20, box.Min.Y, box.Max.X, box.Max.Y), box.Min.Y+box.Dy()/2
		txt, _ := c.Input(a.input(id), image.Rect(box.Min.X, box.Min.Y, side.Min.X, box.Max.Y), value, "")
		arrow := func(key string, r image.Rectangle, up bool) ui.ClickInfo {
			info, reg := a.area(id+key).Update(c.Gtx, r, pointer.CursorPointer)
			reg()
			fill := c.Th.PanelHeader
			if info.Hover {
				fill = c.Th.PanelRaised
			}
			ui.Bevel(c.Ops(), r, fill, c.Th.BorderLight, info.Pressed)
			stepArrow(c.Ops(), r, up, c.Th.Text)
			return info
		}
		up, down := arrow("Up", image.Rect(side.Min.X, side.Min.Y, side.Max.X, mid), true), arrow("Down", image.Rect(side.Min.X, mid, side.Max.X, side.Max.Y), false)
		step := 0.0
		switch {
		case up.Clicked:
			step = 1
		case down.Clicked:
			step = -1
		case wheel.Scroll.Y != 0:
			if step = 1; v != math.Trunc(v) {
				step = 0.01
			}
			if wheel.Scroll.Y > 0 {
				step = -step
			}
		}
		if step != 0 && err == nil {
			txt = f2s(math.Round((v+step)*1e6) / 1e6)
			a.input(id).Editor.SetText(txt)
		}
		if txt != value {
			p.setField(id, txt)
		}
	}
	field := func(x0, x1, y int, label, id, value string, numeric bool) {
		c.TextMid(image.Rect(x0+8, y, x0+120, y+24), label, 12, c.Th.Text, ui.AlignStart)
		box := image.Rect(x0+124, y, x1-10, y+24)
		ui.MarkRect(id, box)
		bind(id)
		if numeric {
			number(id, box, value)
		} else if txt, _ := c.Input(a.input(id), box, value, ""); txt != value {
			p.setField(id, txt)
		}
	}
	y := boxY0 + 32
	for _, f := range []struct{ label, id, value string }{{"delay min", "peDelayMin", f2s(cfg.DelayMin)}, {"delay max", "peDelayMax", f2s(cfg.DelayMax)}, {"particles/tick", "peNrof", strconv.Itoa(cfg.NrofParticles)}, {"max particles", "peMax", strconv.Itoa(cfg.MaxParticles)}, {"layer", "peLayer", strconv.Itoa(cfg.Layer)}} {
		field(leftX0, leftX1, y, f.label, f.id, f.value, true)
		y += 26
	}
	field(leftX0, leftX1, y, "emission offset", "peOffset", "{"+f2s(cfg.Offset[0])+", "+f2s(cfg.Offset[1])+", "+f2s(cfg.Offset[2])+"}", false)
	y += 30
	cfg.EmitAutomatically = c.Checkbox(a.bs("peAuto"), image.Rect(leftX0+8, y, leftX0+240, y+18), "auto emit", cfg.EmitAutomatically)
	y += 22
	cfg.FirstInFront = c.Checkbox(a.bs("peFirst"), image.Rect(leftX0+8, y, leftX0+240, y+18), "First in Front", cfg.FirstInFront)

	// Modifiers live below both columns in the reference two-column layout.
	modTop := boxY0 + sectionH + 8
	sectionX0, sectionX1 := leftX0, rightX1
	ui.MarkRect("peModifiers", image.Rect(sectionX0, modTop, sectionX1, modTop+307))
	c.Text(image.Rect(sectionX0+12, modTop+9, sectionX1-9, modTop+29), "Modifiers", 13, c.Th.Text, ui.AlignStart)
	listX := sectionX0 + 12
	detailW := 180
	detailX := sectionX1 - 9 - detailW
	listW := detailX - 10 - listX
	if listW < 100 {
		listW = 100
	}
	listY := modTop + 36
	rowH := 26
	ui.MarkRect("peModList", image.Rect(listX, listY, listX+listW, listY+5*rowH))
	ui.MarkRect("peModDetail", image.Rect(detailX, listY, detailX+detailW, listY+261))
	listR := image.Rect(listX, listY, listX+listW, listY+5*rowH)
	listWheel, listReg := a.area("peModWheel").Update(c.Gtx, listR, pointer.CursorDefault)
	if len(cfg.Modifiers) > 5 {
		listReg()
		p.modScroll += listWheel.Scroll.Y
	}
	p.modScroll = max(0, min(p.modScroll, (len(cfg.Modifiers)-5)*rowH))
	ui.WithClip(c.Ops(), listR, func() {
		for i, m := range cfg.Modifiers {
			rr := image.Rect(listX, listY+i*rowH-p.modScroll, listX+listW, listY+i*rowH-p.modScroll+rowH-1)
			if !rr.Overlaps(listR) {
				continue
			}
			fill := c.Th.PanelDark
			if i == p.modSel {
				fill = c.Th.SelectionBg
			}
			ui.Fill(c.Ops(), rr, fill)
			ui.Stroke(c.Ops(), rr, 1, c.Th.Border)
			c.TextMid(image.Rect(rr.Min.X+8, rr.Min.Y, rr.Min.X+52, rr.Max.Y), "M"+strconv.Itoa(i), c.Metrics.SmallSize, color.NRGBA{R: 0x99, G: 0xaa, B: 0xdd, A: 255}, ui.AlignStart)
			c.TextMid(image.Rect(rr.Min.X+58, rr.Min.Y, rr.Max.X-8, rr.Max.Y), m.Scope+" "+m.Type+" "+m.Attribute+" "+m.Operation, c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
			info, reg := a.area(fmt.Sprintf("peMod:%d", i)).Update(c.Gtx, rr.Intersect(listR), pointer.CursorPointer)
			reg()
			if info.Clicked {
				p.modSel = i
			}
		}
	})
	a.scrollBar(c, "peModBarScroll", listR, &p.modScroll, len(cfg.Modifiers)*rowH)
	if len(cfg.Modifiers) == 0 {
		c.Text(image.Rect(listX+2, listY+4, listX+listW, listY+22), "(none)", c.Metrics.SmallSize, c.Th.TextDim, ui.AlignStart)
	}
	barY := listY + 5*rowH + 8
	ui.MarkRect("peModBar", image.Rect(listX, barY, listX+listW, barY+28))
	if c.Button(a.bs("peAddMod"), image.Rect(listX, barY, listX+42, barY+28), "Add", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 1}) {
		cfg.Modifiers = append(cfg.Modifiers, particle.Modifier{Scope: "local", Type: "range", Attribute: "alpha", Operation: "replace", MinTime: 0, MaxTime: 1, MinVal: 0.5, MaxVal: 1})
		p.modSel = len(cfg.Modifiers) - 1
	}
	if c.Button(a.bs("peDelMod"), image.Rect(listX+47, barY, listX+112, barY+28), "Remove", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 1}) {
		if p.modSel >= 0 && p.modSel < len(cfg.Modifiers) {
			cfg.Modifiers = append(cfg.Modifiers[:p.modSel], cfg.Modifiers[p.modSel+1:]...)
			p.modSel = clamp(p.modSel, 0, max(0, len(cfg.Modifiers)-1))
		}
	}
	detailY := modTop + 36
	if p.modSel >= 0 && p.modSel < len(cfg.Modifiers) {
		m := &cfg.Modifiers[p.modSel]
		drop := func(label string, dy int, id string, values []string, cur *string) {
			idx := 0
			for i, v := range values {
				if v == *cur {
					idx = i
				}
			}
			c.Text(image.Rect(detailX, detailY+dy+6, detailX+94, detailY+dy+26), label, c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
			a.dropdownButton(c, id, image.Rect(detailX+96, detailY+dy, detailX+180, detailY+dy+30), values[idx], values, idx, func(i int) {
				if i >= 0 && i < len(values) {
					*cur = values[i]
				}
			})
		}
		drop("scope", 5, "peModScope", []string{"local", "global", "emit"}, &m.Scope)
		drop("time type", 40, "peModType", []string{"once", "range", "impulse"}, &m.Type)
		num := func(label string, dy int, id string, val float64, numeric bool) {
			c.Text(image.Rect(detailX, detailY+dy+4, detailX+94, detailY+dy+22), label, c.Metrics.SmallSize, c.Th.Text, ui.AlignStart)
			box := image.Rect(detailX+96, detailY+dy, detailX+180, detailY+dy+24)
			ui.Fill(c.Ops(), box, c.Th.InputBg)
			ui.Stroke(c.Ops(), box, 1, c.Th.Border)
			bind(id)
			if numeric {
				number(id, box, f2s(val))
			} else if v, _ := c.Input(a.input(id), box, f2s(val), ""); v != f2s(val) {
				p.setField(id, v)
			}
		}
		num("range min", 75, "peModMinT", m.MinTime, true)
		num("range max", 104, "peModMaxT", m.MaxTime, true)
		drop("variable", 133, "peModAttr", []string{"x", "y", "z", "movex", "movey", "movez", "angle", "zangle", "speed", "rotation", "spin", "stretchx", "stretchy", "red", "green", "blue", "alpha", "zoom"}, &m.Attribute)
		drop("operator", 168, "peModOp", []string{"replace", "add", "multiply"}, &m.Operation)
		num("value min", 203, "peModMinV", m.MinVal, false)
		num("value max", 232, "peModMaxV", m.MaxVal, false)
	}

	// Particle types.
	pTypeY := boxY0 + 32
	if len(cfg.Particles) > 1 {
		names := make([]string, len(cfg.Particles))
		for i, t := range cfg.Particles {
			names[i] = "Particle " + strconv.Itoa(i+1) + " - " + firstNonEmpty(t.Image, "no image")
		}
		selected := clamp(p.selected, 0, len(names)-1)
		a.dropdownButton(c, "peParticle", image.Rect(rightX0+8, pTypeY, rightX1-10, pTypeY+28), "Particle "+strconv.Itoa(selected+1), names, selected, func(i int) { p.selected = i })
		pTypeY += 34
	}
	if c.Button(a.bs("peAddParticle"), image.Rect(rightX0+8, pTypeY, rightX0+100, pTypeY+24), "Add Particle", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 2}) {
		cfg.Particles = append(cfg.Particles, particle.Template{Image: "light2s.png", Zoom: 1, Alpha: 1, Lifetime: 3, Speed: 2, StretchX: 1, StretchY: 1})
		p.selected = len(cfg.Particles) - 1
	}
	if c.Button(a.bs("peRemoveParticle"), image.Rect(rightX0+106, pTypeY, rightX0+220, pTypeY+24), "Remove Particle", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 2}) {
		if len(cfg.Particles) > 1 && p.selected >= 0 && p.selected < len(cfg.Particles) {
			cfg.Particles = append(cfg.Particles[:p.selected], cfg.Particles[p.selected+1:]...)
			if p.selected >= len(cfg.Particles) {
				p.selected = len(cfg.Particles) - 1
			}
		}
	}
	pTypeY += 42
	if len(cfg.Particles) > 0 {
		if p.selected < 0 || p.selected >= len(cfg.Particles) {
			p.selected = 0
		}
		t := &cfg.Particles[p.selected]
		c.TextMid(image.Rect(rightX0+8, pTypeY, rightX0+120, pTypeY+24), "image", 12, c.Th.Text, ui.AlignStart)
		listed := slices.Index(particleImageNames, t.Image)
		shown, custom := t.Image, t.Image
		if listed >= 0 {
			custom = ""
		} else {
			shown = particleImageNames[0]
		}
		a.dropdownButton(c, "peImage", image.Rect(rightX0+124, pTypeY, rightX1-10, pTypeY+24), shown, particleImageNames, max(0, listed), func(i int) { t.Image = particleImageNames[i] })
		pTypeY += 26
		field(rightX0, rightX1, pTypeY, "custom image", "peCustom", custom, false)
		pTypeY += 26
		for _, f := range []struct {
			label, id, value string
			numeric          bool
		}{{"lifetime", "peLifetime", f2s(t.Lifetime), true}, {"speed", "peSpeed", f2s(t.Speed), true}, {"angle", "peAngle", f2s(t.Angle), false}, {"zangle", "peZAngle", f2s(t.ZAngle), true}, {"zoom", "peZoom", f2s(t.Zoom), true}, {"alpha", "peAlpha", f2s(t.Alpha), true}, {"mode", "peMode", f2s(t.Mode), true}, {"red", "peRed", f2s(t.Red), true}, {"green", "peGreen", f2s(t.Green), true}, {"blue", "peBlue", f2s(t.Blue), true}, {"stretch x", "peStretchX", f2s(t.StretchX), true}, {"stretch y", "peStretchY", f2s(t.StretchY), true}, {"rotation", "peRotation", f2s(t.Rotation), false}, {"spin", "peSpin", f2s(t.Spin), false}, {"layer", "pePLayer", strconv.Itoa(t.Layer), true}} {
			field(rightX0, rightX1, pTypeY, f.label, f.id, f.value, f.numeric)
			pTypeY += 26
		}
		pTypeY -= 26
	}
	if h := max(modTop+307, pTypeY+26) + 8 - content.Min.Y; h != p.visualH {
		p.visualH = h
		c.Gtx.Execute(op.InvalidateCmd{})
	}
}

type particleTint struct {
	name       string
	r, g, b, a int
}

var particleTintCache = map[particleTint]*image.RGBA{}

func particleTinted(img image.Image, name string, r, g, b, a float64) *image.RGBA {
	clamp01 := func(v float64) float64 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	}
	r, g, b, a = clamp01(r), clamp01(g), clamp01(b), clamp01(a)
	key := particleTint{name, int(math.Round(r * 100)), int(math.Round(g * 100)), int(math.Round(b * 100)), int(math.Round(a * 100))}
	if c, ok := particleTintCache[key]; ok {
		return c
	}
	bd := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, bd.Dx(), bd.Dy()))
	for y := 0; y < bd.Dy(); y++ {
		for x := 0; x < bd.Dx(); x++ {
			col := color.NRGBAModel.Convert(img.At(bd.Min.X+x, bd.Min.Y+y)).(color.NRGBA)
			col.R = uint8(float64(col.R) * r)
			col.G = uint8(float64(col.G) * g)
			col.B = uint8(float64(col.B) * b)
			col.A = uint8(float64(col.A) * a)
			dst.Set(x, y, col)
		}
	}
	if len(particleTintCache) > 512 {
		particleTintCache = map[particleTint]*image.RGBA{}
	}
	particleTintCache[key] = dst
	return dst
}

func (a *App) drawParticleView(c *ui.Context, r image.Rectangle, p *particleTool) {
	ui.MarkRect("particle.view", r)
	now := c.Gtx.Now
	if p.last.IsZero() {
		p.last = now
	}
	dt := now.Sub(p.last).Seconds()
	p.last = now
	if dt > 0.25 {
		dt = 0
	}
	p.system.Update(min(dt, 1.0/30))
	sounds := p.system.Sounds()
	slices.Sort(sounds)
	for _, name := range slices.Compact(sounds) {
		audio.Play(name)
	}
	if p.zoom <= 0 {
		p.zoom = 1
	}
	if p.bg.A == 0 {
		p.bg = particleDefaultBg
	}
	info, reg := a.area("peViewport").Update(c.Gtx, r, pointer.CursorGrab)
	reg()
	if info.Started {
		p.grabbed, p.grabPan = true, f32.Pt(float32(p.panX), float32(p.panY))
	}
	if p.grabbed && (info.Dragging || info.Released) {
		d := info.Position.Sub(info.Origin)
		p.panX, p.panY = float64(p.grabPan.X)+float64(d.X), float64(p.grabPan.Y)+float64(d.Y)
	}
	if info.Released || !info.Pressed {
		p.grabbed = false
	}
	if info.ScrollSteps != 0 {
		p.zoomAt(float64(info.ScrollAt.X)-float64(r.Dx())/2, float64(info.ScrollAt.Y)-float64(r.Dy())/2, info.ScrollSteps)
	}
	if info.RightClick && !info.Pressed {
		a.openColorDialog("Canvas Background", p.bg, func(col color.NRGBA) { p.bg = col })
	}
	view := renderParticleViewport(p, r.Dx(), r.Dy())
	ui.DrawImage(c.Ops(), view, r, true)
	if c.Button(a.bs("peResetView"), image.Rect(r.Min.X+4, r.Min.Y+4, r.Min.X+90, r.Min.Y+34), "Reset View", ui.ButtonOptions{Kind: ui.ButtonToolbar, PadX: 2}) {
		p.zoom, p.panX, p.panY, p.bg = 1, 0, 0, particleDefaultBg
	}
	c.Text(image.Rect(r.Min.X+10, r.Max.Y-24, r.Max.X-10, r.Max.Y-6), "Scroll to zoom, drag to pan", c.Metrics.SmallSize, color.NRGBA{R: 230, G: 230, B: 230, A: 184}, ui.AlignStart)
}

var particleDefaultBg = color.NRGBA{G: 0x64, A: 255}

func (p *particleTool) zoomAt(x, y float64, steps int) {
	for ; steps != 0; steps -= max(-1, min(1, steps)) {
		factor := 1.1
		if steps > 0 {
			factor = 0.9
		}
		next := max(0.1, min(10, p.zoom*factor))
		p.panX, p.panY, p.zoom = x-(x-p.panX)/p.zoom*next, y-(y-p.panY)/p.zoom*next, next
	}
}

func renderParticleViewport(p *particleTool, w, h int) *image.RGBA {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if p.view == nil || p.viewW != w || p.viewH != h {
		p.view = image.NewRGBA(image.Rect(0, 0, w, h))
		p.viewW, p.viewH = w, h
	}
	img := p.view
	bg := p.bg
	if bg.A == 0 {
		bg = particleDefaultBg
	}
	copy(img.Pix, []byte{bg.R, bg.G, bg.B, 255})
	for n := 4; n < len(img.Pix); n *= 2 {
		copy(img.Pix[n:], img.Pix[:n])
	}
	view := p.zoom
	if view <= 0 {
		view = 1
	}
	originX := float64(w)/2 + p.panX
	originY := float64(h)/2 + p.panY
	light := func(v uint8) uint8 { return uint8(float64(v) + 0.4*float64(255-v)) }
	grid := []byte{light(bg.R), light(bg.G), light(bg.B), 153}
	fillWorld := func(x0, y0, x1, y1 float64) {
		for y := max(0, lgRound(originY+y0*view)); y < min(h, max(lgRound(originY+y1*view), lgRound(originY+y0*view)+1)); y++ {
			for x := max(0, lgRound(originX+x0*view)); x < min(w, max(lgRound(originX+x1*view), lgRound(originX+x0*view)+1)); x++ {
				blendPremul(img.Pix[y*img.Stride+x*4:y*img.Stride+x*4+4], grid)
			}
		}
	}
	for y := math.Floor(-originY/view/4) * 4; originY+y*view < float64(h); y += 4 {
		fillWorld(0, y, 1, y+2)
	}
	for x := math.Floor(-originX/view/4) * 4; originX+x*view < float64(w); x += 4 {
		fillWorld(x, 0, x+2, 1)
	}
	for v := 1.5; v < 1024.5; v += 4 {
		fillWorld(1024, v, 1025, min(v+2, 1024.5))
		fillWorld(v, 1024, min(v+2, 1024.5), 1025)
	}
	drawParticles(img, p.system, originX, originY, view)
	return img
}

func blendParticlePixel(dst, src []byte, mode float64) {
	sa, da := int(src[3]), int(dst[3])
	for i := 0; i < 3; i++ {
		v := int(src[i]) + int(dst[i])*(255-sa)/255
		if mode == 2 {
			v = (int(src[i])*(255-da) + int(dst[i])*(255-sa) + int(src[i])*int(dst[i])) / 255
		}
		dst[i] = uint8(min(v, 255))
	}
	dst[3] = uint8(min(sa+da*(255-sa)/255, 255))
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (a *App) drawParticleCode(c *ui.Context, r image.Rectangle, p *particleTool) {
	ui.Fill(c.Ops(), r, c.Th.PanelDark)
	ui.Fill(c.Ops(), image.Rect(r.Min.X, r.Min.Y, r.Min.X+1, r.Max.Y), c.Th.Border)
	if p.code == nil {
		p.code = newParticleCodeEditor(particle.Source(p.system.Config))
	}
	codeR := image.Rect(r.Min.X+1, r.Min.Y, r.Max.X, r.Max.Y)
	if a.layoutScriptEditor(c, codeR, &p.assist, p.code) {
		p.system = particle.New(particle.Parse(p.code.Text()))
		p.preset = -1
	}
}

func (a *App) syncParticleVisual() {
	p := &a.tool.particle
	if p.code != nil {
		code := p.code.Text()
		if !strings.Contains(strings.ToLower(code), "particle") {
			a.status = "Could not find an editable emitter in the current code"
			return
		}
		p.system, p.preset = particle.New(particle.Parse(code)), -1
	}
	p.showCode, p.nodeGraph = false, false
}

func newParticleCodeEditor(code string) *gvcode.Editor {
	ed := &gvcode.Editor{}
	ed.WithOptions(
		gvcode.WrapLine(false),
		gvcode.WithFont(font.Font{Typeface: "chevyray"}),
		gvcode.WithTextSize(unit.Sp(12)),
		gvcode.WithLineHeight(0, 16.0/12.0),
		gvcode.WithTabWidth(2),
		gvcode.WithSoftTab(true),
		gvcode.WithLineNumber(true),
		gvcode.WithGutterGap(unit.Dp(16)),
		gvcode.WithColorScheme(codeColorScheme(codeSchemeName)),
		gvcode.WithDefaultGutters(),
	)
	ed.SetText(code)
	ed.SetSyntaxTokens(script.Highlight(code)...)
	return ed
}

func (p *particleTool) setCode(text string) {
	if p.code == nil {
		p.code = newParticleCodeEditor(text)
		return
	}
	p.code.SetText(text)
	p.code.SetSyntaxTokens(script.Highlight(text)...)
}

// syncCode regenerates the script after a visual edit changes the running configuration.
func (p *particleTool) syncCode() {
	data, err := json.Marshal(p.system.Config)
	if err != nil {
		return
	}
	if p.syncedFor == p.system && p.synced != string(data) {
		p.setCode(particle.Source(p.system.Config))
	}
	p.syncedFor, p.synced = p.system, string(data)
}
