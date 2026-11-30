// Package particle implements the native particle emitter and runtime.
package particle

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strings"
)

const frameDelta = 1.0 / 30

// Template is one particle type.
type Template struct {
	Image    string
	Zoom     float64
	Red      float64
	Green    float64
	Blue     float64
	Alpha    float64
	Mode     float64
	Lifetime float64
	Angle    float64
	ZAngle   float64
	Speed    float64
	Rotation float64
	Spin     float64
	StretchX float64
	StretchY float64
	Layer    int
	Text     string
	Sound    string
	Polygon  []float64
	Offset   [3]float64
	Move     [3]float64
	HasMove  [3]bool
	Ani      string
	Dir      int
	// Part is the shown part of the image as x, y, width and height.
	Part      [4]int
	Font      string
	Style     string
	OwnCenter bool
	Center    [2]float64
	// Shadow draws a text shadow, using Shift and Tint once CustomShadow is set.
	Shadow       bool
	CustomShadow bool
	Shift        [2]float64
	Tint         [4]float64
}

// Change is one attribute change a modifier makes.
type Change struct {
	Attribute string
	Operation string
	MinVal    float64
	MaxVal    float64
}

// Modifier changes a particle attribute over time.
type Modifier struct {
	Scope     string
	Type      string
	MinTime   float64
	MaxTime   float64
	Attribute string
	Operation string
	MinVal    float64
	MaxVal    float64
	Extra     []Change
}

func (m Modifier) changes() []Change {
	return append([]Change{{m.Attribute, m.Operation, m.MinVal, m.MaxVal}}, m.Extra...)
}

// ramp is what a range modifier does at a time: its first change that does not multiply, moved along the range.
func (m Modifier) ramp(age, dt float64) (Change, float64, bool) {
	if age < m.MinTime || age > m.MaxTime+0.1 {
		return Change{}, 0, false
	}
	for _, c := range m.changes() {
		if c.Operation == "multiply" {
			continue
		}
		k := 1.0
		if m.MaxTime > m.MinTime {
			k = max(0, min(1, (age-m.MinTime)/(m.MaxTime-m.MinTime)))
		}
		v := c.MinVal + (c.MaxVal-c.MinVal)*k
		if c.Operation == "add" {
			return c, v * dt, age <= m.MaxTime
		}
		return c, v, true
	}
	return Change{}, 0, false
}

// Burst is one scripted emission, at the emitter when At is nil.
type Burst struct{ At *[3]float64 }

// StaticImage is a picture a script shows with showimg.
type StaticImage struct {
	ID               int
	Image            string
	X, Y, Zoom       float64
	Red, Green, Blue float64
	Alpha, Mode      float64
	Layer            int
}

// Orbit moves an emitter made by a loop along its position and angle expressions.
type Orbit struct {
	Var         string
	Value       int
	X, Y, Angle string
}

// Config is an emitter configuration.
type Config struct {
	Name                string
	DelayMin            float64
	DelayMax            float64
	NrofParticles       int
	MaxParticles        int
	ParticleTypes       int
	EmitAutomatically   bool
	Offset              [3]float64
	ParticleLifetime    float64
	Layer               int
	FirstInFront        bool
	Particles           []Template
	Modifiers           []Modifier
	TemplateModifiers   []Modifier
	MoveScale           *float64
	AttachPosition      bool
	Emits               []Burst
	vars                map[string]modRef
	recent              *modRef
	CheckBelowTerrain   bool
	ForceAboveTerrain   bool
	EmitAtTerrainHeight bool
	AutoRotation        bool
	ClippingBox         *[6]float64
	WrapToClippingBox   bool
	ClipToScreen        bool
	NoClipping          bool
	Frozen              bool
	AdvanceTime         float64
	X, Y                *float64
	Orbit               *Orbit
	Drop, DropWater     *Config
	Emitters            []Config
	Statics             []StaticImage
	Script              string
}

// Particle is one live particle.
type Particle struct {
	Template
	X, Y, Z                   float64
	VX, VY, VZ                float64
	Age                       float64
	Life                      float64
	CurZoom                   float64
	CurAlpha                  float64
	CurRed, CurGreen, CurBlue float64
	CurRotation               float64
	due                       map[int]float64
}

