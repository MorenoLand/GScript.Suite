package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"maps"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"

	"gioui.org/f32"
	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/particle"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type graphPoint struct{ X, Y float64 }

type graphLink struct {
	From string `json:"from"`
	Port string `json:"port"`
}

type graphValue struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}

type graphDrag struct {
	mode         string
	link         graphLink
	target       string
	start        image.Point
	origins      map[string]graphPoint
	pan, pointer graphPoint
	moved        bool
}

type particleGraph struct {
	Positions map[string]graphPoint `json:"positions"`
	Links     map[string]*graphLink `json:"links"`
	Values    map[string]graphValue `json:"values"`
	Pan       graphPoint            `json:"pan"`
	Zoom      float64               `json:"zoom"`
	selected  map[string]bool
	editing   string
	history   [][]byte
	index     int
	drag      graphDrag
}

type graphNode struct {
	id, kind, title string
	index           int
	lines           []string
	box             image.Rectangle
}

const graphNodeWidth, graphTitleHeight, graphSocketHeight = 200, 27, 21

var graphSockets = []string{"speed", "angle", "zoom", "alpha", "color", "lifetime"}

var graphAttributes = []string{"x", "y", "z", "movex", "movey", "movez", "angle", "zangle", "speed", "rotation", "spin", "stretchx", "stretchy", "red", "green", "blue", "alpha", "zoom"}

func newParticleGraph() *particleGraph {
	return &particleGraph{Positions: map[string]graphPoint{}, Links: map[string]*graphLink{}, Values: map[string]graphValue{}, Zoom: 1, selected: map[string]bool{}}
}

func graphDefaultPosition(kind string, i int) graphPoint {
	switch kind {
	case "emitter":
		return graphPoint{48, 150}
	case "particle":
		return graphPoint{float64(330 + i/3*275), float64(54 + i%3*205)}
	case "modifier":
		return graphPoint{float64(625 + i/5*265), float64(42 + i%5*142)}
	}
	return graphPoint{float64(50 + i/4*210), float64(42 + i%4*116)}
}

func graphIndex(id string) int {
	i, _ := strconv.Atoi(id[strings.LastIndexByte(id, '-')+1:])
	return i
}

// nodes lists the graph in drawing order, giving new nodes their default place and connection.
func (g *particleGraph) nodes(cfg *particle.Config) []graphNode {
	var out []graphNode
	add := func(id, kind, title string, index int, lines ...string) {
		if _, ok := g.Positions[id]; !ok {
			g.Positions[id] = graphDefaultPosition(kind, index)
		}
		h := graphTitleHeight + 14 + len(lines)*16
		if kind == "particle" {
			h += len(graphSockets)*graphSocketHeight + 7
		}
		at := image.Pt(int(g.Positions[id].X), int(g.Positions[id].Y))
		out = append(out, graphNode{id, kind, title, index, lines, image.Rectangle{Min: at, Max: at.Add(image.Pt(graphNodeWidth, h))}})
	}
	auto := "manual emit"
	if cfg.EmitAutomatically {
		auto = "auto emit"
	}
	add("emitter", "emitter", "Emitter", 0, fmt.Sprintf("delay %g - %g", cfg.DelayMin, cfg.DelayMax), fmt.Sprintf("%d particles/tick", cfg.NrofParticles), fmt.Sprintf("max %d", cfg.MaxParticles), auto)
	for i, t := range cfg.Particles {
		id := fmt.Sprintf("particle-%d", i)
		add(id, "particle", fmt.Sprintf("Particle %d", i+1), i, t.Image, fmt.Sprintf("life %g   speed %g", t.Lifetime, t.Speed), fmt.Sprintf("zoom %g   alpha %g", t.Zoom, t.Alpha), fmt.Sprintf("rgb %g, %g, %g", t.Red, t.Green, t.Blue))
		if _, ok := g.Links[id]; !ok {
			g.Links[id] = &graphLink{From: "emitter"}
		}
	}
	for i, m := range cfg.Modifiers {
		id := fmt.Sprintf("modifier-%d", i)
		add(id, "modifier", fmt.Sprintf("Modifier %d", i+1), i, m.Scope+" "+m.Type, m.Attribute+" "+m.Operation, fmt.Sprintf("%g - %g", m.MinTime, m.MaxTime), fmt.Sprintf("%g -> %g", m.MinVal, m.MaxVal))
		if _, ok := g.Links[id]; !ok {
			g.Links[id] = &graphLink{From: "particle-0", Port: "out"}
		}
	}
	for i, id := range slices.Sorted(maps.Keys(g.Values)) {
		v := g.Values[id]
		title := v.Label
		if title == "" {
			title = "Value"
		}
		add(id, "value", title, i, fmt.Sprintf("value %g", v.Value))
	}
	return out
}

