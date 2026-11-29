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
}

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
	MovementFactor      float64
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
	modsDone                  map[int]bool
	intervals, steps          map[int]int
}

// System is a running emitter positioned in tiles.
type System struct {
	Config                            Config
	Particles                         []Particle
	X, Y                              float64
	ScreenW, ScreenH                  float64
	Frozen                            bool
	Emit                              bool
	clock, lastEmit, delay, remainder float64
	templateClock, pending            float64
	started                           bool
	nextGlobal, nextTemplate          map[int]float64
	globalDone, templateDone          map[int]bool
	children, drops                   []*System
}

// New creates a system from a config.
func New(cfg Config) *System { return NewAt(cfg, 24, 24) }

// NewAt creates a system whose emitter starts at the given tile position.

func NewAt(cfg Config, x, y float64) *System {
	if cfg.X != nil {
		x = *cfg.X
	}
	if cfg.Y != nil {
		y = *cfg.Y
	}
	cfg.Particles = slices.Clone(cfg.Particles)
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
		s.children = append(s.children, NewAt(child, 24, 24))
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
		for _, c := range append(slices.Clone(e.children), e.drops...) {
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
			visit(&e.Particles[i], images == 1)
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
	s.Particles, s.drops = nil, nil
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
	s.drops = slices.DeleteFunc(s.drops, func(d *System) bool {
		d.Step(dt)
		return len(d.Particles) == 0 && !d.Config.EmitAutomatically
	})
	if s.Emit && len(s.Config.Particles) > 0 {
		switch {
		case !s.started:
			s.started, s.lastEmit = true, s.clock
		case s.delay <= 0:
			if s.clock-s.lastEmit >= 1.0/20 {
				s.emit(0, s.Config.NrofParticles, false)
				s.lastEmit = s.clock
			}
		case s.delay <= 0.05:
			s.remainder += float64(s.Config.NrofParticles) * dt / max(s.delay, 0.001)
			if n := int(s.remainder); n > 0 {
				s.remainder -= float64(n)
				s.emit(dt, n, true)
			}
			s.lastEmit = s.clock
		case s.clock-s.lastEmit >= s.delay:
			spread := 0.0
			if s.delay <= 0.1 {
				spread = s.delay
			}
			s.emit(spread, s.Config.NrofParticles, false)
			s.lastEmit, s.delay = s.clock, random(s.Config.DelayMin, s.Config.DelayMax)
		}
	}
	triggered := map[int]bool{}
	for mi, m := range s.Config.Modifiers {
		triggered[mi] = global(m) && m.Type == "impulse" && s.clock >= s.nextGlobal[mi]
	}
	onceApplied := map[int]bool{}
	alive := s.Particles[:0]
	for i := range s.Particles {
		p := &s.Particles[i]
		age := p.Age + dt
		if s.Config.CheckBelowTerrain && p.Z+p.VZ*dt <= 0 && p.Age < p.Life {
			p.Z = 0
			drop := s.Config.DropWater
			if drop == nil {
				drop = s.Config.Drop
			}
			if drop != nil {
				d := NewAt(*drop, p.X, p.Y)
				d.emit(0, d.Config.NrofParticles, false)
				s.drops = append(s.drops, d)
			}
			continue
		}
		if age >= p.Life {
			continue
		}
		for mi, m := range s.Config.Modifiers {
			if global(m) {
				continue
			}
			in := age >= m.MinTime && age <= m.MaxTime
			switch {
			case m.Type == "once" && in && !p.modsDone[mi]:
				p.apply(m, 0, 0)
				p.modsDone[mi] = true
			case m.Type == "range" && in:
				p.apply(m, age, dt)
			case m.Type == "impulse" && age >= m.MinTime:
				interval := m.MaxTime - m.MinTime
				if interval <= 0 && m.MinTime == m.MaxTime {
					interval = m.MaxTime
				}
				if interval > 0 {
					n, last := int((age-m.MinTime)/interval), p.intervals[mi]
					if last == 0 {
						last = -1
					}
					if n > last {
						p.apply(m, 0, 0)
						p.intervals[mi] = n
					}
				} else if m.MinTime == 0 && m.MaxTime == 0 {
					p.zeroImpulse(mi, m)
				} else if in && !p.modsDone[mi] {
					p.apply(m, 0, 0)
					p.modsDone[mi] = true
				}
			}
		}
		for mi, m := range s.Config.Modifiers {
			if !global(m) {
				continue
			}
			in := p.Age >= m.MinTime && p.Age <= m.MaxTime
			switch {
			case m.Type == "impulse" && triggered[mi]:
				p.apply(m, 0, 0)
			case m.Type == "range" && in:
				p.apply(m, p.Age, dt)
			case m.Type == "once" && in && !s.globalDone[mi]:
				p.apply(m, 0, 0)
				onceApplied[mi] = true
			}
		}
		if !p.step(dt, s.Config.ParticleLifetime) {
			continue
		}
		if s.Config.ForceAboveTerrain && p.Z < 0 {
			p.Z = 0
		}
		if s.Config.AutoRotation {
			p.CurRotation = p.Angle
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
			run = in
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
			if t := &s.Config.Particles[i]; t.Image != "" {
				t.modify(m, now, dt)
			}
		}
	}
}

func (t *Template) modify(m Modifier, now, dt float64) {
	field := map[string]*float64{"alpha": &t.Alpha, "zoom": &t.Zoom, "red": &t.Red, "green": &t.Green, "blue": &t.Blue, "angle": &t.Angle, "zangle": &t.ZAngle, "speed": &t.Speed, "stretchx": &t.StretchX, "stretchy": &t.StretchY, "rotation": &t.Rotation, "spin": &t.Spin, "mode": &t.Mode, "lifetime": &t.Lifetime}[m.Attribute]
	if field == nil {
		return
	}
	v := random(m.MinVal, m.MaxVal)
	if m.Type == "range" {
		k := 1.0
		if m.MaxTime > m.MinTime {
			k = max(0, min(1, (now-m.MinTime)/(m.MaxTime-m.MinTime)))
		}
		v = m.MinVal + (m.MaxVal-m.MinVal)*k
	}
	switch {
	case m.Operation == "add" && m.Type == "range":
		v = *field + v*dt
	case m.Operation == "add":
		v += *field
	case m.Operation == "multiply":
		v *= *field
	}
	if slices.Contains([]string{"alpha", "zoom", "red", "green", "blue", "stretchx"}, m.Attribute) {
		v = max(0, v)
	}
	*field = v
}

func (s *System) clip(p *Particle) bool {
	c := s.Config
	if c.NoClipping || c.ClippingBox == nil && !c.ClipToScreen {
		return true
	}
	box := [6]float64{-s.X, -s.Y, -1000000, s.ScreenW/16 - s.X, s.ScreenH/16 - s.Y, 1000000}
	if c.ClippingBox != nil {
		box = *c.ClippingBox
	}
	if p.Z < box[2] || p.Z >= box[5] {
		return false
	}
	padX, padY := max(0.5, math.Abs(p.CurZoom*p.StretchX)*0.5), max(0.5, math.Abs(p.CurZoom*p.StretchY)*0.5)
	if p.X+padX >= box[0] && p.X-padX < box[3] && p.Y+padY >= box[1] && p.Y-padY < box[4] {
		return true
	}
	w, h := box[3]-box[0], box[4]-box[1]
	if !c.WrapToClippingBox || w <= 0 || h <= 0 {
		return false
	}
	p.X, p.Y = p.X-math.Floor((p.X-box[0])/w)*w, p.Y-math.Floor((p.Y-box[1])/h)*h
	return true
}

func (s *System) emit(spread float64, requested int, replace bool) {
	if requested < 1 || s.Config.MaxParticles < 1 {
		return
	}
	if replace {
		if overflow := len(s.Particles) + requested - s.Config.MaxParticles; overflow > 0 {
			s.Particles = s.Particles[min(overflow, len(s.Particles)):]
		}
	}
	count := min(requested, s.Config.MaxParticles-len(s.Particles))
	var types []int
	for i := 0; i < max(1, min(s.Config.ParticleTypes, len(s.Config.Particles))) && i < len(s.Config.Particles); i++ {
		if t := s.Config.Particles[i]; t.Image != "" || t.Text != "" || t.Polygon != nil {
			types = append(types, i)
		}
	}
	if len(types) == 0 {
		return
	}
	life, off := s.Config.ParticleLifetime, s.Config.Offset
	for i := 0; i < count; i++ {
		t := s.Config.Particles[types[rand.Intn(len(types))]]
		p := Particle{Template: t, Life: t.Lifetime, X: s.X + off[0]*life, Y: s.Y + off[1]*life, Z: off[2] * life, CurZoom: t.Zoom, CurAlpha: t.Alpha, CurRed: t.Red, CurGreen: t.Green, CurBlue: t.Blue, CurRotation: t.Rotation, modsDone: map[int]bool{}, intervals: map[int]int{}, steps: map[int]int{}}
		if f := s.Config.MovementFactor; f != 0 {
			angle, distance := math.Atan2(off[1], off[0])+f, math.Hypot(off[0], off[1])*life
			p.X, p.Y = s.X+math.Cos(angle)*distance, s.Y+math.Sin(angle)*distance
		}
		if s.Config.EmitAtTerrainHeight {
			p.Z = 0
		}
		p.X, p.Y, p.Z = p.X+t.Offset[0], p.Y+t.Offset[1], p.Z+t.Offset[2]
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
			if global(m) || m.MinTime != 0 || m.MaxTime != 0 {
				continue
			}
			if m.Type == "once" {
				p.apply(m, 0, 0)
				p.modsDone[mi] = true
			} else if m.Type == "impulse" {
				p.zeroImpulse(mi, m)
			}
		}
		if spread > 0 && count > 1 {
			if age := min(p.Life-0.001, spread*((float64(i)+rand.Float64())/float64(count))); age > 0 {
				p.step(age, life)
			}
		}
		s.Particles = append(s.Particles, p)
	}
}