// System is a running emitter positioned in tiles.
type System struct {
	Config                   Config
	Particles                []Particle
	X, Y                     float64
	ScreenW, ScreenH         float64
	Frozen                   bool
	Emit                     bool
	clock, lastEmit, delay   float64
	templateClock, pending   float64
	started, burst           bool
	nextGlobal, nextTemplate map[int]float64
	globalDone, templateDone map[int]bool
	children                 []*System
	drop                     *System
	heard                    []string
}

func (s *System) nested() []*System {
	if s.drop == nil {
		return s.children
	}
	return append(slices.Clone(s.children), s.drop)
}

// Sounds takes the sounds of the particles made since the last call.
func (s *System) Sounds() []string {
	out := s.heard
	s.heard = nil
	for _, c := range s.nested() {
		out = append(out, c.Sounds()...)
	}
	return out
}

// scale multiplies particle movement, the emission offset and added positions.
func (s *System) scale() float64 {
	if m := s.Config.MoveScale; m != nil {
		return s.Config.ParticleLifetime * *m
	}
	return s.Config.ParticleLifetime
}

// New creates a system from a config.
func New(cfg Config) *System { return NewAt(cfg, 0, 0) }

// NewAt creates a system whose emitter starts at the given tile position.

func NewAt(cfg Config, x, y float64) *System {
	if cfg.X != nil {
		x = *cfg.X
	}
	if cfg.Y != nil {
		y = *cfg.Y
	}
	cfg.Particles, cfg.Modifiers = slices.Clone(cfg.Particles), slices.Clone(cfg.Modifiers)
	s := &System{Config: cfg, Emit: cfg.EmitAutomatically, X: x, Y: y, ScreenW: 800, ScreenH: 600, Frozen: cfg.Frozen, pending: cfg.AdvanceTime,
		nextGlobal: map[int]float64{}, nextTemplate: map[int]float64{}, globalDone: map[int]bool{}, templateDone: map[int]bool{}}
	if s.Config.MaxParticles <= 0 {
		s.Config.MaxParticles = 100000
	}
	s.Config.MaxParticles, s.Config.NrofParticles = min(s.Config.MaxParticles, 100000), max(0, min(s.Config.NrofParticles, 1000))
	if s.Config.ParticleTypes <= 0 {
		s.Config.ParticleTypes = max(1, len(cfg.Particles))
	}
	if s.Config.ParticleLifetime == 0 {
		s.Config.ParticleLifetime = 1
	}
	for _, child := range cfg.Emitters {
		s.children = append(s.children, NewAt(child, 0, 0))
	}
	s.delay = random(cfg.DelayMin, cfg.DelayMax)
	return s
}

// Layers lists every emitter in the order they are drawn.
func (s *System) Layers() []*System {
	var out []*System
	var walk func(*System)
	walk = func(e *System) {
		if len(e.children) == 0 {
			out = append(out, e)
		}
		for _, c := range e.nested() {
			walk(c)
		}
	}
	walk(s)
	slices.SortStableFunc(out, func(a, b *System) int { return a.Config.Layer - b.Config.Layer })
	return out
}

// Each visits shown pictures and live particles in draw order; single reports an emitter with one image type.
func (s *System) Each(visit func(p *Particle, single bool)) {
	next := 0
	statics := func(layer int) {
		for ; next < len(s.Config.Statics) && s.Config.Statics[next].Layer <= layer; next++ {
			i := s.Config.Statics[next]
			visit(&Particle{Template: Template{Image: i.Image, Mode: i.Mode, StretchX: 1, StretchY: 1}, X: i.X, Y: i.Y, CurZoom: i.Zoom, CurAlpha: i.Alpha, CurRed: i.Red, CurGreen: i.Green, CurBlue: i.Blue}, false)
		}
	}
	for _, e := range s.Layers() {
		statics(e.Config.Layer)
		images := 0
		for _, t := range e.Config.Particles {
			if t.Image != "" {
				images++
			}
		}
		for n := range e.Particles {
			i := n
			if !e.Config.FirstInFront {
				i = len(e.Particles) - 1 - n
			}
			p := &e.Particles[i]
			if e.Config.AttachPosition {
				moved := *p
				moved.X, moved.Y = moved.X+e.X, moved.Y+e.Y
				p = &moved
			}
			visit(p, images == 1)
		}
	}
	statics(math.MaxInt)
}

// Count is the number of live particles.
func (s *System) Count() (n int) {
	for _, e := range s.Layers() {
		n += len(e.Particles)
	}
	return n
}

