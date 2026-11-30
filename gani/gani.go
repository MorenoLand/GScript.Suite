// Package gani parses, renders and writes Gani animations.
package gani

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"gioui.org/f32"
	"gioui.org/op"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

// Sprite is one SPRITE definition.
type Sprite struct {
	Index        int
	Type         string
	CustomImage  string
	Left, Top    int
	Width        int
	Height       int
	Comment      string
	XScale       float64
	YScale       float64
	Rotation     float64
	Zoom         float64
	Mode         *int
	ColorEffect  *[4]float64
	Attached     []Attach
	AttachBehind int
}

// Attach couples another sprite to this one.
type Attach struct {
	Index  int
	Offset image.Point
}

// Piece is one sprite placement in a frame direction.
type Piece struct {
	SpriteIndex int
	SpriteName  string
	XOffset     int
	YOffset     int
}

// Sound is a frame sound.
type Sound struct {
	FileName string
	XOffset  float64
	YOffset  float64
	Tag      int
}

// Frame is one animation frame with four directions.
type Frame struct {
	Dirs     [4][]Piece
	Duration int
	Sounds   []Sound
}

// Animation is a parsed Gani file.
type Animation struct {
	Movie            bool
	Sprites          map[int]*Sprite
	Order            []int
	Defaults         map[string]string
	DefaultOrder     []string
	Loop             bool
	Continuous       bool
	SingleDir        bool
	Antialias        bool
	RotateProjectile bool
	HasLayer         bool
	Layer            int
	FrameCount       int
	NextAni          string
	Frames           []Frame
	Script           string
	Raw              []byte
	MovieActors      []string
	MovieItems       []MovieItem
}

// MovieItem is one actor, sprite, sound or text object in a movie animation.
type MovieItem struct {
	ID     int
	Kind   string
	Name   string
	Frames map[int]string
}