func global(m Modifier) bool { return strings.EqualFold(m.Scope, "global") }

func random(lo, hi float64) float64 { return rand.Float64()*(hi-lo) + lo }

func (p *Particle) step(dt, scale float64) bool {
	if p.Age += dt; p.Age >= p.Life {
		return false
	}
	p.X, p.Y, p.Z, p.CurRotation = p.X+p.VX*dt*scale, p.Y+p.VY*dt*scale, p.Z+p.VZ*dt*scale, p.CurRotation+p.Spin*dt
	return true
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

func (p *Particle) zeroImpulse(mi int, m Modifier) {
	step := int(p.Age*30) + 1
	if p.steps[mi] == step {
		return
	}
	p.apply(m, 0, 0)
	p.steps[mi] = step
}

func (p *Particle) apply(m Modifier, age, dt float64) {
	attr, v := strings.ToLower(m.Attribute), 0.0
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
	default:
		return
	}
	if m.Type == "range" {
		if age < m.MinTime || age > m.MaxTime {
			return
		}
		t := 1.0
		if m.MaxTime > m.MinTime {
			t = max(0, min(1, (age-m.MinTime)/(m.MaxTime-m.MinTime)))
		}
		v = m.MinVal + (m.MaxVal-m.MinVal)*t
		if m.Operation == "add" {
			if dt == 0 {
				dt = 0.016
			}
			v = *field + v*dt
		}
	} else {
		v = random(m.MinVal, m.MaxVal)
		if m.Operation == "add" {
			v += *field
		}
	}
	if m.Operation == "multiply" {
		v *= *field
	}
	switch attr {
	case "alpha", "zoom":
		*field = max(0, v)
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
			{Scope: "local", Type: "once", Attribute: "x", Operation: "replace", MinVal: 21, MaxVal: 22},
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
}

// Source returns a GS2-style emitter script for the config.
func Source(c Config) string {
	var b strings.Builder
	fmt.Fprintf(&b, "//#CLIENTSIDE\nfunction onCreated() {\n  with (findimg(200)) {\n    layer = %d;\n    x = thiso.x;\n    y = thiso.y;\n    with (emitter) {\n", c.Layer)
	fmt.Fprintf(&b, "      delaymin = %g;\n      delaymax = %g;\n      nrofparticles = %d;\n      maxparticles = %d;\n      emitautomatically = %t;\n      firstinfront = %t;\n", c.DelayMin, c.DelayMax, c.NrofParticles, c.MaxParticles, c.EmitAutomatically, c.FirstInFront)
	fmt.Fprintf(&b, "      particletypes = %d;\n      emissionoffset = {%g, %g, %g};\n", max(1, len(c.Particles)), c.Offset[0], c.Offset[1], c.Offset[2])
	for i, t := range c.Particles {
		fmt.Fprintf(&b, "      with (particles[%d]) {\n        image = \"%s\";\n", i, t.Image)
		for _, f := range []struct {
			name  string
			value float64
		}{{"zoom", t.Zoom}, {"red", t.Red}, {"green", t.Green}, {"blue", t.Blue}, {"alpha", t.Alpha}, {"mode", t.Mode}, {"lifetime", t.Lifetime}, {"angle", t.Angle}, {"zangle", t.ZAngle}, {"speed", t.Speed}, {"rotation", t.Rotation}, {"spin", t.Spin}, {"stretchx", t.StretchX}, {"stretchy", t.StretchY}, {"layer", float64(t.Layer)}} {
			fmt.Fprintf(&b, "        %s = %g;\n", f.name, f.value)
		}
		b.WriteString("      }\n")
	}
	for _, m := range c.Modifiers {
		scope := "local"
		if strings.EqualFold(m.Scope, "global") {
			scope = "global"
		}
		fmt.Fprintf(&b, "      add%smodifier(\"%s\", %g, %g, \"%s\", \"%s\", %g, %g);\n", scope, m.Type, m.MinTime, m.MaxTime, m.Attribute, m.Operation, m.MinVal, m.MaxVal)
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