// port is the center of a node's connector; an empty or unknown name means the one in the title bar.
func (n graphNode) port(name string, in bool) image.Point {
	x := n.box.Max.X + 1
	if in {
		x = n.box.Min.X - 1
	}
	if i := slices.Index(graphSockets, name); i >= 0 && n.kind == "particle" {
		return image.Pt(x, n.box.Max.Y-7-(len(graphSockets)-i)*graphSocketHeight+graphSocketHeight/2)
	}
	return image.Pt(x, n.box.Min.Y+14)
}

type graphPort struct {
	node, name string
	in         bool
	at         image.Point
}

func (n graphNode) ports() []graphPort {
	var out []graphPort
	if n.kind != "emitter" && n.kind != "value" {
		out = append(out, graphPort{n.id, "", true, n.port("", true)})
	}
	out = append(out, graphPort{n.id, "out", false, n.port("", false)})
	if n.kind == "particle" {
		for _, s := range graphSockets {
			out = append(out, graphPort{n.id, s, true, n.port(s, true)}, graphPort{n.id, s, false, n.port(s, false)})
		}
	}
	return out
}

func (p graphPort) target() string {
	if p.name != "" && p.name != "out" {
		return p.node + ":" + p.name
	}
	return p.node
}

func (n graphNode) removeBox() image.Rectangle {
	return image.Rect(n.box.Max.X-34, n.box.Min.Y+4, n.box.Max.X-16, n.box.Min.Y+22)
}

func graphCurve(a, b image.Point, bend int) []f32.Point {
	pt := func(p image.Point) f32.Point { return f32.Pt(float32(p.X), float32(p.Y)) }
	p0, p1, p2, p3 := pt(a), pt(a.Add(image.Pt(bend, 0))), pt(b.Sub(image.Pt(bend, 0))), pt(b)
	out := make([]f32.Point, 25)
	for i := range out {
		t := float32(i) / 24
		u := 1 - t
		out[i] = p0.Mul(u * u * u).Add(p1.Mul(3 * u * u * t)).Add(p2.Mul(3 * u * t * t)).Add(p3.Mul(t * t * t))
	}
	return out
}

// graphRoute runs a link around the other nodes when a clear vertical lane exists.
func graphRoute(a, b image.Point, from, to string, nodes []graphNode) []f32.Point {
	if a.X >= b.X-28 {
		return graphCurve(a, b, 55)
	}
	clear := func(r image.Rectangle) bool {
		return !slices.ContainsFunc(nodes, func(n graphNode) bool { return n.id != from && n.id != to && n.box.Inset(-8).Overlaps(r) })
	}
	span := func(x0, y0, x1, y1 int) image.Rectangle {
		return image.Rect(min(x0, x1), min(y0, y1), max(x0, x1)+1, max(y0, y1)+1)
	}
	for lane := a.X + 24; lane < b.X-24; lane += 18 {
		if clear(span(a.X, a.Y, lane, a.Y)) && clear(span(lane, a.Y, lane, b.Y)) && clear(span(lane, b.Y, b.X, b.Y)) {
			return []f32.Point{f32.Pt(float32(a.X), float32(a.Y)), f32.Pt(float32(lane), float32(a.Y)), f32.Pt(float32(lane), float32(b.Y)), f32.Pt(float32(b.X), float32(b.Y))}
		}
	}
	return graphCurve(a, b, 45)
}

type graphWire struct {
	to     string
	points []f32.Point
	col    color.NRGBA
}