// Clear removes every live particle.
func (s *System) Clear() {
	s.Particles, s.drop, s.heard = nil, nil, nil
	for _, c := range s.children {
		c.Clear()
	}
}

// Update advances the simulation by one displayed frame of dt seconds.
func (s *System) Update(dt float64) {
	if dt > 0.25 {
		return
	}
	s.Step(max(0, min(dt, frameDelta)))
}

// Step advances the simulation by exactly dt seconds.
func (s *System) Step(dt float64) {
	if pending := s.pending; pending > 0 {
		s.pending = 0
		for ran := 0.0; ran < pending; ran += frameDelta {
			s.Step(min(frameDelta, pending-ran))
		}
	}
	if s.Frozen {
		return
	}
	s.clock += dt
	if len(s.children) > 0 {
		for _, c := range s.children {
			c.Emit = s.Emit && c.Config.EmitAutomatically
			c.Step(dt)
		}
		return
	}
	if o := s.Config.Orbit; o != nil {
		e := newEnv(o.Var, o.Value, s.clock)
		if o.X != "" {
			s.X = gs2Value(o.X, e)
			e["x"] = s.X
		}
		if o.Y != "" {
			s.Y = gs2Value(o.Y, e)
			e["y"] = s.Y
		}
		if o.Angle != "" && len(s.Config.Particles) > 0 {
			s.Config.Particles[0].Angle = gs2Value(o.Angle, e)
		}
	}
	s.templates(dt)
	if s.drop != nil {
		s.drop.X, s.drop.Y = s.X, s.Y
		s.drop.Step(dt)
	}
	if !s.burst {
		s.burst = true
		for _, b := range s.Config.Emits {
			s.emit(b.At)
		}
	}
	if s.Emit && len(s.Config.Particles) > 0 {
		switch {
		case !s.started:
			s.started, s.lastEmit = true, s.clock
		case s.clock-s.lastEmit >= max(s.delay, frameDelta)-1e-9:
			s.emit(nil)
			s.lastEmit, s.delay = s.clock, random(s.Config.DelayMin, s.Config.DelayMax)
		}
	}
	triggered := map[int]bool{}
	for mi, m := range s.Config.Modifiers {
		triggered[mi] = global(m) && m.Type == "impulse" && s.clock >= s.nextGlobal[mi]
	}
	onceApplied := map[int]bool{}
	alive, scale := s.Particles[:0], s.scale()
	for i := range s.Particles {
		p := &s.Particles[i]
		age := p.Age + dt
		if age >= p.Life {
			s.dropAt(p)
			continue
		}
		for mi, m := range s.Config.Modifiers {
			switch {
			case global(m):
			case m.Type == "range":
				p.ramp(m, age, dt, scale)
			case m.Type == "once" || m.Type == "impulse":
				p.fire(mi, m, age, scale)
			}
		}
		for mi, m := range s.Config.Modifiers {
			if !global(m) {
				continue
			}
			in := p.Age >= m.MinTime && p.Age <= m.MaxTime
			switch {
			case m.Type == "impulse" && triggered[mi]:
				p.change(m, scale)
			case m.Type == "range":
				p.ramp(m, p.Age, dt, scale)
			case m.Type == "once" && in && !s.globalDone[mi]:
				p.change(m, scale)
				onceApplied[mi] = true
			}
		}
		p.step(dt, scale)
		if s.Config.AutoRotation {
			p.autoRotate()
		}
		if s.Config.CheckBelowTerrain && p.Z <= 0 {
			p.Z = 0
			s.dropAt(p)
			continue
		}
		if s.Config.ForceAboveTerrain && p.Z < 0 {
			p.Z = 0
		}
		if s.clip(p) {
			alive = append(alive, *p)
		}
	}
	s.Particles = alive
	for mi, m := range s.Config.Modifiers {
		if triggered[mi] {
			s.nextGlobal[mi] = s.clock + max(0, random(m.MinTime, m.MaxTime))
		}
		if onceApplied[mi] {
			s.globalDone[mi] = true
		}
	}
}