// MovieFrameIDs returns the sorted keyframe numbers of an item.
func (m *MovieItem) MovieFrameIDs() []int {
	ids := make([]int, 0, len(m.Frames))
	for id := range m.Frames {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	return ids
}

var knownTypes = map[string]bool{
	"HEAD": true, "BODY": true, "SWORD": true, "SHIELD": true, "SPRITES": true,
	"HORSE": true, "PICS": true,
}

func isCustomType(t string) bool {
	if knownTypes[t] {
		return false
	}
	if strings.HasPrefix(t, "ATTR") || strings.HasPrefix(t, "PARAM") {
		return false
	}
	return true
}

func atoi(s string) int {
	v, _ := strconv.Atoi(strings.TrimSpace(s))
	return v
}

func atof(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v
}

// Parse reads a Gani file.
func Parse(data []byte) (*Animation, error) {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	a := &Animation{
		Sprites:  map[int]*Sprite{},
		Defaults: map[string]string{},
		Raw:      append([]byte(nil), data...),
	}
	if len(lines) > 0 {
		head := strings.TrimSpace(lines[0])
		if head == "GANI0002" {
			a.Movie = true
		}
	}
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		words := strings.Fields(line)
		if len(words) == 0 {
			continue
		}
		switch words[0] {
		case "SPRITE":
			if len(words) >= 6 {
				sp := &Sprite{Index: atoi(words[1]), Type: words[2], XScale: 1, YScale: 1, Zoom: 1}
				if isCustomType(sp.Type) {
					sp.CustomImage = sp.Type
					sp.Type = "CUSTOM"
				}
				sp.Left = atoi(words[3])
				sp.Top = atoi(words[4])
				sp.Width = max(0, atoi(words[5]))
				if len(words) >= 7 {
					sp.Height = max(0, atoi(words[6]))
				}
				if len(words) > 7 {
					sp.Comment = strings.Join(words[7:], " ")
				}
				a.Sprites[sp.Index] = sp
				a.Order = append(a.Order, sp.Index)
			}
		case "STRETCHXEFFECT":
			if len(words) >= 3 {
				if sp := a.Sprites[atoi(words[1])]; sp != nil {
					sp.XScale = atof(words[2])
				}
			}
		case "STRETCHYEFFECT":
			if len(words) >= 3 {
				if sp := a.Sprites[atoi(words[1])]; sp != nil {
					sp.YScale = atof(words[2])
				}
			}
		case "ROTATEEFFECT":
			if len(words) >= 3 {
				if sp := a.Sprites[atoi(words[1])]; sp != nil {
					sp.Rotation = atof(words[2]) * 180 / 3.141592653589793
				}
			}
		case "COLOREFFECT":
			if len(words) >= 6 {
				if sp := a.Sprites[atoi(words[1])]; sp != nil {
					sp.ColorEffect = &[4]float64{atof(words[2]), atof(words[3]), atof(words[4]), atof(words[5])}
				}
			}
		case "ZOOMEFFECT":
			if len(words) >= 3 {
				if sp := a.Sprites[atoi(words[1])]; sp != nil {
					sp.Zoom = atof(words[2])
				}
			}
		case "EFFECTMODE":
			if len(words) >= 3 {
				if sp := a.Sprites[atoi(words[1])]; sp != nil {
					m := atoi(words[2])
					sp.Mode = &m
				}
			}
		case "ATTACHSPRITE", "ATTACHSPRITE2":
			if len(words) >= 5 {
				parent := a.Sprites[atoi(words[1])]
				if parent != nil {
					at := Attach{Index: atoi(words[2]), Offset: image.Pt(atoi(words[3]), atoi(words[4]))}
					if words[0] == "ATTACHSPRITE2" {
						parent.Attached = slices.Insert(parent.Attached, parent.AttachBehind, at)
						parent.AttachBehind++
					} else {
						parent.Attached = append(parent.Attached, at)
					}
				}
			}
		case "LAYER":
			a.HasLayer = true
			if len(words) >= 2 {
				a.Layer = atoi(words[1])
			}
		case "ANTIALIAS":
			a.Antialias = true
		case "ROTATEPROJECTILE":
			a.RotateProjectile = true
		case "LOOP":
			a.Loop = true
		case "CONTINUOUS":
			a.Continuous = true
		case "FRAMES":
			if len(words) >= 2 {
				a.FrameCount = max(1, atoi(words[1]))
			}
		case "SETBACKTO":
			if len(words) >= 2 {
				a.NextAni = words[1]
			}
		case "SINGLEDIR", "SINGLEDIRECTION":
			a.SingleDir = true
		case "ANI":
			i = a.parseFrames(lines, i+1)
		case "SCRIPT":
			var b strings.Builder
			for i++; i < len(lines) && strings.TrimSpace(lines[i]) != "SCRIPTEND"; i++ {
				b.WriteString(lines[i])
				b.WriteByte('\n')
			}
			a.Script = strings.TrimRight(b.String(), "\n")
		case "MOVIE":
			a.Movie = true
			var cur *MovieItem
			for i++; i < len(lines); i++ {
				t := strings.TrimSpace(lines[i])
				if t == "MOVIEEND" {
					break
				}
				if t == "" {
					continue
				}
				mw := strings.Fields(t)
				if len(mw) == 0 {
					continue
				}
				switch mw[0] {
				case "ACTOR":
					if len(mw) >= 2 {
						kind := strings.ToUpper(mw[1])
						name := strings.Join(mw[2:], " ")
						a.MovieItems = append(a.MovieItems, MovieItem{ID: len(a.MovieItems), Kind: kind, Name: name, Frames: map[int]string{}})
						cur = &a.MovieItems[len(a.MovieItems)-1]
					}
				case "FRAME":
					if cur != nil && len(mw) >= 3 {
						parts := strings.SplitN(t, " ", 3)
						if len(parts) == 3 {
							cur.Frames[atoi(parts[1])] = parts[2]
						}
					}
				case "ACTOREND":
					cur = nil
				}
			}
		default:
			if strings.HasPrefix(words[0], "DEFAULT") && len(words) >= 2 {
				t := strings.TrimPrefix(words[0], "DEFAULT")
				if _, ok := a.Defaults[t]; !ok {
					a.DefaultOrder = append(a.DefaultOrder, t)
				}
				a.Defaults[t] = words[1]
			}
		}
	}
	return a, nil
}