func (g *particleGraph) wires(nodes []graphNode) []graphWire {
	find := func(id string) *graphNode {
		if i := slices.IndexFunc(nodes, func(n graphNode) bool { return n.id == id }); i >= 0 {
			return &nodes[i]
		}
		return nil
	}
	var out []graphWire
	for _, to := range slices.Sorted(maps.Keys(g.Links)) {
		link := g.Links[to]
		if link == nil {
			continue
		}
		id, property, _ := strings.Cut(to, ":")
		from, target := find(link.From), find(id)
		if from == nil || target == nil {
			continue
		}
		col := color.NRGBA{R: 0x78, G: 0xd8, B: 0xdf, A: 255}
		if strings.HasPrefix(to, "modifier-") {
			col = color.NRGBA{R: 0xcb, G: 0x9e, B: 0xe0, A: 255}
		} else if property != "" {
			col = color.NRGBA{R: 0xf1, G: 0xd8, B: 0x78, A: 255}
		}
		out = append(out, graphWire{to, graphRoute(from.port(link.Port, false), target.port(property, true), link.From, id, nodes), col})
	}
	return out
}

func (w graphWire) near(p f32.Point, reach float32) bool {
	for i := 1; i < len(w.points); i++ {
		a, d := w.points[i-1], w.points[i].Sub(w.points[i-1])
		t := float32(0)
		if l := d.X*d.X + d.Y*d.Y; l > 0 {
			t = max(0, min(1, ((p.X-a.X)*d.X+(p.Y-a.Y)*d.Y)/l))
		}
		if gap := p.Sub(a.Add(d.Mul(t))); gap.X*gap.X+gap.Y*gap.Y <= reach*reach {
			return true
		}
	}
	return false
}

type graphSnapshot struct {
	Config    particle.Config
	Positions map[string]graphPoint
	Links     map[string]*graphLink
	Values    map[string]graphValue
}

func (g *particleGraph) record(cfg particle.Config) {
	data, err := json.Marshal(graphSnapshot{cfg, g.Positions, g.Links, g.Values})
	if err != nil || g.index < len(g.history) && bytes.Equal(g.history[g.index], data) {
		return
	}
	if len(g.history) > 0 {
		g.history = g.history[:g.index+1]
	}
	g.history = append(g.history, data)
	g.index = len(g.history) - 1
}

func (a *App) stepParticleGraph(steps int) {
	p := &a.tool.particle
	g := p.graph
	if g == nil || g.index+steps < 0 || g.index+steps >= len(g.history) {
		return
	}
	s := graphSnapshot{}
	if json.Unmarshal(g.history[g.index+steps], &s) != nil {
		return
	}
	g.index += steps
	g.Positions, g.Links, g.Values, g.editing = s.Positions, s.Links, s.Values, ""
	a.applyParticleConfig(s.Config)
}

func (a *App) applyParticleConfig(cfg particle.Config) {
	p := &a.tool.particle
	p.system = particle.New(cfg)
	p.setCode(particle.Source(cfg))
}

func (a *App) particleGraphChanged() {
	p := &a.tool.particle
	a.applyParticleConfig(p.system.Config)
	p.graph.record(p.system.Config)
}

func (g *particleGraph) zoomTo(zoom float64, at graphPoint) {
	next := math.Max(0.3, math.Min(2.5, zoom))
	g.Pan = graphPoint{at.X - (at.X-g.Pan.X)*next/g.Zoom, at.Y - (at.Y-g.Pan.Y)*next/g.Zoom}
	g.Zoom = next
}

func (a *App) removeGraphNode(n graphNode) {
	p := &a.tool.particle
	g, cfg := p.graph, &p.system.Config
	switch n.kind {
	case "particle":
		if len(cfg.Particles) <= 1 {
			return
		}
		cfg.Particles = slices.Delete(slices.Clone(cfg.Particles), n.index, n.index+1)
		cfg.ParticleTypes = len(cfg.Particles)
		p.selected = min(p.selected, len(cfg.Particles)-1)
	case "modifier":
		cfg.Modifiers = slices.Delete(slices.Clone(cfg.Modifiers), n.index, n.index+1)
		p.modSel = max(0, min(p.modSel, len(cfg.Modifiers)-1))
	default:
		delete(g.Values, n.id)
	}
	delete(g.Positions, n.id)
	delete(g.Links, n.id)
	delete(g.selected, n.id)
	g.editing = ""
	a.particleGraphChanged()
}

