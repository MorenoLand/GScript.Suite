package level

import (
	"image"
	"image/color"
	"regexp"
	"strconv"
	"strings"

	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

// Sprite indexes in images/opps-array.png; the baddy types come first.
const (
	baddyTypes        = 10
	OpponentCharacter = baddyTypes
)

var (
	opponentSheet image.Image
	opponentRects []image.Rectangle
)

// Opponent returns the sheet and rectangle of one sprite in the opponent array.
func Opponent(index int) (image.Image, image.Rectangle, bool) {
	img, err := assets.Image("images/opps-array.png")
	if err != nil {
		return nil, image.Rectangle{}, false
	}
	if img != opponentSheet {
		opponentSheet, opponentRects = img, bitmapArray(img)
	}
	if index < 0 || index >= len(opponentRects) {
		return nil, image.Rectangle{}, false
	}
	return img, opponentRects[index], true
}

// Baddy returns the sprite of a baddy type, clamping the type to the known range.
func Baddy(kind int) (image.Image, image.Rectangle, bool) {
	return Opponent(min(max(kind, 0), baddyTypes-1))
}

// bitmapArray cuts a sheet whose sprites are separated by the color of its first pixel.
func bitmapArray(source image.Image) (rects []image.Rectangle) {
	b := source.Bounds()
	if b.Empty() {
		return nil
	}
	kr, kg, kb, ka := source.At(b.Min.X, b.Min.Y).RGBA()
	key := func(x, y int) bool {
		r, g, bl, a := source.At(x, y).RGBA()
		return r == kr && g == kg && bl == kb && a == ka
	}
	for y := b.Min.Y; y < b.Max.Y; {
		if key(b.Min.X, y) {
			y++
			continue
		}
		for x := b.Min.X; x < b.Max.X; {
			if key(x, y) {
				x++
				continue
			}
			right, bottom := x, y
			for right < b.Max.X && !key(right, y) {
				right++
			}
			for bottom < b.Max.Y && !key(x, bottom) {
				bottom++
			}
			rects = append(rects, image.Rect(x, y, right, bottom))
			x = right
		}
		for y < b.Max.Y && !key(b.Min.X, y) {
			y++
		}
	}
	return rects
}

var (
	reShowCharacter = regexp.MustCompile(`(?i)showcharacter\s*(\(\s*\)|;)`)
	reDrawLayer     = regexp.MustCompile(`(?i)\bdraw(under|over)player\b`)
	reScriptComment = regexp.MustCompile(`(?s)//[^\n]*|/\*.*?\*/`)
	reCharAni       = regexp.MustCompile(`(?i)(?:setcharani\s*(?:\(\s*["']([^"']+)["']|([a-z0-9_\-.]+))|this\.ani\s*=\s*["']([^"']+)["'])`)
	reCharString    = regexp.MustCompile(`(?i)this\.(head|headimg|body|bodyimg|shield|shieldimg|swordimg|nick|nickname|chat)\s*=\s*["']([^"']*)["']`)
	reCharProp      = regexp.MustCompile(`(?i)setcharprop\s+(#\w+)\s*,\s*([^;]+);`)
	reCharDir       = regexp.MustCompile(`(?i)this\.dir\s*=\s*(\d+)`)
	reCharColor     = regexp.MustCompile(`(?i)this\.colors\[(\d)\]\s*=\s*["']([^"']+)["']`)
	reImgPart       = regexp.MustCompile(`(?i)\bset(?:img|gif)part\b\s*\(?\s*["']?([^"',;()\r\n]+?)["']?\s*,\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)`)
	characterAnis   = map[string]*gani.Animation{}
	opaqueCache     = map[image.Image]image.Rectangle{}
	characterCodes  = map[string]bool{}
	characters      = map[string]character{}
	imageParts      = map[string][]string{}
	depthScripts    = map[string]depthScript{}
)

// Memo returns the cached result of parsing a script.
func Memo[V any](cache map[string]V, code string, parse func(string) V) V {
	v, ok := cache[code]
	if !ok {
		if len(cache) >= 65536 {
			clear(cache)
		}
		v = parse(code)
		cache[code] = v
	}
	return v
}

var characterColors = map[string][3]uint8{
	"white": {255, 255, 255}, "yellow": {255, 255, 0}, "orange": {255, 173, 107}, "pink": {255, 192, 203}, "red": {255, 0, 0},
	"darkred": {139, 0, 0}, "lightgreen": {144, 238, 144}, "green": {0, 128, 0}, "darkgreen": {0, 100, 0}, "lightblue": {173, 216, 230},
	"blue": {0, 0, 255}, "darkblue": {0, 0, 139}, "brown": {139, 69, 19}, "cynober": {255, 215, 0}, "purple": {128, 0, 128},
	"darkpurple": {64, 0, 64}, "lightgray": {211, 211, 211}, "gray": {128, 128, 128}, "black": {0, 0, 0},
}

type character struct {
	ani        *gani.Animation
	dir        int
	colors     *[5]color.NRGBA
	skip       map[string]bool
	nick, chat string
}

// IsCharacter reports whether an NPC script draws itself as a character.
func IsCharacter(code string) bool {
	return Memo(characterCodes, code, reShowCharacter.MatchString)
}

func characterAnimation(name string) *gani.Animation {
	if !strings.HasSuffix(strings.ToLower(name), ".gani") {
		name += ".gani"
	}
	if an, ok := characterAnis[name]; ok {
		return an
	}
	var an *gani.Animation
	if data, err := assets.Read("ganis/" + name); err == nil {
		an, _ = gani.Parse(data)
	}
	if an == nil && name != "idle.gani" {
		an = characterAnimation("idle")
	}
	characterAnis[name] = an
	return an
}

func parseCharacter(code string) character { return Memo(characters, code, readCharacter) }

func readCharacter(code string) (ch character) {
	code = reScriptComment.ReplaceAllString(code, "")
	name, defs := "idle", map[string]string{}
	if m := reCharAni.FindStringSubmatch(code); m != nil {
		if g := strings.TrimSpace(m[1] + m[2] + m[3]); g != "" && g != "null" {
			name = g
		}
	}
	slots := map[string]string{"head": "HEAD", "headimg": "HEAD", "body": "BODY", "bodyimg": "BODY", "shield": "SHIELD", "shieldimg": "SHIELD", "swordimg": "SWORD", "#1": "SWORD", "#2": "SHIELD", "#3": "HEAD", "#8": "BODY"}
	for _, m := range reCharString.FindAllStringSubmatch(code, -1) {
		switch k := strings.ToLower(m[1]); k {
		case "nick", "nickname":
			ch.nick = m[2]
		case "chat":
			ch.chat = m[2]
		default:
			defs[slots[k]] = m[2]
		}
	}
	for _, m := range reCharProp.FindAllStringSubmatch(code, -1) {
		value := strings.Trim(strings.TrimSpace(m[2]), `"'`)
		if prop := strings.ToLower(m[1]); prop == "#m" {
			name = value
		} else if slot := slots[prop]; slot != "" {
			defs[slot] = value
		}
	}
	ch.dir = 2
	if m := reCharDir.FindStringSubmatch(code); m != nil {
		ch.dir, _ = strconv.Atoi(m[1])
		ch.dir = min(max(ch.dir, 0), 3)
	}
	for _, m := range reCharColor.FindAllStringSubmatch(code, -1) {
		slot, _ := strconv.Atoi(m[1])
		if rgb, ok := characterColors[strings.ToLower(m[2])]; ok && slot < 5 {
			if ch.colors == nil {
				ch.colors = &[5]color.NRGBA{}
			}
			ch.colors[slot] = color.NRGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}
		}
	}
	base := characterAnimation(name)
	if base == nil {
		return ch
	}
	if base.SingleDir {
		ch.dir = 0
	}
	local := *base
	local.Defaults = map[string]string{}
	for k, v := range base.Defaults {
		local.Defaults[k] = v
	}
	if local.Defaults["HEAD"] == "" {
		local.Defaults["HEAD"] = "head0.png"
	}
	ch.skip = map[string]bool{"ATTR1": true, "ATTR2": base.Defaults["ATTR2"] == "", "ATTR3": base.Defaults["ATTR3"] == ""}
	for k, v := range defs {
		local.Defaults[k] = v
		low := strings.ToLower(v)
		ch.skip[k] = low == "no-shield.png" || low == "no-head.png" || low == "no-body.png"
	}
	ch.ani = &local
	return ch
}