func (a *Animation) parseFrames(lines []string, start int) int {
	i := start
	dirs := 4
	if a.SingleDir {
		dirs = 1
	}
	frame := Frame{Duration: 50}
	dir := 0
	for ; i < len(lines); i++ {
		raw := lines[i]
		line := strings.TrimSpace(raw)
		if line == "ANIEND" {
			if dir > 0 {
				a.Frames = append(a.Frames, frame)
			}
			return i
		}
		if line == "" {
			if raw != "" && (raw[0] == ' ' || raw[0] == '\t') {
				if dir < dirs {
					frame.Dirs[dir] = nil
					dir++
					if dir >= dirs {
						a.Frames = append(a.Frames, frame)
						frame = Frame{Duration: 50}
						dir = 0
					}
				}
			}
			continue
		}
		if strings.HasPrefix(line, "WAIT") {
			if len(a.Frames) > 0 {
				a.Frames[len(a.Frames)-1].Duration += atoi(strings.TrimSpace(strings.TrimPrefix(line, "WAIT"))) * 50
			} else if dir > 0 {
				frame.Duration += atoi(strings.TrimSpace(strings.TrimPrefix(line, "WAIT"))) * 50
			}
			continue
		}
		if strings.HasPrefix(line, "PLAYSOUND") {
			words := strings.Fields(line)
			if len(words) >= 2 {
				s := Sound{FileName: words[1], XOffset: 1.5, YOffset: 2}
				if len(words) >= 3 {
					s.XOffset = atof(words[2])
				}
				if len(words) >= 4 {
					s.YOffset = atof(words[3])
				}
				s.XOffset *= 16
				s.YOffset *= 16
				if len(a.Frames) > 0 {
					s.Tag = max(1, a.Frames[len(a.Frames)-1].Duration/50)
					a.Frames[len(a.Frames)-1].Sounds = append(a.Frames[len(a.Frames)-1].Sounds, s)
				} else {
					frame.Sounds = append(frame.Sounds, s)
				}
			}
			continue
		}
		if raw == line {
			// Single-direction gani files frequently put their only piece
			// line at column zero; treat any non-command as frame data.
		}
		pieces := parsePieces(line)
		frame.Dirs[dir] = pieces
		dir++
		if dir >= dirs {
			a.Frames = append(a.Frames, frame)
			frame = Frame{Duration: 50}
			dir = 0
		}
	}
	if dir > 0 {
		a.Frames = append(a.Frames, frame)
	}
	return i
}

func parsePieces(line string) []Piece {
	parts := strings.Split(line, ",")
	out := make([]Piece, 0, len(parts))
	for _, part := range parts {
		fields := strings.Fields(part)
		if len(fields) < 3 {
			continue
		}
		p := Piece{XOffset: atoi(fields[len(fields)-2]), YOffset: atoi(fields[len(fields)-1])}
		head := strings.Join(fields[:len(fields)-2], " ")
		if n, err := strconv.Atoi(head); err == nil {
			p.SpriteIndex = n
		} else {
			p.SpriteIndex = -1
			p.SpriteName = head
		}
		out = append(out, p)
	}
	return out
}

// ImageFor returns the image for a sprite type/default.
func (a *Animation) ImageFor(sp *Sprite) image.Image {
	if sp == nil {
		return nil
	}
	if sp.Type == "CUSTOM" {
		if img, err := assets.Image(sp.CustomImage); err == nil {
			return img
		}
		if img, err := assets.Image(filepath.Join("images", sp.CustomImage)); err == nil {
			return img
		}
		return nil
	}
	name, fallback := a.Defaults[sp.Type], typeImages[sp.Type]
	if lower := strings.ToLower(name); name == "__movie_empty__" || strings.HasPrefix(lower, "no-") && strings.HasSuffix(lower, ".png") {
		return nil
	}
	if name == "" && (sp.Type == "ATTR1" || sp.Type == "ATTR2" || sp.Type == "ATTR3") {
		name = "hat0.png"
	}
	for _, name := range []string{name, fallback} {
		if name == "" {
			continue
		}
		for _, path := range []string{name, filepath.Join("images", name), filepath.Join("ganis", name)} {
			if img, err := assets.Image(path); err == nil {
				return img
			}
		}
	}
	return nil
}