// connect joins a dragged link to the port it was released on.
func (a *App) connectGraph(port graphPort) {
	p := &a.tool.particle
	g, cfg, d := p.graph, &p.system.Config, p.graph.drag
	switch {
	case d.link.From != "" && port.in && port.node != d.link.From:
		g.Links[port.target()] = &graphLink{d.link.From, d.link.Port}
		if strings.HasPrefix(port.node, "modifier-") && d.link.Port != "" && d.link.Port != "out" {
			if i := graphIndex(port.node); i < len(cfg.Modifiers) {
				cfg.Modifiers[i].Attribute = strings.Replace(d.link.Port, "color", "alpha", 1)
			}
		}
		if value, ok := g.Values[d.link.From]; ok && port.target() != port.node && graphIndex(port.node) < len(cfg.Particles) {
			t := &cfg.Particles[graphIndex(port.node)]
			if v := map[string]*float64{"speed": &t.Speed, "angle": &t.Angle, "zoom": &t.Zoom, "alpha": &t.Alpha, "lifetime": &t.Lifetime}[port.name]; v != nil {
				*v = value.Value
			}
		}
	case d.target != "" && !port.in && port.node != d.target:
		g.Links[d.target] = &graphLink{port.node, port.name}
	default:
		return
	}
	a.particleGraphChanged()
}

func (a *App) particleGraphInput(c *ui.Context, r image.Rectangle, nodes []graphNode) {
	p := &a.tool.particle
	g := p.graph
	info, reg := a.area("peGraph").Update(c.Gtx, r, pointer.CursorDefault)
	reg()
	pos := info.Position
	world := f32.Pt(float32((float64(pos.X)-g.Pan.X)/g.Zoom), float32((float64(pos.Y)-g.Pan.Y)/g.Zoom))
	at := image.Pt(int(world.X), int(world.Y))
	portAt := func() (graphPort, bool) {
		for i := len(nodes) - 1; i >= 0; i-- {
			for _, port := range nodes[i].ports() {
				if d := at.Sub(port.at); d.X*d.X+d.Y*d.Y <= 49 {
					return port, true
				}
			}
		}
		return graphPort{}, false
	}
	nodeAt := func() int {
		for i := len(nodes) - 1; i >= 0; i-- {
			if at.In(nodes[i].box) {
				return i
			}
		}
		return -1
	}
	if info.ScrollSteps != 0 {
		factor := 1.12
		if info.ScrollSteps > 0 {
			factor = 1 / 1.12
		}
		g.zoomTo(g.Zoom*factor, graphPoint{float64(info.ScrollAt.X), float64(info.ScrollAt.Y)})
	}
	if info.Started {
		g.drag = graphDrag{start: pos, pan: g.Pan, pointer: graphPoint{float64(world.X), float64(world.Y)}}
		port, onPort := portAt()
		i := nodeAt()
		switch {
		case onPort:
			g.drag.mode = "link"
			if port.in {
				g.drag.target = port.target()
			} else {
				g.drag.link = graphLink{port.node, port.name}
			}
		case i >= 0 && nodes[i].kind != "emitter" && at.In(nodes[i].removeBox()):
			a.removeGraphNode(nodes[i])
		case i >= 0:
			id := nodes[i].id
			if info.Ctrl {
				if g.selected[id] {
					delete(g.selected, id)
				} else {
					g.selected[id] = true
				}
				break
			}
			if !g.selected[id] {
				g.selected = map[string]bool{id: true}
			}
			g.drag.mode, g.drag.origins = "nodes", map[string]graphPoint{}
			for id := range g.selected {
				g.drag.origins[id] = g.Positions[id]
			}
			if info.Double {
				g.drag.mode, g.editing = "", id
				for key := range a.inputs {
					if strings.HasPrefix(key, "peg:") {
						delete(a.inputs, key)
					}
				}
			}
		default:
			wires := g.wires(nodes)
			if w := slices.IndexFunc(wires, func(w graphWire) bool { return w.near(world, 4) }); w >= 0 {
				g.Links[wires[w].to] = nil
				g.record(p.system.Config)
			} else if info.Shift {
				g.drag.mode = "box"
			} else {
				if !info.Ctrl {
					g.selected = map[string]bool{}
				}
				g.drag.mode = "pan"
			}
		}
	}
	if info.Dragging || info.Released {
		d := pos.Sub(g.drag.start)
		switch g.drag.mode {
		case "pan":
			g.Pan = graphPoint{g.drag.pan.X + float64(d.X), g.drag.pan.Y + float64(d.Y)}
		case "nodes":
			dx, dy := float64(d.X)/g.Zoom, float64(d.Y)/g.Zoom
			g.drag.moved = g.drag.moved || math.Abs(dx) > 1 || math.Abs(dy) > 1
			if g.drag.moved {
				for id, from := range g.drag.origins {
					g.Positions[id] = graphPoint{math.Max(0, from.X+dx), math.Max(0, from.Y+dy)}
				}
			}
		}
	}
	g.drag.pointer = graphPoint{float64(world.X), float64(world.Y)}
	if info.Released {
		switch g.drag.mode {
		case "link":
			if port, ok := portAt(); ok {
				a.connectGraph(port)
			}
		case "nodes":
			if g.drag.moved {
				g.record(p.system.Config)
			}
		case "box":
			start := image.Pt(int((float64(g.drag.start.X)-g.drag.pan.X)/g.Zoom), int((float64(g.drag.start.Y)-g.drag.pan.Y)/g.Zoom))
			box := image.Rectangle{Min: start, Max: at}.Canon()
			if !info.Ctrl {
				g.selected = map[string]bool{}
			}
			for _, n := range nodes {
				if n.box.Overlaps(box) {
					g.selected[n.id] = true
				}
			}
		}
		g.drag = graphDrag{}
	}
}