func (ch character) bounds() image.Rectangle {
	var out, other image.Rectangle
	if ch.ani != nil && len(ch.ani.Frames) > 0 {
		for _, p := range ch.ani.Frames[0].Dirs[min(ch.dir, 3)] {
			sp := ch.ani.ResolvePiece(p)
			if sp == nil || ch.skip[sp.Type] || sp.Type == "SPRITES" {
				continue
			}
			if r := image.Rect(p.XOffset, p.YOffset, p.XOffset+sp.Width, p.YOffset+sp.Height); sp.Type == "BODY" || sp.Type == "HEAD" || sp.Type == "SHIELD" {
				out = out.Union(r)
			} else {
				other = other.Union(r)
			}
		}
	}
	if out.Empty() {
		out = other
	}
	if out.Empty() {
		return image.Rect(0, 0, 32, 48)
	}
	return out
}

// npcImage returns an NPC's image and the source rectangle it shows.
func npcImage(o levelfmt.Object) (image.Image, string, image.Rectangle) {
	name, part := o.Image, Memo(imageParts, o.Code, readImagePart)
	if part != nil {
		name = part[1]
	}
	if name == "" || name == "-" {
		return nil, "", image.Rectangle{}
	}
	for _, path := range []string{name, "images/" + name} {
		img, err := assets.Image(path)
		if err != nil || img == nil {
			continue
		}
		src := img.Bounds()
		if part != nil {
			v := [4]int{}
			for i := range v {
				v[i], _ = strconv.Atoi(part[i+2])
			}
			src = image.Rect(v[0], v[1], v[0]+v[2], v[1]+v[3]).Add(src.Min)
		}
		return img, path, src
	}
	return nil, "", image.Rectangle{}
}

