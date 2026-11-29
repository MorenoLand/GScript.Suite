package app

import (
	"image"
	"math"
	"math/rand/v2"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/audio"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

type playThrown struct {
	typ                                   string
	startX, startY, endX, endY, age, time float64
}

type playLeap struct {
	x, y, vx, vy, age, life, rotation, spin float64
	src                                     image.Rectangle
	centered                                bool
}

var playLiftCrops = map[string]image.Point{"bush": {0, 338}, "vase": {64, 340}, "stone": {96, 338}, "blackstone": {96, 370}, "sign": {32, 340}}

var playLeapRects = func() map[string][]image.Rectangle {
	rect := func(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }
	shards := []image.Rectangle{rect(56, 82, 16, 14), rect(72, 82, 16, 14), rect(56, 96, 16, 14), rect(72, 96, 16, 14)}
	return map[string][]image.Rectangle{
		"bush": {rect(35, 8, 9, 8), rect(44, 0, 15, 16), rect(60, 0, 16, 16)}, "vase": shards, "blackstone": shards, "sign": shards,
		"stone": {rect(24, 82, 16, 16), rect(40, 82, 16, 16), rect(24, 98, 16, 16), rect(40, 98, 16, 16)},
	}
}()

func (a *App) spawnPlayLeaps(x, y float64, typ string) {
	rects := playLeapRects[typ]
	if len(rects) == 0 {
		return
	}
	if typ != "bush" {
		offsets := [4][2]float64{{-16, -16}, {0, -16}, {-16, 0}, {0, 0}}
		velocities := [4][2]float64{{-92, -82}, {92, -82}, {-82, 76}, {82, 76}}
		for i, src := range rects {
			a.playLeaps = append(a.playLeaps, playLeap{x: x + offsets[i][0], y: y + offsets[i][1], vx: velocities[i][0], vy: velocities[i][1], src: src, life: 0.32})
		}
		return
	}
	for range 4 {
		angle, speed := rand.Float64()*math.Pi*2-math.Pi, 55+rand.Float64()*60
		a.playLeaps = append(a.playLeaps, playLeap{x: x - 5 + rand.Float64()*10, y: y - 4 + rand.Float64()*7, vx: math.Cos(angle) * speed, vy: math.Sin(angle)*speed - 80 + rand.Float64()*50,
			src: rects[rand.IntN(len(rects))], life: 0.24 + rand.Float64()*0.12, rotation: rand.Float64()*math.Pi*2 - math.Pi, spin: -6 + rand.Float64()*12, centered: true})
	}
}

func (a *App) throwPlayObject() {
	ed := a.playingLevel
	if a.playCarrying == "" || a.playFreezeTimer > 0 || ed == nil {
		return
	}
	d := [][2]float64{{0, -0.8}, {-1, 0.2}, {0, 1.2}, {1, 0.2}}[a.playDir]
	t := playThrown{typ: a.playCarrying, startX: a.playX, startY: a.playY - 32}
	t.endX, t.endY = t.startX, t.startY
	for step := 1; step <= 9; step++ {
		t.endX, t.endY = t.startX+d[0]*16*float64(step), t.startY+d[1]*16*float64(step)
		if tile := ed.TileTypeAt(t.endX, t.endY); tile == 21 || tile == 22 {
			break
		}
	}
	t.time = 0.5 * math.Max(math.Hypot(t.endX-t.startX, t.endY-t.startY)/(16*9), 1.0/9)
	a.playThrows = append(a.playThrows, t)
	a.playCarrying = ""
	a.setPlayGani(a.pGani(0, "idle.gani"))
}

func (a *App) updatePlayEffects(ed *level.Editor, dt float64) {
	throws := a.playThrows[:0]
	for _, t := range a.playThrows {
		if t.age += dt; t.age < t.time {
			throws = append(throws, t)
		} else if ed.TileTypeAt(t.endX, t.endY) == 11 {
			audio.Play("water.wav")
		} else {
			a.spawnPlayLeaps(t.endX, t.endY, t.typ)
			audio.Play("crush.wav")
		}
	}
	a.playThrows = throws
	leaps := a.playLeaps[:0]
	for _, l := range a.playLeaps {
		l.age, l.x, l.y = l.age+dt, l.x+l.vx*dt, l.y+l.vy*dt
		l.vy, l.rotation = l.vy+360*dt, l.rotation+l.spin*dt
		if l.age < l.life {
			leaps = append(leaps, l)
		}
	}
	a.playLeaps = leaps
}

func drawPlaySprite(c *ui.Context, r image.Rectangle, ed *level.Editor, src image.Rectangle, wx, wy float64, zoom int) {
	img, err := assets.Image("images/sprites.png")
	if err != nil {
		return
	}
	at := image.Pt(r.Min.X+ed.PanX+int(wx*float64(zoom)), r.Min.Y+ed.PanY+int(wy*float64(zoom)))
	ui.DrawSubImage(c.Ops(), img, src, image.Rectangle{Min: at, Max: at.Add(src.Size().Mul(zoom))}, true)
}

func drawPlayLiftSprite(c *ui.Context, r image.Rectangle, ed *level.Editor, typ string, wx, wy float64, zoom int) {
	if at, ok := playLiftCrops[typ]; ok {
		drawPlaySprite(c, r, ed, image.Rectangle{Min: at, Max: at.Add(image.Pt(32, 32))}, wx, wy, zoom)
	}
}

// carriedPosition is where the carried object is drawn, moving up from the ground while it is being lifted.
func (a *App) carriedPosition() (float64, float64) {
	x, y := a.playX-16, a.playY-45
	if a.playFreezeTimer <= 0 {
		return x, y
	}
	move := [][4]float64{{-16, -28, -16, -34}, {-31, -12, -17, -31}, {-16, 0, -16, -26}, {-1, -12, -15, -31}}[a.playDir]
	t := 1 - a.playFreezeTimer/0.2
	return a.playX + move[0] + (move[2]-move[0])*t, a.playY - 23 + move[1] + (move[3]-move[1])*t
}

func (a *App) drawPlayEffects(c *ui.Context, r image.Rectangle, ed *level.Editor, zoom int) {
	defer clip.Rect(r).Push(c.Ops()).Pop()
	for _, t := range a.playThrows {
		p := math.Min(1, t.age/t.time)
		x, y := t.startX+(t.endX-t.startX)*p, t.startY+(t.endY-t.startY)*p
		drawPlaySprite(c, r, ed, image.Rect(0, 0, 24, 12), x-12, y+3, zoom)
		drawPlayLiftSprite(c, r, ed, t.typ, x-16, y-math.Sin(p*math.Pi)*28-16, zoom)
	}
	for _, l := range a.playLeaps {
		pivot := f32.Pt(float32(r.Min.X+ed.PanX)+float32(l.x*float64(zoom)), float32(r.Min.Y+ed.PanY)+float32(l.y*float64(zoom)))
		func() {
			defer op.Affine(f32.Affine2D{}.Rotate(pivot, float32(l.rotation))).Push(c.Ops()).Pop()
			x, y := l.x, l.y
			if l.centered {
				x, y = x-float64(l.src.Dx())/2, y-float64(l.src.Dy())/2
			}
			drawPlaySprite(c, r, ed, l.src, x, y, zoom)
		}()
	}
}