func strokeGraphLine(ops *op.Ops, points []f32.Point, width float32, col color.NRGBA) {
	var path clip.Path
	path.Begin(ops)
	path.MoveTo(points[0])
	for _, p := range points[1:] {
		path.LineTo(p)
	}
	paint.FillShape(ops, col, clip.Stroke{Path: path.End(), Width: width}.Op())
}

func (a *App) paintParticleGraph(c *ui.Context, r image.Rectangle, nodes []graphNode) {
	g := a.tool.particle.graph
	defer op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(float32(g.Zoom), float32(g.Zoom))).Offset(f32.Pt(float32(float64(r.Min.X)+g.Pan.X), float32(float64(r.Min.Y)+g.Pan.Y)))).Push(c.Ops()).Pop()
	for _, w := range g.wires(nodes) {
		strokeGraphLine(c.Ops(), w.points, 2, w.col)
	}
	ink, edge := color.NRGBA{R: 0xe7, G: 0xe7, B: 0xe7, A: 255}, color.NRGBA{R: 0x11, G: 0x18, B: 0x20, A: 255}
	text := func(at image.Rectangle, s string, col color.NRGBA) { c.TextMid(at, s, unit.Sp(11), col, ui.AlignStart) }
	for _, n := range nodes {
		if g.selected[n.id] {
			ui.Stroke(c.Ops(), n.box.Inset(-4), 2, color.NRGBA{R: 0x78, G: 0xd8, B: 0xdf, A: 255})
		}
		ui.Fill(c.Ops(), n.box, color.NRGBA{R: 0x29, G: 0x2d, B: 0x35, A: 255})
		title := color.NRGBA{R: 0x3d, G: 0x52, B: 0x69, A: 255}
		switch n.kind {
		case "particle":
			title = color.NRGBA{R: 0x3d, G: 0x69, B: 0x58, A: 255}
		case "modifier":
			title = color.NRGBA{R: 0x65, G: 0x4c, B: 0x70, A: 255}
		}
		ui.Fill(c.Ops(), image.Rect(n.box.Min.X, n.box.Min.Y, n.box.Max.X, n.box.Min.Y+graphTitleHeight), title)
		ui.Stroke(c.Ops(), n.box, 1, edge)
		text(image.Rect(n.box.Min.X+8, n.box.Min.Y, n.box.Max.X-36, n.box.Min.Y+graphTitleHeight), n.title, ink)
		if n.kind != "emitter" {
			ui.Fill(c.Ops(), n.removeBox(), edge)
			c.TextMid(n.removeBox(), "x", unit.Sp(11), ink, ui.AlignCenter)
		}
		for i, line := range n.lines {
			y := n.box.Min.Y + graphTitleHeight + 7 + i*16
			text(image.Rect(n.box.Min.X+8, y, n.box.Max.X-8, y+16), line, color.NRGBA{R: 0xc9, G: 0xd0, B: 0xd8, A: 255})
		}
		if n.kind == "particle" {
			for _, s := range graphSockets {
				y := n.port(s, true).Y
				row := image.Rect(n.box.Min.X+7, y-graphSocketHeight/2+1, n.box.Max.X-7, y+graphSocketHeight/2)
				ui.Fill(c.Ops(), row, color.NRGBA{R: 0x20, G: 0x24, B: 0x2b, A: 255})
				ui.Stroke(c.Ops(), row, 1, color.NRGBA{R: 0x40, G: 0x48, B: 0x56, A: 255})
				text(image.Rect(row.Min.X+11, row.Min.Y, row.Max.X-11, row.Max.Y), s, color.NRGBA{R: 0xae, G: 0xbc, B: 0xcd, A: 255})
			}
		}
		for _, port := range n.ports() {
			dot := image.Rectangle{Min: port.at.Sub(image.Pt(5, 5)), Max: port.at.Add(image.Pt(5, 5))}
			paint.FillShape(c.Ops(), edge, clip.Ellipse(dot).Op(c.Ops()))
			paint.FillShape(c.Ops(), color.NRGBA{R: 0x7d, G: 0xe1, B: 0xe8, A: 255}, clip.Ellipse(dot.Inset(1)).Op(c.Ops()))
		}
	}
	if g.drag.mode == "link" && g.drag.link.From != "" {
		if i := slices.IndexFunc(nodes, func(n graphNode) bool { return n.id == g.drag.link.From }); i >= 0 {
			points := graphCurve(nodes[i].port(g.drag.link.Port, false), image.Pt(int(g.drag.pointer.X), int(g.drag.pointer.Y)), 45)
			for j := 1; j < len(points); j += 2 {
				strokeGraphLine(c.Ops(), points[j-1:j+1], 2, color.NRGBA{R: 0xf1, G: 0xd8, B: 0x78, A: 255})
			}
		}
	}
	if g.drag.mode == "box" {
		start := image.Pt(int((float64(g.drag.start.X)-g.drag.pan.X)/g.Zoom), int((float64(g.drag.start.Y)-g.drag.pan.Y)/g.Zoom))
		box := image.Rectangle{Min: start, Max: image.Pt(int(g.drag.pointer.X), int(g.drag.pointer.Y))}.Canon()
		ui.Fill(c.Ops(), box, color.NRGBA{R: 120, G: 216, B: 223, A: 41})
		ui.Stroke(c.Ops(), box, 1, color.NRGBA{R: 0x78, G: 0xd8, B: 0xdf, A: 255})
	}
}