var typeImages = map[string]string{"SPRITES": "sprites.png", "HEAD": "head19.png", "BODY": "body.png", "SHIELD": "shield1.png", "SWORD": "sword1.png", "HORSE": "ride.png", "PICS": "pics1.png"}

// ResolvePiece turns a named piece into a sprite index.
func (a *Animation) ResolvePiece(p Piece) *Sprite {
	if p.SpriteIndex >= 0 {
		return a.Sprites[p.SpriteIndex]
	}
	for _, idx := range a.Order {
		if sp := a.Sprites[idx]; sp != nil && sp.CustomImage == p.SpriteName {
			return sp
		}
	}
	for _, idx := range a.Order {
		sp := a.Sprites[idx]
		if sp != nil && (sp.Comment == p.SpriteName || sp.Type == p.SpriteName) {
			return sp
		}
	}
	return nil
}

// Bounds returns the union of all frame sprite rectangles in pixels.
func (a *Animation) Bounds() image.Rectangle {
	rect := image.Rectangle{}
	for i := range a.Frames {
		for dir := 0; dir < 4; dir++ {
			for _, p := range a.Frames[i].Dirs[dir] {
				sp := a.ResolvePiece(p)
				if sp == nil {
					continue
				}
				r := image.Rect(p.XOffset, p.YOffset, p.XOffset+sp.Width, p.YOffset+sp.Height)
				if rect.Empty() {
					rect = r
				} else {
					rect = rect.Union(r)
				}
			}
		}
	}
	if rect.Empty() {
		return image.Rect(-16, -16, 16, 16)
	}
	return rect
}

// Clone returns a deep copy of the animation.
func (a *Animation) Clone() *Animation {
	if a == nil {
		return nil
	}
	c := *a
	c.Sprites = make(map[int]*Sprite, len(a.Sprites))
	for k, v := range a.Sprites {
		sp := *v
		sp.Attached = append([]Attach(nil), v.Attached...)
		c.Sprites[k] = &sp
	}
	c.Order = append([]int(nil), a.Order...)
	c.Defaults = make(map[string]string, len(a.Defaults))
	for k, v := range a.Defaults {
		c.Defaults[k] = v
	}
	c.DefaultOrder = append([]string(nil), a.DefaultOrder...)
	c.Frames = make([]Frame, len(a.Frames))
	for i, f := range a.Frames {
		c.Frames[i] = f
		for d := range f.Dirs {
			c.Frames[i].Dirs[d] = append([]Piece(nil), f.Dirs[d]...)
		}
		c.Frames[i].Sounds = append([]Sound(nil), f.Sounds...)
	}
	c.Raw = append([]byte(nil), a.Raw...)
	c.MovieItems = make([]MovieItem, len(a.MovieItems))
	for i, it := range a.MovieItems {
		ni := it
		ni.Frames = make(map[int]string, len(it.Frames))
		for k, v := range it.Frames {
			ni.Frames[k] = v
		}
		c.MovieItems[i] = ni
	}
	return &c
}

// New returns an empty single-direction animation.
func New() *Animation {
	a := &Animation{Sprites: map[int]*Sprite{}, Defaults: map[string]string{}, SingleDir: true}
	a.Defaults["SPRITES"] = "sprites.png"
	a.DefaultOrder = []string{"SPRITES"}
	sp := &Sprite{Index: 0, Type: "SPRITES", Width: 24, Height: 12, Comment: "shadow", XScale: 1, YScale: 1, Zoom: 1}
	a.Sprites[0] = sp
	a.Order = []int{0}
	f := Frame{Duration: 50}
	for d := 0; d < 4; d++ {
		f.Dirs[d] = []Piece{{SpriteIndex: 0}}
	}
	a.Frames = []Frame{f}
	return a
}