func (s *System) templates(dt float64) {
	if len(s.Config.TemplateModifiers) == 0 {
		return
	}
	s.templateClock += dt
	now := s.templateClock
	for mi, m := range s.Config.TemplateModifiers {
		in, run := now >= m.MinTime && now <= m.MaxTime, false
		switch m.Type {
		case "once":
			run = !s.templateDone[mi] && (m.MinTime == 0 && m.MaxTime == 0 || in)
			s.templateDone[mi] = s.templateDone[mi] || run
		case "range":
			run = true
		case "impulse":
			next, ok := s.nextTemplate[mi]
			if !ok {
				next = m.MinTime
			}
			if run = now >= next; run {
				next = now + max(0, random(m.MinTime, m.MaxTime))
			}
			s.nextTemplate[mi] = next
		}
		if !run {
			continue
		}
		for i := range s.Config.Particles {
			if t := &s.Config.Particles[i]; t.Image != "" || t.Ani != "" || t.Text != "" || t.Polygon != nil {
				t.modify(m, now, dt)
			}
		}
	}
}

func (t *Template) modify(m Modifier, now, dt float64) {
	if m.Type == "range" {
		if c, v, ok := m.ramp(now, dt); ok {
			t.set(c.Attribute, c.Operation, v)
		}
		return
	}
	for _, c := range m.changes() {
		t.set(c.Attribute, c.Operation, random(c.MinVal, c.MaxVal))
	}
}

func (t *Template) set(attr, op string, v float64) {
	field := map[string]*float64{"alpha": &t.Alpha, "zoom": &t.Zoom, "red": &t.Red, "green": &t.Green, "blue": &t.Blue, "angle": &t.Angle, "zangle": &t.ZAngle, "speed": &t.Speed, "stretchx": &t.StretchX, "stretchy": &t.StretchY, "rotation": &t.Rotation, "spin": &t.Spin, "mode": &t.Mode, "lifetime": &t.Lifetime}[attr]
	if field == nil {
		return
	}
	switch op {
	case "add":
		v += *field
	case "multiply":
		v *= *field
	}
	switch attr {
	case "alpha", "zoom", "red", "green", "blue":
		v = max(0, v)
	case "stretchx", "stretchy":
		v = limitStretch(v)
	}
	*field = v
}

// limitStretch keeps a stretch between 0.001 and 32 in either direction.
func limitStretch(v float64) float64 {
	size := max(0.001, min(32, math.Abs(v)))
	if v > 0 {
		return size
	}
	return -size
}

func (s *System) clip(p *Particle) bool {
	c := s.Config
	if c.NoClipping {
		return true
	}
	box := [6]float64{-64, -64, -64, 64, 64, 64}
	if c.ClippingBox != nil {
		box = *c.ClippingBox
	}
	if c.ClipToScreen {
		box[0], box[1], box[3], box[4] = -s.ScreenW/32-s.X, -s.ScreenH/32-s.Y, s.ScreenW/32-s.X, s.ScreenH/32-s.Y
	}
	x, y := p.X, p.Y
	if !c.AttachPosition {
		x, y = x-s.X, y-s.Y
	}
	if p.Z < box[2] || p.Z >= box[5] {
		return false
	}
	padX, padY := max(0.5, math.Abs(p.CurZoom*p.StretchX)*0.5), max(0.5, math.Abs(p.CurZoom*p.StretchY)*0.5)
	if x+padX >= box[0] && x-padX < box[3] && y+padY >= box[1] && y-padY < box[4] {
		return true
	}
	w, h := box[3]-box[0], box[4]-box[1]
	if !c.WrapToClippingBox || w <= 0 || h <= 0 {
		return false
	}
	p.X, p.Y = p.X-math.Floor((x-box[0])/w)*w, p.Y-math.Floor((y-box[1])/h)*h
	return true
}

// dropAt makes the drop emitter's particles where a particle ended; the preview has no water, so the water emitter stays idle.
func (s *System) dropAt(p *Particle) {
	if s.Config.Drop == nil {
		return
	}
	if s.drop == nil {
		s.drop = NewAt(*s.Config.Drop, s.X, s.Y)
	}
	at := [3]float64{p.X, p.Y, p.Z}
	if s.Config.AttachPosition {
		at[0], at[1] = at[0]+s.X, at[1]+s.Y
	}
	s.drop.emit(&at)
}