type graphField struct {
	label   string
	value   any
	choices []string
}

func (a *App) graphFields(n graphNode) []graphField {
	p := &a.tool.particle
	cfg := &p.system.Config
	switch n.kind {
	case "emitter":
		return []graphField{{label: "delay min", value: &cfg.DelayMin}, {label: "delay max", value: &cfg.DelayMax}, {label: "particles/tick", value: &cfg.NrofParticles}, {label: "max particles", value: &cfg.MaxParticles},
			{label: "auto emit", value: &cfg.EmitAutomatically}, {label: "in front", value: &cfg.FirstInFront}, {label: "emission offset", value: &cfg.Offset}, {label: "layer", value: &cfg.Layer}}
	case "particle":
		t := &cfg.Particles[n.index]
		var images []string
		for _, file := range assets.ListImages("images/particleemu") {
			images = append(images, path.Base(file))
		}
		return []graphField{{"image", &t.Image, images}, {label: "lifetime", value: &t.Lifetime}, {label: "speed", value: &t.Speed}, {label: "angle", value: &t.Angle}, {label: "zangle", value: &t.ZAngle}, {label: "zoom", value: &t.Zoom}, {label: "alpha", value: &t.Alpha},
			{label: "red", value: &t.Red}, {label: "green", value: &t.Green}, {label: "blue", value: &t.Blue}, {label: "mode", value: &t.Mode}, {label: "rotation", value: &t.Rotation}, {label: "spin", value: &t.Spin}, {label: "layer", value: &t.Layer}}
	case "modifier":
		m := &cfg.Modifiers[n.index]
		return []graphField{{"scope", &m.Scope, []string{"local", "global", "emit"}}, {"time type", &m.Type, []string{"once", "range", "impulse"}}, {label: "range min", value: &m.MinTime}, {label: "range max", value: &m.MaxTime},
			{"variable", &m.Attribute, graphAttributes}, {"operation", &m.Operation, []string{"replace", "add", "multiply"}}, {label: "value min", value: &m.MinVal}, {label: "value max", value: &m.MaxVal}}
	}
	v := p.graph.Values[n.id]
	return []graphField{{label: "label", value: &v.Label}, {label: "value", value: &v.Value}}
}