// TotalDuration returns the animation length in milliseconds.
func (a *Animation) TotalDuration() int {
	t := 0
	for _, f := range a.Frames {
		t += f.Duration
	}
	if t <= 0 {
		return 50
	}
	return t
}

// FrameAt returns the frame index at time ms, honouring loop/continuous.
func (a *Animation) FrameAt(ms int) int {
	if len(a.Frames) == 0 {
		return 0
	}
	total := a.TotalDuration()
	if a.Loop && total > 0 {
		ms %= total
	}
	acc := 0
	for i, f := range a.Frames {
		acc += f.Duration
		if ms < acc {
			return i
		}
	}
	return len(a.Frames) - 1
}

// Encode serialises the animation. Unmodified documents return the original
// bytes byte-for-byte.
func (a *Animation) Encode() []byte {
	var b strings.Builder
	if a.Movie {
		b.WriteString("GANI0002\n")
	} else {
		b.WriteString("GANI0001\n")
	}
	var other []string
	for _, idx := range a.Order {
		sp := a.Sprites[idx]
		if sp == nil {
			continue
		}
		typ := sp.Type
		if typ == "CUSTOM" {
			typ = sp.CustomImage
		}
		fmt.Fprintf(&b, "SPRITE %4d %-15s %4d %4d %4d %4d %s\n", sp.Index, typ, sp.Left, sp.Top, sp.Width, sp.Height, sp.Comment)
		for i, at := range sp.Attached {
			cmd := "ATTACHSPRITE"
			if i < sp.AttachBehind {
				cmd = "ATTACHSPRITE2"
			}
			other = append(other, fmt.Sprintf("%s %4d %4d %4d %4d", cmd, sp.Index, at.Index, at.Offset.X, at.Offset.Y))
		}
		if sp.Zoom != 0 && sp.Zoom != 1 {
			other = append(other, fmt.Sprintf("ZOOMEFFECT %4d %s", sp.Index, trimFloat(sp.Zoom)))
		}
		if sp.XScale != 0 && sp.XScale != 1 {
			other = append(other, fmt.Sprintf("STRETCHXEFFECT %4d %s", sp.Index, trimFloat(sp.XScale)))
		}
		if sp.YScale != 0 && sp.YScale != 1 {
			other = append(other, fmt.Sprintf("STRETCHYEFFECT %4d %s", sp.Index, trimFloat(sp.YScale)))
		}
		if sp.Rotation != 0 {
			other = append(other, fmt.Sprintf("ROTATEEFFECT %4d %s", sp.Index, trimFloat(sp.Rotation*3.141592653589793/180)))
		}
		if sp.Mode != nil {
			other = append(other, fmt.Sprintf("EFFECTMODE %4d %d", sp.Index, *sp.Mode))
		}
		if sp.ColorEffect != nil {
			other = append(other, fmt.Sprintf("COLOREFFECT %4d %s %s %s %s", sp.Index, trimFloat(sp.ColorEffect[0]), trimFloat(sp.ColorEffect[1]), trimFloat(sp.ColorEffect[2]), trimFloat(sp.ColorEffect[3])))
		}
	}
	if a.Movie || (a.FrameCount != 0 && a.FrameCount != 100) {
		fc := a.FrameCount
		if fc == 0 {
			fc = len(a.Frames)
		}
		if fc == 0 {
			fc = 100
		}
		fmt.Fprintf(&b, "FRAMES %d\n", max(1, fc))
	}
	for _, t := range a.DefaultOrder {
		if v := a.Defaults[t]; v != "" {
			fmt.Fprintf(&b, "DEFAULT%s %s\n", t, v)
		}
	}
	if a.Loop {
		b.WriteString("LOOP\n")
	}
	if a.Continuous {
		b.WriteString("CONTINUOUS\n")
	}
	if a.NextAni != "" {
		fmt.Fprintf(&b, "SETBACKTO %s\n", a.NextAni)
	}
	if a.HasLayer {
		fmt.Fprintf(&b, "LAYER %d\n", a.Layer)
	}
	if a.Antialias {
		b.WriteString("ANTIALIAS\n")
	}
	if a.RotateProjectile {
		b.WriteString("ROTATEPROJECTILE\n")
	}
	if a.SingleDir && !a.Movie {
		b.WriteString("SINGLEDIRECTION\n")
	}
	for _, cmd := range other {
		b.WriteString(cmd)
		b.WriteByte('\n')
	}
	if a.Movie {
		b.WriteString("MOVIE\n")
		for i := range a.MovieItems {
			item := &a.MovieItems[i]
			if i > 0 {
				b.WriteByte('\n')
			}
			fmt.Fprintf(&b, "  ACTOR %s %s\n", item.Kind, item.Name)
			for _, fid := range item.MovieFrameIDs() {
				fmt.Fprintf(&b, "    FRAME %d %s\n", fid, item.Frames[fid])
			}
			b.WriteString("  ACTOREND\n")
		}
		b.WriteString("MOVIEEND\n")
		if a.Script != "" {
			b.WriteString("SCRIPT\n" + a.Script + "\nSCRIPTEND\n")
		}
		return []byte(b.String())
	}
	b.WriteString("ANI\n")
	dirs := 4
	if a.SingleDir {
		dirs = 1
	}
	for _, f := range a.Frames {
		for dir := 0; dir < dirs; dir++ {
			pieces := f.Dirs[dir]
			b.WriteByte(' ')
			for i, p := range pieces {
				if i > 0 {
					b.WriteByte(',')
				}
				name := strconv.Itoa(p.SpriteIndex)
				if p.SpriteIndex < 0 {
					name = p.SpriteName
				}
				fmt.Fprintf(&b, "%s %3d %3d", name, p.XOffset, p.YOffset)
			}
			b.WriteByte('\n')
		}
		totalWaits := max(0, (f.Duration-50)/50)
		emitted := 0
		for _, s := range f.Sounds {
			tag := s.Tag
			if tag < 1 {
				tag = 1
			}
			for emitted < tag-1 && emitted < totalWaits {
				b.WriteString("WAIT 1\n")
				emitted++
			}
			fmt.Fprintf(&b, "PLAYSOUND %s %s %s\n", s.FileName, trimFloat(s.XOffset/16), trimFloat(s.YOffset/16))
		}
		for emitted < totalWaits {
			b.WriteString("WAIT 1\n")
			emitted++
		}
		b.WriteByte('\n')
	}
	b.WriteString("ANIEND\n")
	if a.Script != "" {
		b.WriteString("SCRIPT\n" + a.Script + "\nSCRIPTEND\n")
	}
	return []byte(b.String())
}

func trimFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// Render draws a frame into r, optionally with a direction and zoom.
// FrameBounds returns the union of sprite rectangles for a frame and direction.
func FrameBounds(a *Animation, frame, dir int) image.Rectangle {
	if a == nil || len(a.Frames) == 0 {
		return image.Rectangle{}
	}
	if frame < 0 || frame >= len(a.Frames) {
		frame = 0
	}
	if dir < 0 || dir > 3 {
		dir = 2
	}
	f := a.Frames[frame]
	pieces := f.Dirs[dir]
	bb := image.Rectangle{}
	for _, p := range pieces {
		sp := a.ResolvePiece(p)
		if sp == nil {
			continue
		}
		zoom, sx, sy := spriteScale(sp)
		cx := float64(p.XOffset) + float64(sp.Width)*zoom/2
		cy := float64(p.YOffset) + float64(sp.Height)*zoom/2
		hw := float64(sp.Width) * zoom * sx / 2
		hh := float64(sp.Height) * zoom * sy / 2
		ang := sp.Rotation * math.Pi / 180
		cos, sin := math.Cos(ang), math.Sin(ang)
		minX, minY := math.Inf(1), math.Inf(1)
		maxX, maxY := math.Inf(-1), math.Inf(-1)
		for _, q := range [][2]float64{{-hw, -hh}, {hw, -hh}, {hw, hh}, {-hw, hh}} {
			x := cx + q[0]*cos - q[1]*sin
			y := cy + q[0]*sin + q[1]*cos
			minX, minY = math.Min(minX, x), math.Min(minY, y)
			maxX, maxY = math.Max(maxX, x), math.Max(maxY, y)
		}
		pr := image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY)))
		if bb.Empty() {
			bb = pr
		} else {
			bb = bb.Union(pr)
		}
	}
	return bb
}