// emit makes one burst at the emitter, or at a world position.
func (s *System) emit(at *[3]float64) {
	if at == nil && s.delay > 0 && s.delay <= 0.05 {
		if over := len(s.Particles) + min(s.Config.NrofParticles, s.Config.MaxParticles) - s.Config.MaxParticles; over > 0 {
			s.Particles = s.Particles[min(over, len(s.Particles)):]
		}
	}
	count := min(s.Config.NrofParticles, s.Config.MaxParticles-len(s.Particles))
	var types []int
	for i := 0; i < max(1, min(s.Config.ParticleTypes, len(s.Config.Particles))) && i < len(s.Config.Particles); i++ {
		if t := s.Config.Particles[i]; t.Image != "" || t.Ani != "" || t.Text != "" || t.Polygon != nil {
			types = append(types, i)
		}
	}
	if len(types) == 0 {
		return
	}
	scale, off, shift := s.scale(), s.Config.Offset, [3]float64{s.X, s.Y, 0}
	if at != nil {
		shift = *at
	}
	if s.Config.AttachPosition {
		shift[0], shift[1] = shift[0]-s.X, shift[1]-s.Y
	} else if s.Config.EmitAtTerrainHeight {
		shift[2] = 0
	}
	for range count {
		t := s.Config.Particles[types[rand.Intn(len(types))]]
		p := Particle{Template: t, Life: t.Lifetime, X: off[0]*scale + shift[0] + t.Offset[0], Y: off[1]*scale + shift[1] + t.Offset[1], Z: off[2]*scale + shift[2] + t.Offset[2], CurZoom: t.Zoom, CurAlpha: t.Alpha, CurRed: t.Red, CurGreen: t.Green, CurBlue: t.Blue, CurRotation: t.Rotation, due: map[int]float64{}}
		if p.Life <= 0 {
			p.Life = 1
		}
		p.updateVelocity()
		if t.HasMove != [3]bool{} {
			v := [3]float64{p.VX, p.VY, p.VZ}
			for k := range v {
				if t.HasMove[k] {
					v[k] = t.Move[k]
				}
			}
			p.move(v[0], v[1], v[2])
		}
		for mi, m := range s.Config.Modifiers {
			if !global(m) && (m.Type == "once" || m.Type == "impulse") {
				p.fire(mi, m, 0, scale)
			}
		}
		if s.Config.AutoRotation {
			p.autoRotate()
		}
		if names := strings.Split(t.Sound, ","); t.Sound != "" && len(s.heard) < 32 {
			s.heard = append(s.heard, strings.TrimSpace(names[rand.Intn(len(names))]))
		}
		s.Particles = append(s.Particles, p)
	}
}

func global(m Modifier) bool { return strings.EqualFold(m.Scope, "global") }

func random(lo, hi float64) float64 { return rand.Float64()*(hi-lo) + lo }

func (p *Particle) step(dt, scale float64) {
	p.Age += dt
	p.X, p.Y, p.Z, p.CurRotation = p.X+p.VX*dt*scale, p.Y+p.VY*dt*scale, p.Z+p.VZ*dt*scale, p.CurRotation+p.Spin*dt
}

// autoRotate turns a particle to its direction; animations are drawn a quarter turn back.
func (p *Particle) autoRotate() {
	p.CurRotation = p.Angle
	if p.Ani != "" {
		p.CurRotation -= math.Pi / 2
	}
}

func (p *Particle) updateVelocity() {
	p.ZAngle = max(-math.Pi/2, min(math.Pi/2, p.ZAngle))
	p.VX, p.VY, p.VZ = p.Speed*math.Cos(p.Angle)*math.Cos(p.ZAngle), -p.Speed*math.Sin(p.Angle)*math.Cos(p.ZAngle), p.Speed*math.Sin(p.ZAngle)
}

func (p *Particle) move(x, y, z float64) {
	p.VX, p.VY, p.VZ = x, y, z
	if x != 0 || y != 0 {
		a := math.Atan2(-y, x)
		p.Angle = a - math.Floor(a/(math.Pi*2))*math.Pi*2
	} else if z != 0 {
		p.ZAngle = math.Copysign(math.Pi/2, z)
	}
	if flat := math.Hypot(x, y); flat != 0 || z != 0 {
		p.ZAngle = math.Atan2(z, flat)
	}
	p.Speed = math.Sqrt(x*x + y*y + z*z)
}

// fire applies a once or impulse modifier when its random wait has passed.
func (p *Particle) fire(mi int, m Modifier, age, scale float64) {
	at, ok := p.due[mi]
	if !ok {
		at = random(m.MinTime, m.MaxTime)
		p.due[mi] = at
	}
	if age < at-1e-9 {
		return
	}
	p.change(m, scale)
	p.due[mi] = math.Inf(1)
	if m.Type == "impulse" {
		p.due[mi] = age + max(frameDelta, random(m.MinTime, m.MaxTime))
	}
}