func graphFieldText(value any) string {
	switch v := value.(type) {
	case *string:
		return *v
	case *int:
		return strconv.Itoa(*v)
	case *float64:
		return strconv.FormatFloat(*v, 'f', -1, 64)
	case *[3]float64:
		return fmt.Sprintf("%g,%g,%g", v[0], v[1], v[2])
	}
	return ""
}

func setGraphField(value any, text string) bool {
	if text == graphFieldText(value) {
		return false
	}
	switch v := value.(type) {
	case *string:
		*v = text
		return true
	case *int:
		n, err := strconv.Atoi(strings.TrimSpace(text))
		if err == nil {
			*v = n
		}
		return err == nil
	case *float64:
		n, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
		if err == nil && !math.IsInf(n, 0) && !math.IsNaN(n) {
			*v = n
			return true
		}
	case *[3]float64:
		var next [3]float64
		if _, err := fmt.Sscanf(strings.ReplaceAll(text, " ", ""), "%g,%g,%g", &next[0], &next[1], &next[2]); err == nil && next != *v {
			*v = next
			return true
		}
	}
	return false
}

func (a *App) drawGraphEditor(c *ui.Context, r image.Rectangle, n graphNode) {
	p := &a.tool.particle
	g := p.graph
	fields := a.graphFields(n)
	width, height := 280, 68+len(fields)*26
	x := min(r.Dx()-308, max(8, int(float64(n.box.Max.X)*g.Zoom+g.Pan.X)+10))
	y := min(r.Dy()-height-8, max(8, int(float64(n.box.Min.Y)*g.Zoom+g.Pan.Y)))
	box := image.Rect(0, 0, width, height).Add(r.Min.Add(image.Pt(max(0, x), max(0, y))))
	_, block := a.area("peGraphEditor").Update(c.Gtx, box, pointer.CursorDefault)
	block()
	ui.MarkRect("peGraphEditor", box)
	ui.Fill(c.Ops(), box, color.NRGBA{R: 0x20, G: 0x24, B: 0x2b, A: 255})
	ui.Stroke(c.Ops(), box, 1, color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 255})
	c.TextMid(image.Rect(box.Min.X+10, box.Min.Y+6, box.Max.X-10, box.Min.Y+28), "Edit "+n.title, unit.Sp(13), c.Th.Text, ui.AlignStart)
	changed := false
	store := func() {
		if n.kind == "value" {
			g.Values[n.id] = graphValue{*fields[0].value.(*string), *fields[1].value.(*float64)}
		}
		a.particleGraphChanged()
	}
	for i, f := range fields {
		top := box.Min.Y + 34 + i*26
		c.TextMid(image.Rect(box.Min.X+10, top, box.Min.X+102, top+24), f.label, unit.Sp(11), c.Th.Text, ui.AlignStart)
		at := image.Rect(box.Min.X+108, top, box.Max.X-10, top+24)
		id := "peg:" + n.id + ":" + f.label
		if flag, ok := f.value.(*bool); ok {
			if next := c.Checkbox(a.bs(id), image.Rect(at.Min.X, at.Min.Y, at.Min.X+24, at.Max.Y), "", *flag); next != *flag {
				*flag, changed = next, true
			}
		} else if f.choices != nil {
			value := f.value.(*string)
			a.dropdownButton(c, id, at, *value, f.choices, slices.Index(f.choices, *value), func(pick int) {
				if pick >= 0 && pick < len(f.choices) && *value != f.choices[pick] {
					*value = f.choices[pick]
					store()
				}
			})
		} else if text, _ := c.Input(a.input(id), at, graphFieldText(f.value), ""); setGraphField(f.value, text) {
			changed = true
		}
	}
	closeR := image.Rect(box.Max.X-70, box.Max.Y-30, box.Max.X-10, box.Max.Y-6)
	if c.Button(a.bs("peGraphEditorClose"), closeR, "Close", ui.ButtonOptions{Kind: ui.ButtonSmall, PadX: 2}) {
		g.editing = ""
	}
	if changed {
		store()
	}
}