func opaqueBounds(img image.Image) image.Rectangle {
	if r, ok := opaqueCache[img]; ok {
		return r
	}
	b, out := img.Bounds(), image.Rectangle{}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, alpha := img.At(x, y).RGBA(); alpha > 0 {
				out = out.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if len(opaqueCache) > 512 {
		opaqueCache = map[image.Image]image.Rectangle{}
	}
	opaqueCache[img] = out
	return out
}

func tiles(v, fallback int) int {
	if v < 1 {
		return fallback * 16
	}
	return v * 16
}

type depthScript struct {
	layer     int
	character bool
}

func readDepthScript(code string) depthScript {
	code = reScriptComment.ReplaceAllString(code, "")
	script := depthScript{character: reShowCharacter.MatchString(code)}
	if m := reDrawLayer.FindStringSubmatch(code); m != nil {
		script.layer = map[string]int{"under": -1, "over": 1}[strings.ToLower(m[1])]
	}
	return script
}

// objectDepth is the key play mode draws NPCs and baddies by: the draw layer first, then the bottom edge in level pixels.
func objectDepth(o levelfmt.Object) float64 {
	height, layer := 0, 0
	if o.Type == levelfmt.ObjBaddy {
		height = 48
	} else {
		script := Memo(depthScripts, o.Code, readDepthScript)
		if img, _, src := npcImage(o); img != nil {
			height = src.Dy()
		} else if script.character {
			height = 48
		}
		layer = script.layer
	}
	return float64(layer)*100000*16 + o.Y*16 + float64(height)
}

// ObjectBounds is an object's visible area in level pixels relative to its position.
func ObjectBounds(o levelfmt.Object) image.Rectangle {
	switch o.Type {
	case levelfmt.ObjLink:
		return image.Rect(0, 0, tiles(o.Width, 2), tiles(o.Height, 2))
	case levelfmt.ObjSign:
		return image.Rect(0, 0, 32, 16)
	case levelfmt.ObjBaddy:
		if _, src, ok := Baddy(o.BaddyType); ok {
			return src.Sub(src.Min)
		}
	case levelfmt.ObjNPC:
		if img, _, src := npcImage(o); img != nil {
			if tight := opaqueBounds(img).Intersect(src); !tight.Empty() {
				return tight.Sub(src.Min)
			}
			return src.Sub(src.Min)
		}
		if IsCharacter(o.Code) {
			return parseCharacter(o.Code).bounds()
		}
		return image.Rect(0, 0, 48, 48)
	}
	return image.Rect(0, 0, 32, 32)
}

// DrawObject paints one level object with its position anchored at the screen point at.
func DrawObject(c *ui.Context, at image.Point, o levelfmt.Object, z float64, opt RenderOptions) {
	box := func(r image.Rectangle) image.Rectangle { return ScaledRect(r, z).Add(at) }
	area := func(col color.NRGBA) {
		r := box(ObjectBounds(o))
		ui.Fill(c.Ops(), r, color.NRGBA{R: col.R, G: col.G, B: col.B, A: 51})
		ui.Stroke(c.Ops(), r, 2, col)
	}
	switch o.Type {
	case levelfmt.ObjLink:
		if opt.ShowLinks {
			area(color.NRGBA{R: 255, G: 215, A: 255})
		}
	case levelfmt.ObjSign:
		if opt.ShowSigns {
			area(color.NRGBA{R: 255, A: 255})
		}
	case levelfmt.ObjChest:
		if img, err := assets.Image("images/chest.png"); err == nil && !opt.HideChests {
			ui.DrawImage(c.Ops(), img, box(image.Rect(0, 0, 32, 32)), !opt.Smooth)
		}
	case levelfmt.ObjBaddy:
		if img, src, ok := Baddy(o.BaddyType); ok && opt.ShowNPCs {
			ui.DrawSubImage(c.Ops(), img, src, box(src.Sub(src.Min)), !opt.Smooth)
		}
	case levelfmt.ObjNPC:
		if !opt.ShowNPCs {
			return
		}
		if img, path, src := npcImage(o); img != nil {
			if opt.GifAnimations && assets.IsGIF(path) {
				if anim, err := assets.GIF(path); err == nil {
					img = anim.Frames[anim.FrameAt(opt.GifTime*1000)]
				}
			}
			dst := box(src.Sub(src.Min))
			if src == img.Bounds() {
				ui.DrawImage(c.Ops(), img, dst, !opt.Smooth)
			} else {
				ui.DrawSubImage(c.Ops(), img, src, dst, !opt.Smooth)
			}
		} else if IsCharacter(o.Code) && !opt.HideCharacters {
			drawCharacter(c, at, parseCharacter(o.Code), z, opt)
		} else if img, err := assets.Image("images/npc.png"); err == nil && opt.ShowPlaceholders {
			ui.DrawImage(c.Ops(), img, box(image.Rect(0, 0, 48, 48)), !opt.Smooth)
		}
	}
}

func drawCharacter(c *ui.Context, at image.Point, ch character, z float64, opt RenderOptions) {
	if ch.ani == nil {
		return
	}
	if ch.colors != nil {
		gani.RenderAtColored(c, at.X, at.Y, ch.ani, 0, ch.dir, z, ch.skip, ch.colors)
	} else {
		gani.RenderAt(c, at.X, at.Y, ch.ani, 0, ch.dir, z, ch.skip)
	}
	b := ch.bounds()
	center := at.X + Scaled(b.Min.X+b.Max.X, z)/2
	label := func(text string, size, y int) {
		if text == "" {
			return
		}
		px := max(Scaled(size, z), 8)
		r := image.Rect(center-600, y, center+600, y+px*2)
		c.TextFont(r.Add(image.Pt(2, 2)), text, unit.Sp(px), "Tempus Sans ITC", color.NRGBA{R: 20, G: 40, B: 200, A: 255}, ui.AlignCenter)
		c.TextFont(r, text, unit.Sp(px), "Tempus Sans ITC", color.NRGBA{R: 255, G: 255, B: 255, A: 255}, ui.AlignCenter)
	}
	label(ch.chat, opt.ChatSize, at.Y+Scaled(b.Min.Y, z)-16-max(Scaled(opt.ChatSize, z), 8))
	label(ch.nick, opt.NickSize, at.Y+Scaled(b.Max.Y, z)-4)
}