func (p *Particle) change(m Modifier, scale float64) {
	for _, c := range m.changes() {
		p.set(c.Attribute, c.Operation, random(c.MinVal, c.MaxVal), scale)
	}
}

func (p *Particle) ramp(m Modifier, age, dt, scale float64) {
	if c, v, ok := m.ramp(age, dt); ok {
		p.set(c.Attribute, c.Operation, v, scale)
	}
}

// set combines a value with one attribute; additions to the position are scaled like movement.
func (p *Particle) set(attr, op string, v, scale float64) {
	attr = strings.ToLower(attr)
	var field *float64
	switch attr {
	case "x":
		field = &p.X
	case "y":
		field = &p.Y
	case "z":
		field = &p.Z
	case "alpha":
		field = &p.CurAlpha
	case "zoom":
		field = &p.CurZoom
	case "red":
		field = &p.CurRed
	case "green":
		field = &p.CurGreen
	case "blue":
		field = &p.CurBlue
	case "angle":
		field = &p.Angle
	case "zangle":
		field = &p.ZAngle
	case "speed":
		field = &p.Speed
	case "stretchx":
		field = &p.StretchX
	case "stretchy":
		field = &p.StretchY
	case "rotation":
		field = &p.CurRotation
	case "movex":
		field = &p.VX
	case "movey":
		field = &p.VY
	case "movez":
		field = &p.VZ
	case "spin":
		field = &p.Spin
	default:
		return
	}
	switch op {
	case "add":
		if attr == "x" || attr == "y" || attr == "z" {
			v *= scale
		}
		v += *field
	case "multiply":
		v *= *field
	}
	switch attr {
	case "alpha", "zoom", "red", "green", "blue":
		*field = max(0, v)
	case "stretchx", "stretchy":
		*field = limitStretch(v)
	case "angle":
		p.Angle = v - math.Floor(v/(math.Pi*2))*math.Pi*2
		p.updateVelocity()
	case "zangle":
		p.ZAngle = v
		p.updateVelocity()
	case "speed":
		v = max(0, v)
		if p.Speed > 0 {
			scale := v / p.Speed
			p.VX, p.VY, p.VZ, p.Speed = p.VX*scale, p.VY*scale, p.VZ*scale, v
		} else {
			p.Speed = v
			p.updateVelocity()
		}
	case "movex":
		p.move(v, p.VY, p.VZ)
	case "movey":
		p.move(p.VX, v, p.VZ)
	case "movez":
		p.move(p.VX, p.VY, v)
	default:
		*field = v
	}
}