func (a *App) drawParticleNodeGraph(c *ui.Context, r image.Rectangle, p *particleTool) {
	if p.graph == nil {
		p.graph = newParticleGraph()
	}
	g := p.graph
	ui.Fill(c.Ops(), r, c.Th.WindowBg)
	x := r.Min.X + 8
	button := func(id, label string, width int, off bool) bool {
		br := image.Rect(x, r.Min.Y+6, x+width, r.Min.Y+34)
		x += width + 6
		ui.MarkRect(id, br)
		return c.Button(a.bs(id), br, label, ui.ButtonOptions{Kind: ui.ButtonToolbar, PadX: 2, Disabled: off})
	}
	if button("peGraphBack", "Visual Editor", 100, false) {
		p.nodeGraph = false
	}
	cfg := &p.system.Config
	if button("peGraphAddParticle", "Add Particle", 96, false) {
		t := particle.Template{Zoom: 1, Alpha: 1, Lifetime: 3, Speed: 2, StretchX: 1, StretchY: 1}
		if p.selected >= 0 && p.selected < len(cfg.Particles) {
			t = cfg.Particles[p.selected]
		}
		t.Image = "g4_particle_spark.png"
		cfg.Particles = append(slices.Clone(cfg.Particles), t)
		cfg.ParticleTypes, p.selected = len(cfg.Particles), len(cfg.Particles)-1
		a.particleGraphChanged()
		cfg = &p.system.Config
	}
	if button("peGraphAddModifier", "Add Modifier", 96, false) {
		cfg.Modifiers = append(slices.Clone(cfg.Modifiers), particle.Modifier{Scope: "local", Type: "once", Attribute: "angle", Operation: "replace"})
		p.modSel = len(cfg.Modifiers) - 1
		a.particleGraphChanged()
	}
	if button("peGraphAddValue", "Add Value", 80, false) {
		n := 1
		for _, taken := g.Values[fmt.Sprintf("value-%d", n)]; taken; _, taken = g.Values[fmt.Sprintf("value-%d", n)] {
			n++
		}
		g.Values[fmt.Sprintf("value-%d", n)] = graphValue{Label: "Value"}
		g.record(p.system.Config)
	}
	if button("peGraphUndo", "Undo", 50, g.index <= 0) {
		a.stepParticleGraph(-1)
	}
	if button("peGraphRedo", "Redo", 50, g.index >= len(g.history)-1) {
		a.stepParticleGraph(1)
	}
	area := image.Rect(r.Min.X, r.Min.Y+40, r.Max.X, r.Max.Y)
	ui.MarkRect("peGraphCanvas", area)
	ui.WithClip(c.Ops(), area, func() {
		nodes := g.nodes(&p.system.Config)
		if len(g.history) == 0 {
			g.record(p.system.Config)
		}
		a.particleGraphInput(c, area, nodes)
		nodes = g.nodes(&p.system.Config)
		a.paintParticleGraph(c, area, nodes)
		zx := area.Min.X + 8
		zoom := func(id, label string) bool {
			br := image.Rect(zx, area.Min.Y+8, zx+28, area.Min.Y+36)
			zx += 32
			return c.Button(a.bs(id), br, label, ui.ButtonOptions{Kind: ui.ButtonToolbar, PadX: 1})
		}
		center := graphPoint{float64(area.Dx()) / 2, float64(area.Dy()) / 2}
		if zoom("peGraphZoomOut", "-") {
			g.zoomTo(g.Zoom/1.2, center)
		}
		c.TextMid(image.Rect(zx, area.Min.Y+8, zx+42, area.Min.Y+36), fmt.Sprintf("%d%%", lgRound(g.Zoom*100)), unit.Sp(11), c.Th.Text, ui.AlignCenter)
		zx += 46
		if zoom("peGraphZoomIn", "+") {
			g.zoomTo(g.Zoom*1.2, center)
		}
		if zoom("peGraphReset", "↺") {
			g.Pan, g.Zoom = graphPoint{}, 1
		}
		c.TextMid(image.Rect(area.Min.X+8, area.Max.Y-24, area.Max.X-10, area.Max.Y-6), "Scroll to zoom, drag the background to pan. Double-click a node to edit.", unit.Sp(11), c.Th.TextDim, ui.AlignEnd)
		if i := slices.IndexFunc(nodes, func(n graphNode) bool { return n.id == g.editing }); i >= 0 {
			a.drawGraphEditor(c, area, nodes[i])
		}
	})
}