// RenderAtColored is RenderAt with body palette recolouring (player colours).
func RenderAtColored(c *ui.Context, x, y int, a *Animation, frame, dir int, zoom float64, skip map[string]bool, cols *[5]color.NRGBA) {
	if a == nil || len(a.Frames) == 0 {
		return
	}
	if frame < 0 || frame >= len(a.Frames) {
		frame = 0
	}
	if dir < 0 || dir > 3 {
		dir = 2
	}
	z := zoom
	if z <= 0 {
		z = 1
	}
	for _, p := range a.Frames[frame].Dirs[dir] {
		sp := a.ResolvePiece(p)
		if sp == nil || skip[sp.Type] {
			continue
		}
		a.drawSprite(c, sp, p.XOffset, p.YOffset, z, x, y, cols)
	}
}

var bodyRecolorCache = map[string]*image.RGBA{}

type bodyPal struct {
	r, g, b uint8
	slot    int
}

var bodyPalette = []bodyPal{
	{255, 255, 255, 1},
	{255, 173, 107, 0},
	{255, 0, 0, 2},
	{206, 24, 41, 3},
	{0, 0, 255, 4},
}

func recolorBody(img image.Image, src image.Rectangle, cols *[5]color.NRGBA) *image.RGBA {
	key := fmt.Sprintf("%p:%v:%v", img, src, *cols)
	if cached := bodyRecolorCache[key]; cached != nil {
		return cached
	}
	w, h := src.Dx(), src.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			col := color.NRGBAModel.Convert(img.At(src.Min.X+x, src.Min.Y+y)).(color.NRGBA)
			if col.A >= 10 {
				for _, p := range bodyPalette {
					if cols[p.slot].A == 0 {
						continue
					}
					dr := int(col.R) - int(p.r)
					dg := int(col.G) - int(p.g)
					db := int(col.B) - int(p.b)
					if dr < 0 {
						dr = -dr
					}
					if dg < 0 {
						dg = -dg
					}
					if db < 0 {
						db = -db
					}
					if dr+dg+db < 40 {
						col.R, col.G, col.B = cols[p.slot].R, cols[p.slot].G, cols[p.slot].B
						break
					}
				}
			}
			out.Set(x, y, col)
		}
	}
	if len(bodyRecolorCache) > 256 {
		for _, old := range bodyRecolorCache {
			ui.Forget(old)
		}
		clear(bodyRecolorCache)
	}
	bodyRecolorCache[key] = out
	assets.Retain(out)
	return out
}

func Render(c *ui.Context, r image.Rectangle, a *Animation, frame, dir, zoom int) {
	render(c, r, a, frame, dir, zoom, nil)
}

// RenderAt draws a frame with the animation canvas anchored at (x, y), matching
// the reference player renderer rather than centring the frame bounds.
func RenderAt(c *ui.Context, x, y int, a *Animation, frame, dir int, zoom float64, skip map[string]bool) {
	if a == nil || len(a.Frames) == 0 {
		return
	}
	if frame < 0 || frame >= len(a.Frames) {
		frame = 0
	}
	if dir < 0 || dir > 3 {
		dir = 2
	}
	z := zoom
	if z <= 0 {
		z = 1
	}
	for _, p := range a.Frames[frame].Dirs[dir] {
		sp := a.ResolvePiece(p)
		if sp == nil || skip[sp.Type] {
			continue
		}
		a.drawSprite(c, sp, p.XOffset, p.YOffset, z, x, y, nil)
	}
}