// Presets is the emulator preset catalogue from the Suite.
var Presets = []Config{
	{
		Name: "Soft Light Stream", DelayMin: 0.05, DelayMax: 0.05, NrofParticles: 9, MaxParticles: 500,
		ParticleTypes: 1, EmitAutomatically: true, FirstInFront: true, Layer: 2,
		Particles: []Template{{Image: "light2s.png", Zoom: 2, Red: 0.35, Green: 0.51, Blue: 0.78, Alpha: 0.2, Lifetime: 4, Angle: math.Pi / 2, Speed: 2, StretchX: 1, StretchY: 1, Layer: 2}},
		Modifiers: []Modifier{
			{Scope: "local", Type: "impulse", Attribute: "angle", Operation: "add", MinVal: -0.04, MaxVal: 0.04},
			{Scope: "local", Type: "once", Attribute: "x", Operation: "add", MinVal: 0, MaxVal: 5},
			{Scope: "local", Type: "range", MinTime: 0.5, MaxTime: 4, Attribute: "alpha", Operation: "replace", MinVal: 0.66, MaxVal: 0},
			{Scope: "local", Type: "range", MinTime: 0.4, MaxTime: 4, Attribute: "zoom", Operation: "replace", MinVal: 0.6, MaxVal: 0},
			{Scope: "local", Type: "range", MinTime: 0.2, MaxTime: 1, Attribute: "speed", Operation: "replace", MinVal: 0.5, MaxVal: 3},
		},
	},
	{
		Name: "Default Smoke", DelayMin: 0.05, DelayMax: 0.15, NrofParticles: 3, MaxParticles: 200,
		ParticleTypes: 1, EmitAutomatically: true, FirstInFront: false,
		Particles: []Template{{Image: "g4_particle_smoke.png", Zoom: 1.5, Red: 1, Green: 0.8, Blue: 0.6, Alpha: 0.8, Lifetime: 3, Speed: 2, StretchX: 1, StretchY: 1}},
		Modifiers: []Modifier{
			{Scope: "local", Type: "once", Attribute: "angle", Operation: "replace", MinVal: 0, MaxVal: 6.28},
			{Scope: "local", Type: "once", Attribute: "speed", Operation: "replace", MinVal: 2, MaxVal: 4},
			{Scope: "local", Type: "range", MinTime: 0, MaxTime: 0.5, Attribute: "alpha", Operation: "replace", MinVal: 0.8, MaxVal: 1},
			{Scope: "local", Type: "range", MinTime: 0.5, MaxTime: 3, Attribute: "alpha", Operation: "replace", MinVal: 1, MaxVal: 0},
			{Scope: "local", Type: "range", MinTime: 0, MaxTime: 3, Attribute: "zoom", Operation: "replace", MinVal: 1.5, MaxVal: 0.5},
		},
	},
	{
		Name: "Glow Burst", DelayMin: 0.05, DelayMax: 0.08, NrofParticles: 1, MaxParticles: 120,
		ParticleTypes: 1, EmitAutomatically: true, FirstInFront: false, Offset: [3]float64{-2.5, -2, 0}, Layer: 3,
		Particles: []Template{{Image: "light4.png", Zoom: 0.3, Red: 1, Green: 0.5, Blue: 0.8, Alpha: 0.3, Mode: 0.2, Lifetime: 0.8, Angle: 1.57, Speed: 2.5, StretchX: 1, StretchY: 1, Layer: 3}},
		Modifiers: []Modifier{
			{Scope: "local", Type: "once", Attribute: "angle", Operation: "replace", MinVal: 0.97, MaxVal: 2.17},
			{Scope: "local", Type: "once", Attribute: "x", Operation: "replace", MinVal: -3, MaxVal: -2},
			{Scope: "local", Type: "once", Attribute: "speed", Operation: "replace", MinVal: 2.5, MaxVal: 10},
			{Scope: "local", Type: "range", MinTime: 0, MaxTime: 0.5, Attribute: "alpha", Operation: "replace", MinVal: 0.4, MaxVal: 0.15},
			{Scope: "local", Type: "range", MinTime: 0, MaxTime: 0.5, Attribute: "zoom", Operation: "replace", MinVal: 1, MaxVal: 0.1},
		},
	},
	{
		Name: "Magic Ring", DelayMin: 0.65, DelayMax: 0.65, NrofParticles: 2, MaxParticles: 3,
		ParticleTypes: 1, EmitAutomatically: true, FirstInFront: true, Offset: [3]float64{-1, 1.5, 0},
		Particles: []Template{{Image: "era_kozzy-circle-2.png", Zoom: 1.1, Red: 1, Green: 1, Blue: 1, Alpha: 0.8, Lifetime: 1.1, Angle: 0.5585, Speed: 0, StretchX: 2.5, StretchY: 1.4}},
		Modifiers: []Modifier{
			{Scope: "local", Type: "range", MinTime: 0, MaxTime: 0.4, Attribute: "green", Operation: "replace", MinVal: 1, MaxVal: 0.25},
			{Scope: "local", Type: "range", MinTime: 0, MaxTime: 0.4, Attribute: "blue", Operation: "replace", MinVal: 1, MaxVal: 0.7},
			{Scope: "local", Type: "range", MinTime: 0, MaxTime: 0.5, Attribute: "zoom", Operation: "replace", MinVal: 0, MaxVal: 2},
			{Scope: "local", Type: "range", MinTime: 0.5, MaxTime: 1.2, Attribute: "alpha", Operation: "replace", MinVal: 1, MaxVal: 0.5},
			{Scope: "local", Type: "range", MinTime: 0.8, MaxTime: 1, Attribute: "zoom", Operation: "replace", MinVal: 2, MaxVal: 0},
		},
	},
	scripted("Teleporter", teleporterScript),
}

// Source returns a GS2-style emitter script for the config; scripts with several emitters keep their own text.
func Source(c Config) string {
	if c.Script != "" && len(c.Emitters) > 0 {
		return c.Script
	}
	var b strings.Builder
	fmt.Fprintf(&b, "//#CLIENTSIDE\nfunction onCreated() {\n  with (findimg(200)) {\n    layer = %d;\n    x = thiso.x;\n    y = thiso.y;\n    with (emitter) {\n", c.Layer)
	fmt.Fprintf(&b, "      delaymin = %g;\n      delaymax = %g;\n      nrofparticles = %d;\n      maxparticles = %d;\n      emitautomatically = %t;\n      firstinfront = %t;\n", c.DelayMin, c.DelayMax, c.NrofParticles, c.MaxParticles, c.EmitAutomatically, c.FirstInFront)
	fmt.Fprintf(&b, "      particletypes = %d;\n      emissionoffset = {%g, %g, %g};\n", max(1, len(c.Particles)), c.Offset[0], c.Offset[1], c.Offset[2])
	if c.AttachPosition {
		b.WriteString("      attachposition = true;\n")
	}
	if c.MoveScale != nil {
		fmt.Fprintf(&b, "      movementfactor = %g;\n", *c.MoveScale)
	}
	for i, t := range c.Particles {
		fmt.Fprintf(&b, "      with (particles[%d]) {\n        image = \"%s\";\n", i, t.Image)
		for _, f := range []struct {
			name  string
			value float64
		}{{"zoom", t.Zoom}, {"red", t.Red}, {"green", t.Green}, {"blue", t.Blue}, {"alpha", t.Alpha}, {"mode", t.Mode}, {"lifetime", t.Lifetime}, {"angle", t.Angle}, {"zangle", t.ZAngle}, {"speed", t.Speed}, {"rotation", t.Rotation}, {"spin", t.Spin}, {"stretchx", t.StretchX}, {"stretchy", t.StretchY}, {"layer", float64(t.Layer)}} {
			fmt.Fprintf(&b, "        %s = %g;\n", f.name, f.value)
		}
		for _, f := range [][2]string{{"ani", t.Ani}, {"text", t.Text}, {"sound", t.Sound}, {"font", t.Font}, {"style", t.Style}} {
			if f[1] != "" {
				fmt.Fprintf(&b, "        %s = \"%s\";\n", f[0], f[1])
			}
		}
		if t.Ani != "" {
			fmt.Fprintf(&b, "        dir = %d;\n", t.Dir)
		}
		if t.Part != [4]int{} {
			fmt.Fprintf(&b, "        partx = %d;\n        party = %d;\n        partw = %d;\n        parth = %d;\n", t.Part[0], t.Part[1], t.Part[2], t.Part[3])
		}
		if t.OwnCenter {
			fmt.Fprintf(&b, "        useowncenter = true;\n        rotationcenter = {%g, %g};\n", t.Center[0], t.Center[1])
		}
		if t.Shadow {
			b.WriteString("        textshadow = true;\n")
		}
		if t.CustomShadow {
			fmt.Fprintf(&b, "        shadowoffset = {%g, %g};\n        shadowcolor = {%g, %g, %g, %g};\n", t.Shift[0], t.Shift[1], t.Tint[0], t.Tint[1], t.Tint[2], t.Tint[3])
		}
		b.WriteString("      }\n")
	}
	for _, m := range c.Modifiers {
		scope := "local"
		if strings.EqualFold(m.Scope, "global") {
			scope = "global"
		}
		variable := ""
		if len(m.Extra) > 0 {
			variable = "temp.mod = "
		}
		fmt.Fprintf(&b, "      %sadd%smodifier(\"%s\", %g, %g, \"%s\", \"%s\", %g, %g);\n", variable, scope, m.Type, m.MinTime, m.MaxTime, m.Attribute, m.Operation, m.MinVal, m.MaxVal)
		for _, e := range m.Extra {
			fmt.Fprintf(&b, "      temp.mod.addmod(\"%s\", \"%s\", %g, %g);\n", e.Attribute, e.Operation, e.MinVal, e.MaxVal)
		}
	}
	for _, e := range c.Emits {
		if e.At == nil {
			b.WriteString("      emit();\n")
		} else {
			fmt.Fprintf(&b, "      emitat({%g, %g, %g});\n", e.At[0], e.At[1], e.At[2])
		}
	}
	b.WriteString("    }\n  }\n}")
	return b.String()
}

// PresetNames returns the preset labels.
func PresetNames() []string {
	out := make([]string, len(Presets))
	for i := range Presets {
		out[i] = Presets[i].Name
	}
	return out
}