// RenderWithout is Render with sprite types in skip omitted (for player
// compositions that should not show editor defaults such as hats).
func RenderWithout(c *ui.Context, r image.Rectangle, a *Animation, frame, dir, zoom int, skip map[string]bool) {
	render(c, r, a, frame, dir, zoom, skip)
}

func render(c *ui.Context, r image.Rectangle, a *Animation, frame, dir, zoom int, skip map[string]bool) {
	if a == nil || len(a.Frames) == 0 {
		return
	}
	if frame < 0 || frame >= len(a.Frames) {
		frame = 0
	}
	if dir < 0 || dir > 3 {
		dir = 2
	}
	f := a.Frames[frame]
	pieces := f.Dirs[dir]
	bb := image.Rectangle{}
	for _, p := range pieces {
		sp := a.ResolvePiece(p)
		if sp == nil || skip[sp.Type] {
			continue
		}
		pr := image.Rect(p.XOffset, p.YOffset, p.XOffset+sp.Width, p.YOffset+sp.Height)
		if bb.Empty() {
			bb = pr
		} else {
			bb = bb.Union(pr)
		}
	}
	if bb.Empty() {
		return
	}
	z := zoom
	if z < 1 {
		z = 1
	}
	cx := r.Min.X + r.Dx()/2 - (bb.Min.X+bb.Dx()/2)*z
	cy := r.Min.Y + r.Dy()/2 - (bb.Min.Y+bb.Dy()/2)*z
	for _, p := range pieces {
		sp := a.ResolvePiece(p)
		if sp == nil || skip[sp.Type] {
			continue
		}
		a.drawSprite(c, sp, p.XOffset, p.YOffset, float64(z), cx, cy, nil)
	}
}

func (a *Animation) drawSprite(c *ui.Context, sp *Sprite, ox, oy int, z float64, cx, cy int, cols *[5]color.NRGBA) {
	img := a.ImageFor(sp)
	if img == nil {
		return
	}
	zoom := sp.Zoom
	if zoom <= 0 {
		zoom = 1
	}
	sxScale := sp.XScale
	if sxScale == 0 {
		sxScale = 1
	}
	syScale := sp.YScale
	if syScale == 0 {
		syScale = 1
	}
	w := int(float64(sp.Width) * zoom * sxScale)
	h := int(float64(sp.Height) * zoom * syScale)
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	scaled := func(v int) int { return int(math.Round(float64(v) * z)) }
	baseW := int(float64(sp.Width) * zoom * z)
	baseH := int(float64(sp.Height) * zoom * z)
	sx := cx + scaled(ox) + (baseW-scaled(w))/2
	sy := cy + scaled(oy) + (baseH-scaled(h))/2
	src := image.Rect(sp.Left, sp.Top, sp.Left+sp.Width, sp.Top+sp.Height)
	dst := image.Rect(sx, sy, sx+scaled(w), sy+scaled(h))
	if sp.Rotation != 0 {
		center := f32.Pt(float32(sx+dst.Dx()/2), float32(sy+dst.Dy()/2))
		defer op.Affine(f32.Affine2D{}.Rotate(center, float32(sp.Rotation*math.Pi/180))).Push(c.Ops()).Pop()
	}
	children := func(from, to, step int) {
		for i := from; i != to; i += step {
			if at := sp.Attached[i]; a.Sprites[at.Index] != nil {
				a.drawSprite(c, a.Sprites[at.Index], ox+int(float64(at.Offset.X)*sxScale), oy+int(float64(at.Offset.Y)*syScale), z, cx, cy, cols)
			}
		}
	}
	behind := max(0, min(sp.AttachBehind, len(sp.Attached)))
	children(behind-1, -1, -1)
	if kind, tint := sp.effect(); kind != effectNone {
		img = effectImage(img, src, kind, tint)
		src = img.Bounds()
	}
	ui.DrawSubImage(c.Ops(), img, src, dst, true)
	children(behind, len(sp.Attached), 1)
}
