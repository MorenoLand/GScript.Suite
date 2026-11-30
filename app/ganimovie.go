package app

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"gioui.org/io/pointer"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/audio"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

// splitMovieTokens splits a comma separated movie state while honouring
// quoted values.
func splitMovieTokens(raw string) []string {
	out := make([]string, 0, strings.Count(raw, ",")+1)
	quoted, start := false, 0
	for i := 0; i < len(raw); i++ {
		if raw[i] == '"' {
			quoted = !quoted
		} else if raw[i] == ',' && !quoted {
			out = append(out, raw[start:i])
			start = i + 1
		}
	}
	return append(out, raw[start:])
}

func movieTokenKey(tok string) string {
	if i := strings.Index(tok, "="); i >= 0 {
		return strings.ToLower(strings.TrimSpace(tok[:i]))
	}
	return strings.ToLower(strings.TrimSpace(tok))
}

func movieTokenValue(tok string) string {
	i := strings.Index(tok, "=")
	if i < 0 {
		return ""
	}
	v := strings.TrimSpace(tok[i+1:])
	if len(v) >= 2 && strings.HasPrefix(v, "\"") && strings.HasSuffix(v, "\"") {
		v = strings.ReplaceAll(v[1:len(v)-1], `""`, `"`)
	}
	return v
}

type movieToken struct{ key, value string }

var (
	movieTokenLock  sync.Mutex
	movieTokenCache = map[string][]movieToken{}
)

// movieTokens parses a movie state once and reuses the result; callers must not modify it.
func movieTokens(raw string) []movieToken {
	movieTokenLock.Lock()
	defer movieTokenLock.Unlock()
	if tokens, ok := movieTokenCache[raw]; ok {
		return tokens
	}
	split := splitMovieTokens(raw)
	tokens := make([]movieToken, len(split))
	for i, tok := range split {
		tokens[i] = movieToken{movieTokenKey(tok), movieTokenValue(tok)}
	}
	if len(movieTokenCache) >= 16384 {
		clear(movieTokenCache)
	}
	movieTokenCache[raw] = tokens
	return tokens
}

func movieGet(raw, key string) string {
	key = strings.ToLower(key)
	for _, tok := range movieTokens(raw) {
		if tok.key == key {
			return tok.value
		}
	}
	return ""
}

func movieQuote(v string) string {
	if strings.ContainsAny(v, `",`) {
		return `"` + strings.ReplaceAll(v, `"`, `""`) + `"`
	}
	return v
}

// movieSet updates or appends a token while preserving the existing order.
func movieSet(raw, key, value string) string {
	key = strings.ToLower(key)
	var toks []string
	for _, tok := range splitMovieTokens(raw) {
		if strings.TrimSpace(tok) == "" {
			continue
		}
		if movieTokenKey(tok) == key {
			continue
		}
		toks = append(toks, strings.TrimSpace(tok))
	}
	if value != "" {
		toks = append(toks, key+"="+movieQuote(value))
	}
	return strings.Join(toks, ",")
}

func movieBool(raw, key string, def bool) bool {
	v := movieGet(raw, key)
	if v == "" {
		return def
	}
	return v == "true"
}

func movieFloat(raw, key string, def float64) float64 {
	v := movieGet(raw, key)
	if v == "" {
		return def
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	if err != nil {
		return def
	}
	return f
}

func movieInt(raw, key string, def int) int {
	return int(movieFloat(raw, key, float64(def)))
}

func (a *App) movieItemByID(an *gani.Animation, id int) *gani.MovieItem {
	if an == nil {
		return nil
	}
	for i := range an.MovieItems {
		if an.MovieItems[i].ID == id {
			return &an.MovieItems[i]
		}
	}
	return nil
}

func (a *App) movieSelectedItem(an *gani.Animation, gv *ganiView) *gani.MovieItem {
	if gv.movieSel < 0 {
		return nil
	}
	it := a.movieItemByID(an, gv.movieSel)
	if it == nil && len(an.MovieItems) > 0 {
		gv.movieSel = an.MovieItems[0].ID
		return &an.MovieItems[0]
	}
	return it
}

func (a *App) movieAddItem(an *gani.Animation, gv *ganiView, kind string) {
	a.ganiSnapshot(an, gv)
	id := 0
	for _, it := range an.MovieItems {
		if it.ID >= id {
			id = it.ID + 1
		}
	}
	name := "Actor" + strconv.Itoa(id)
	if kind == "TEXT" {
		name = "Text" + strconv.Itoa(id)
	}
	st := "name=" + movieQuote(name) + ",dir=2,layer=1,visible=true"
	if kind == "TEXT" {
		st += ",dx=0,dy=-32,text=text,font=Tempus Sans ITC,color=FFFFFF,zoom=1,wordwrap=true,shaded=true"
	} else {
		st += ",dx=-16,dy=-24,ani=idle,chat="
		if kind == "SPRITE" {
			st += ",sprite #=0"
		}
		if kind == "SOUND" {
			st += ",file="
		}
	}
	it := gani.MovieItem{ID: id, Kind: kind, Name: name, Frames: map[int]string{gv.frame: st}}
	an.MovieItems = append(an.MovieItems, it)
	gv.movieSel = id
	gv.movieInputs = map[string]*ui.InputState{}
	an.Movie = true
	if an.FrameCount <= 0 {
		an.FrameCount = 100
	}
	a.markGaniDirty(a.docs[a.active])
}

func (a *App) movieDeleteSelected(an *gani.Animation, gv *ganiView) {
	it := a.movieSelectedItem(an, gv)
	if it == nil {
		return
	}
	a.ganiSnapshot(an, gv)
	id := it.ID
	for i := range an.MovieItems {
		if an.MovieItems[i].ID == id {
			an.MovieItems = append(an.MovieItems[:i], an.MovieItems[i+1:]...)
			break
		}
	}
	gv.movieSel = -1
	a.markGaniDirty(a.docs[a.active])
}

func (a *App) movieKeyNav(an *gani.Animation, gv *ganiView, dir int) {
	it := a.movieSelectedItem(an, gv)
	if it == nil {
		return
	}
	ids := it.MovieFrameIDs()
	if dir < 0 {
		for i := len(ids) - 1; i >= 0; i-- {
			if ids[i] < gv.frame {
				gv.frame = ids[i]
				return
			}
		}
		return
	}
	for _, id := range ids {
		if id > gv.frame {
			gv.frame = id
			return
		}
	}
}

func (a *App) movieAddKey(an *gani.Animation, gv *ganiView) {
	it := a.movieSelectedItem(an, gv)
	if it == nil {
		return
	}
	a.ganiSnapshot(an, gv)
	state, dx, dy := movieState(it, gv.frame)
	pairs := [][2]string{{"visible", strconv.FormatBool(movieOn(state["visible"]))}, {"dx", fmt.Sprintf("%.0f", dx)}, {"dy", fmt.Sprintf("%.0f", dy)}, {"layer", firstNonEmpty(state["layer"], "1")}}
	if strings.EqualFold(it.Kind, "TEXT") {
		pairs = append(pairs, [2]string{"text", state["text"]}, [2]string{"font", state["font"]}, [2]string{"color", firstNonEmpty(state["color"], "FFFFFF")}, [2]string{"zoom", firstNonEmpty(state["zoom"], "1")})
		for _, key := range []string{"bold", "italic", "centered", "rightaligned", "underline", "strikeout", "wordwrap", "shaded"} {
			pairs = append(pairs, [2]string{key, strconv.FormatBool(movieOn(state[key]))})
		}
	} else {
		pairs = append(pairs, [2]string{"ani", state["ani"]}, [2]string{"chat", state["chat"]}, [2]string{"dir", firstNonEmpty(state["dir"], "2")})
	}
	switch strings.ToUpper(it.Kind) {
	case "SPRITE":
		pairs = append(pairs, [2]string{"sprite #", firstNonEmpty(state["sprite #"], "0")})
	case "SOUND":
		pairs = append(pairs, [2]string{"file", state["file"]})
	}
	raw := it.Frames[gv.frame]
	for _, pair := range pairs {
		raw = movieSet(raw, pair[0], pair[1])
	}
	if it.Frames == nil {
		it.Frames = map[int]string{}
	}
	it.Frames[gv.frame] = raw
	a.markGaniDirty(a.docs[a.active])
}

func (a *App) movieDeleteKey(an *gani.Animation, gv *ganiView) {
	it := a.movieSelectedItem(an, gv)
	if it == nil {
		return
	}
	if _, ok := it.Frames[gv.frame]; !ok {
		return
	}
	a.ganiSnapshot(an, gv)
	delete(it.Frames, gv.frame)
	a.markGaniDirty(a.docs[a.active])
}

func (a *App) toggleGaniMovie(an *gani.Animation, gv *ganiView, doc *Doc) {
	if an == nil {
		return
	}
	toMovie := !an.Movie
	msg := "Switching to movie mode will remove all frame sprites. Continue?"
	if !toMovie {
		msg = "Switching to sprite mode will remove all actors. Continue?"
	}
	a.confirmMsg = msg
	a.confirmClear = false
	a.showConfirm = true
	a.confirmYes = func() {
		a.ganiSnapshot(an, gv)
		an.Movie = toMovie
		an.SingleDir = false
		if toMovie {
			an.FrameCount = max(100, len(an.Frames))
			for i := range an.Frames {
				an.Frames[i].Dirs = [4][]gani.Piece{}
			}
			gv.frame = 0
			gv.movieSel = -1
			if in := gv.movieInputs["frames"]; in != nil {
				in.SetText(strconv.Itoa(an.FrameCount))
			}
			if len(an.MovieItems) == 0 {
				an.MovieItems = append(an.MovieItems, gani.MovieItem{
					ID:     0,
					Kind:   "CHAR",
					Name:   "Actor0",
					Frames: map[int]string{0: `name=Actor0,dir=2,layer=1,visible=true,dx=-16,dy=-24,ani=idle`},
				})
				gv.movieSel = 0
			}
		} else {
			an.MovieItems = nil
			gv.movieSel = -1
		}
		a.markGaniDirty(doc)
	}
}

func movieStateRaw(it *gani.MovieItem, frame int) string {
	if it == nil {
		return ""
	}
	if raw, ok := it.Frames[frame]; ok {
		return raw
	}
	prev := -1
	for id := range it.Frames {
		if id <= frame && id > prev {
			prev = id
		}
	}
	if prev >= 0 {
		return it.Frames[prev]
	}
	return ""
}

// movieState interpolates dx and dy between adjacent keys and otherwise uses
// the state of the preceding key.
func movieState(it *gani.MovieItem, frame int) (map[string]string, float64, float64) {
	return movieStateAt(it, float64(frame))
}

// movieStateAt resolves an item at a fractional playback frame.
func movieStateAt(it *gani.MovieItem, frame float64) (map[string]string, float64, float64) {
	state := map[string]string{"visible": "false"}
	prev, next := map[string]int{}, map[string]int{}
	for _, id := range it.MovieFrameIDs() {
		for _, tok := range movieTokens(it.Frames[id]) {
			key := tok.key
			if key == "" {
				continue
			}
			if float64(id) <= frame {
				state[key], prev[key] = tok.value, id
			} else if _, ok := next[key]; !ok {
				next[key] = id
			}
		}
	}
	between := func(key, source string) float64 {
		from, ok := prev[source]
		if !ok {
			return 0
		}
		value := movieFloat(it.Frames[from], key, 0)
		if to, ok := next[source]; ok {
			value += math.Floor((frame - float64(from)) * (movieFloat(it.Frames[to], key, 0) - value) / float64(to-from))
		}
		return value
	}
	dx, dy := between("dx", "dx"), between("dy", "dx")
	if from, ok := prev["zoom"]; ok {
		zoom := movieFloat(it.Frames[from], "zoom", 1)
		if to, ok := next["zoom"]; ok {
			zoom += (movieFloat(it.Frames[to], "zoom", 1) - zoom) * (frame - float64(from)) / float64(to-from)
			state["zoom"] = strconv.FormatFloat(zoom, 'f', -1, 64)
		}
	}
	return state, dx, dy
}

func (a *App) movieAni(name string) *gani.Animation {
	if a.movieGanis == nil {
		a.movieGanis = map[string]*gani.Animation{}
	}
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		key = "idle"
	}
	if !strings.HasSuffix(key, ".gani") {
		key += ".gani"
	}
	if an, ok := a.movieGanis[key]; ok {
		return an
	}
	var an *gani.Animation
	for _, name := range []string{key, strings.TrimPrefix(key, "cn_")} {
		if data, err := assets.ReadWorkspace(name); err == nil && an == nil {
			an, _ = gani.Parse(data)
		}
	}
	if data, err := assets.Read("ganis/" + key); an == nil && err == nil {
		an, _ = gani.Parse(data)
	}
	if an == nil && strings.HasPrefix(key, "cn_") {
		if data, err := assets.Read("ganis/" + strings.TrimPrefix(key, "cn_")); err == nil {
			an, _ = gani.Parse(data)
		}
	}
	a.movieGanis[key] = an
	return an
}

func parseMovieColor(s string) color.NRGBA {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(s, "#"), "0x"))
	if len(s) == 6 {
		var r, g, b int
		if _, err := fmt.Sscanf(s, "%02x%02x%02x", &r, &g, &b); err == nil {
			return color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
		}
	}
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "red":
		return color.NRGBA{R: 255, A: 255}
	case "green":
		return color.NRGBA{G: 128, A: 255}
	case "blue":
		return color.NRGBA{B: 255, A: 255}
	case "yellow":
		return color.NRGBA{R: 255, G: 255, A: 255}
	case "black":
		return color.NRGBA{A: 255}
	case "white", "":
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	}
	return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
}

func movieDragDirection(prevDir, mx, my int) int {
	ax, ay := absInt(mx), absInt(my)
	if ax < 2 && ay < 2 {
		return prevDir
	}
	if ax >= ay+2 {
		if mx < 0 {
			return 1
		}
		return 3
	}
	if ay >= ax+2 {
		if my < 0 {
			return 0
		}
		return 2
	}
	return prevDir
}

// movieDragApply writes the dragged position, facing direction, and walk animation.
func (a *App) movieDragApply(it *gani.MovieItem, gv *ganiView, pos image.Point, zoom float64) {
	dx := math.Floor(0.5 + gv.movieDragBaseX + float64(pos.X-gv.movieDragStart.X)/zoom)
	dy := math.Floor(0.5 + gv.movieDragBaseY + float64(pos.Y-gv.movieDragStart.Y)/zoom)
	state, _, _ := movieState(it, gv.frame)
	dir := 2
	if v, ok := state["dir"]; ok {
		dir, _ = strconv.Atoi(v)
	}
	mx, my := int(dx-gv.movieDragLastX), int(dy-gv.movieDragLastY)
	dir = movieDragDirection(dir, mx, my)
	ani := state["ani"]
	if !a.movieAutoOff && strings.EqualFold(it.Kind, "CHAR") && (absInt(mx) >= 2 || absInt(my) >= 2) {
		ani = "walk"
	}
	if ani == "" {
		ani = "idle"
	}
	raw := movieSet(it.Frames[gv.frame], "dx", fmt.Sprintf("%.0f", dx))
	raw = movieSet(raw, "dy", fmt.Sprintf("%.0f", dy))
	raw = movieSet(raw, "dir", strconv.Itoa(dir))
	raw = movieSet(raw, "ani", ani)
	it.Frames[gv.frame] = raw
	a.ganiRevision++
	gv.movieDragLastX = dx
	gv.movieDragLastY = dy
}

// movieTextSize resolves the movie text font size at the current view zoom.
func movieTextSize(state map[string]string, viewZoom int) unit.Sp {
	tz := 1.0
	if v, ok := state["zoom"]; ok {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 {
			tz = f
		}
	}
	return unit.Sp(max(1, int(20*tz*float64(viewZoom))))
}

// movieFontFamily maps a movie font token to an installed typeface alias.
func movieFontFamily(font, fallback string) string {
	switch font {
	case "", "Tempus Sans ITC", "TempusSansITC":
		return "TempusSansITC"
	case "PressStart2P", "Silkscreen", "chevyray", "chevyrayOeuf":
		return font
	}
	if fallback == "" {
		return "TempusSansITC"
	}
	return fallback
}

// movieSubFrame resolves the sub-gani frame for a movie key, honouring key
// changes, per-frame WAIT durations, loop and continuous playback.
func movieSubFrame(it *gani.MovieItem, sub *gani.Animation, frame int) int {
	if sub == nil || len(sub.Frames) == 0 {
		return 0
	}
	ticks := max(0, frame)
	baseTime := 0
	lastName := ""
	if it != nil {
		for _, id := range it.MovieFrameIDs() {
			if id > frame {
				break
			}
			raw := it.Frames[id]
			hasAni := false
			for _, tok := range movieTokens(raw) {
				if tok.key == "ani" {
					hasAni = true
					break
				}
			}
			if !hasAni {
				continue
			}
			name := movieGet(raw, "ani")
			if name != lastName || !sub.Continuous {
				baseTime = id
			}
			lastName = name
		}
	}
	index, tick := 0, 0
	for time := baseTime; time < ticks; time++ {
		if index >= len(sub.Frames) {
			break
		}
		tick++
		duration := max(1, int(math.Round(float64(sub.Frames[index].Duration)/50)))
		if tick >= duration {
			tick = 0
			index++
			if index >= len(sub.Frames) {
				if sub.Loop {
					index = 0
				} else {
					index = len(sub.Frames) - 1
					break
				}
			}
		}
	}
	return index
}

// drawMovieFallbackActor composes the reference BODY/HEAD/SHADOW sprites when
// the actor's gani cannot be loaded.
func (a *App) drawMovieFallbackActor(render movieRender, an *gani.Animation, state map[string]string, frame, ox, oy, dir, zoom int) {
	walkStep := -1
	if strings.EqualFold(state["ani"], "walk") {
		walkStep = (frame / 2) % 5
	}
	var bodies []int
	if walkStep >= 0 {
		bodies = []int{204 + walkStep*4 + dir, 260 + walkStep*4 + dir, 260 + dir, 200 + dir}
	} else {
		bodies = []int{200 + dir, 260 + dir, 264 + dir}
	}
	if sh := a.movieShadowSprite(an); sh != nil {
		drawMovieStandalone(render, an, sh, ox+4*zoom, oy+34*zoom, dir, zoom)
	}
	if body := a.movieSpriteByType(an, "BODY", dir, bodies); body != nil {
		drawMovieStandalone(render, an, body, ox, oy+16*zoom, dir, zoom)
	}
	if head := a.movieSpriteByType(an, "HEAD", dir, []int{100 + dir}); head != nil {
		drawMovieStandalone(render, an, head, ox, oy, dir, zoom)
	}
}

const movieEmptyDefault = "__movie_empty__"

var movieDefaultKeys = func() map[string]string {
	out := map[string]string{"head": "HEAD", "body": "BODY", "sword": "SWORD", "shield": "SHIELD", "horse": "HORSE"}
	for n := 1; n <= 30; n++ {
		for _, prefix := range []string{"attr", "param"} {
			key := prefix + strconv.Itoa(n)
			out[key] = strings.ToUpper(key)
		}
	}
	return out
}()

func movieDefaultOverrides(state map[string]string) map[string]string {
	if v, ok := state["playerlook"]; ok && v == "true" {
		return nil
	}
	var out map[string]string
	for key, v := range state {
		if name, ok := movieDefaultKeys[key]; ok {
			if v == "" {
				v = movieEmptyDefault
			}
			if out == nil {
				out = map[string]string{}
			}
			out[name] = v
		}
	}
	return out
}

func applyMovieDefaults(sub *gani.Animation, state map[string]string) func() {
	over := movieDefaultOverrides(state)
	if len(over) == 0 {
		return func() {}
	}
	prev := sub.Defaults
	merged := make(map[string]string, len(prev)+len(over))
	for k, v := range prev {
		merged[k] = v
	}
	for k, v := range over {
		merged[k] = v
	}
	sub.Defaults = merged
	return func() { sub.Defaults = prev }
}

func (a *App) movieSpriteByType(an *gani.Animation, typ string, dir int, candidates []int) *gani.Sprite {
	for _, idx := range candidates {
		if sp := an.Sprites[idx]; sp != nil {
			return sp
		}
	}
	name := []string{"up", "left", "down", "right"}[clamp(dir, 0, 3)]
	var first *gani.Sprite
	for _, idx := range an.Order {
		sp := an.Sprites[idx]
		if sp == nil || !strings.EqualFold(sp.Type, typ) {
			continue
		}
		if first == nil {
			first = sp
		}
		if strings.Contains(strings.ToLower(sp.Comment), name) {
			return sp
		}
	}
	return first
}

func (a *App) movieShadowSprite(an *gani.Animation) *gani.Sprite {
	if sp := an.Sprites[0]; sp != nil {
		return sp
	}
	for _, idx := range an.Order {
		sp := an.Sprites[idx]
		if sp != nil && strings.Contains(strings.ToLower(sp.Comment), "shadow") {
			return sp
		}
	}
	return nil
}

type movieRender func(an *gani.Animation, x, y, dir, zoom int)

func drawMovieStandalone(render movieRender, an *gani.Animation, sp *gani.Sprite, x, y, dir, zoom int) {
	if sp == nil || an.ImageFor(sp) == nil {
		return
	}
	dir = clamp(dir, 0, 3)
	tmp := &gani.Animation{Sprites: an.Sprites, Frames: []gani.Frame{{}}}
	tmp.Frames[0].Dirs[dir] = []gani.Piece{{SpriteIndex: sp.Index}}
	render(tmp, x, y, dir, zoom)
}

// movieItemBounds returns the screen-space hit rectangle used by movie item picking.
func (a *App) movieItemBounds(c *ui.Context, an *gani.Animation, it *gani.MovieItem, frame int, r image.Rectangle, zoom int) image.Rectangle {
	state, dx, dy := movieState(it, frame)
	if v, ok := state["visible"]; ok && v == "false" {
		return image.Rectangle{}
	}
	ox := r.Min.X + r.Dx()/2 + int(dx*float64(zoom))
	oy := r.Min.Y + r.Dy()/2 + int(dy*float64(zoom))
	switch strings.ToUpper(it.Kind) {
	case "TEXT":
		text := state["text"]
		if text == "" {
			return image.Rectangle{}
		}
		px := int(movieTextSize(state, zoom))
		size := c.Gtx.Metric.PxToSp(px)
		m := c.Fonts.Measure(c.Gtx, text, size, movieFontFamily(state["font"], c.Metrics.FontName), 1<<20, ui.AlignStart)
		w := max(1, m.X)
		h := max(px, m.Y)
		x0 := ox
		switch {
		case movieBoolFromState(state, "centered", false):
			x0 = ox - w/2
		case movieBoolFromState(state, "rightaligned", false):
			x0 = ox - w
		}
		pad := 1
		if movieBoolFromState(state, "shaded", true) {
			pad = 3
		}
		return image.Rect(x0-pad, oy-h/2-pad, x0+w+pad+2, oy-h/2-pad+h+pad*2+2)
	case "SPRITE":
		idx := 0
		if v, ok := state["sprite #"]; ok {
			idx, _ = strconv.Atoi(v)
		}
		sp := an.Sprites[idx]
		if sp == nil {
			return image.Rectangle{}
		}
		return image.Rect(ox, oy, ox+sp.Width*zoom, oy+sp.Height*zoom)
	}
	name := state["ani"]
	if name == "" {
		name = "idle"
	}
	sub := a.movieAni(name)
	if sub != nil && len(sub.Frames) > 0 {
		dir := 2
		if v, ok := state["dir"]; ok {
			dir, _ = strconv.Atoi(v)
		}
		if bb := gani.FrameBounds(sub, movieSubFrame(it, sub, frame), movieSubDir(sub, dir)); !bb.Empty() {
			return image.Rect(ox+bb.Min.X*zoom, oy+bb.Min.Y*zoom, ox+bb.Max.X*zoom, oy+bb.Max.Y*zoom)
		}
	}
	return image.Rect(ox, oy, ox+32*zoom, oy+48*zoom)
}

func movieSubDir(sub *gani.Animation, dir int) int {
	if sub.SingleDir {
		return 0
	}
	return dir
}

// drawMovieTextItem paints a movie TEXT key with wrapping, alignment,
// shading, underline and strikeout at the given view zoom.
func (a *App) drawMovieTextItem(c *ui.Context, state map[string]string, ox, oy, viewZoom int, scale float64) {
	text := state["text"]
	if text == "" {
		return
	}
	px := max(1, int(float64(movieTextSize(state, viewZoom))*scale))
	size := c.Gtx.Metric.PxToSp(px)
	family := movieFontFamily(state["font"], c.Metrics.FontName)
	centered := movieBoolFromState(state, "centered", false)
	right := movieBoolFromState(state, "rightaligned", false)
	lines := []string{text}
	if movieBoolFromState(state, "wordwrap", true) {
		lines = c.Fonts.Wrap(c.Gtx, text, size, family, max(1, int(240*float64(viewZoom)*scale)))
	}
	lineH := int(float64(px) * 1.15)
	firstY := oy - (len(lines)-1)*lineH/2
	col := parseMovieColor(state["color"])
	shaded := movieBoolFromState(state, "shaded", true)
	underline := movieBoolFromState(state, "underline", false)
	strike := movieBoolFromState(state, "strikeout", false)
	for i, line := range lines {
		if line == "" {
			continue
		}
		m := c.Fonts.Measure(c.Gtx, line, size, family, 1<<20, ui.AlignStart)
		left := ox
		if centered {
			left = ox - m.X/2
		} else if right {
			left = ox - m.X
		}
		top := firstY + i*lineH - m.Y/2
		tr := image.Rect(left, top, left+m.X, top+m.Y)
		if shaded {
			c.TextFont(image.Rect(tr.Min.X+2, tr.Min.Y+2, tr.Max.X+2, tr.Max.Y+2), line, size, family, color.NRGBA{R: 20, G: 40, B: 200, A: 255}, ui.AlignStart)
		}
		c.TextFont(tr, line, size, family, col, ui.AlignStart)
		if underline {
			uy := firstY + i*lineH + int(float64(px)*0.55)
			ui.Fill(c.Ops(), image.Rect(left, uy, left+max(1, m.X), uy+1), col)
		}
		if strike {
			ui.Fill(c.Ops(), image.Rect(left, firstY+i*lineH, left+max(1, m.X), firstY+i*lineH+1), col)
		}
	}
}

func (a *App) renderMovie(c *ui.Context, r image.Rectangle, an *gani.Animation, gv *ganiView) {
	view := r.Add(image.Pt(gv.panX, gv.panY))
	cx, cy := view.Min.X+view.Dx()/2, view.Min.Y+view.Dy()/2
	ui.MarkRect("ganiMovieCanvas", r)
	defer clip.Rect(r).Push(c.Ops()).Pop()
	zoom := gv.zoom
	type movieDraw struct {
		it    *gani.MovieItem
		layer int
	}
	drawItems := make([]movieDraw, 0, len(an.MovieItems))
	for i := range an.MovieItems {
		it := &an.MovieItems[i]
		state, _, _ := movieState(it, gv.frame)
		if v, ok := state["visible"]; ok && v == "false" && !strings.EqualFold(it.Kind, "SOUND") {
			continue
		}
		item := movieDraw{it: it}
		if v, ok := state["layer"]; ok {
			item.layer, _ = strconv.Atoi(v)
		}
		drawItems = append(drawItems, item)
	}
	sort.SliceStable(drawItems, func(i, j int) bool {
		if drawItems[i].layer != drawItems[j].layer {
			return drawItems[i].layer < drawItems[j].layer
		}
		return drawItems[i].it.ID < drawItems[j].it.ID
	})
	at := float64(gv.frame)
	if gv.playing {
		at = gv.movieTime
	}
	var chats []func()
	defer func() {
		scaled := pushGaniZoom(c.Ops(), image.Pt(cx, cy), zoom)
		for _, chat := range chats {
			chat()
		}
		scaled.Pop()
	}()
	for _, di := range drawItems {
		it := di.it
		state, dx, dy := movieStateAt(it, at)
		if v, ok := state["visible"]; ok && v == "false" && !strings.EqualFold(it.Kind, "SOUND") {
			continue
		}
		scaled := pushGaniZoom(c.Ops(), image.Pt(cx, cy), zoom)
		if chat := state["chat"]; chat != "" && strings.EqualFold(firstNonEmpty(it.Kind, "CHAR"), "CHAR") {
			x, y := cx+int(dx)+24, cy+int(dy)-3
			chats = append(chats, func() { drawMovieLabel(c, chat, x, y, 1, true) })
			delete(state, "chat")
		}
		a.drawMovieItem(c, an, gv, it, state, gv.frame, cx+int(dx), cy+int(dy), 1)
		scaled.Pop()
		if it.ID == gv.movieSel {
			if bb := ganiScaleRect(a.movieItemBounds(c, an, it, gv.frame, view, 1), image.Pt(cx, cy), zoom); !bb.Empty() {
				dashedBox(c.Ops(), bb, color.NRGBA{R: 0x00, G: 0xff, B: 0x00, A: 200})
			}
		}
	}
	info, reg := a.area("ganiMovieCanvas").Update(c.Gtx, r, pointer.CursorDefault)
	reg()
	if info.Scroll.Y != 0 {
		gv.zoomStep(sign(info.Scroll.Y), info.Position.Sub(image.Pt(r.Dx()/2, r.Dy()/2)))
	}
	if info.PanStarted || info.Started && info.Ctrl {
		gv.panning = true
		gv.panStart = info.Position
		gv.panBaseX, gv.panBaseY = gv.panX, gv.panY
	}
	if gv.panning && (info.Panning || info.Dragging) {
		gv.panX = gv.panBaseX + info.Position.X - gv.panStart.X
		gv.panY = gv.panBaseY + info.Position.Y - gv.panStart.Y
	}
	if info.PanReleased || info.Released {
		gv.panning = false
	}
	if info.Started && !info.Ctrl {
		pos := info.Position.Add(r.Min)
		type moviePick struct {
			it        *gani.MovieItem
			layer, id int
		}
		picks := make([]moviePick, 0, len(an.MovieItems))
		for i := range an.MovieItems {
			it := &an.MovieItems[i]
			state, _, _ := movieState(it, gv.frame)
			layer := 0
			if v, ok := state["layer"]; ok {
				layer, _ = strconv.Atoi(v)
			}
			picks = append(picks, moviePick{it: it, layer: layer, id: it.ID})
		}
		sort.SliceStable(picks, func(i, j int) bool {
			if picks[i].layer != picks[j].layer {
				return picks[i].layer > picks[j].layer
			}
			return picks[i].id > picks[j].id
		})
		var best *gani.MovieItem
		for _, p := range picks {
			if bb := ganiScaleRect(a.movieItemBounds(c, an, p.it, gv.frame, view, 1), image.Pt(cx, cy), zoom); !bb.Empty() && pos.In(bb) {
				best = p.it
				break
			}
		}
		if best != nil {
			gv.movieSel = best.ID
			_, dx, dy := movieState(best, gv.frame)
			gv.movieDragID = best.ID
			gv.movieDragBaseX = dx
			gv.movieDragBaseY = dy
			gv.movieDragLastX = dx
			gv.movieDragLastY = dy
			gv.movieDragStart = pos
			gv.movieDrag = true
			gv.movieDragSnapped = false
		} else {
			gv.movieSel = -1
		}
	}
	if info.Dragging && gv.movieDrag && gv.movieDragID >= 0 {
		if it := a.movieItemByID(an, gv.movieDragID); it != nil {
			if !gv.movieDragSnapped {
				a.ganiSnapshot(an, gv)
				if n := len(gv.undoDesc); n > 0 {
					gv.undoDesc[n-1] = "Move Movie Item"
				}
				gv.movieDragSnapped = true
			}
			a.movieDragApply(it, gv, info.Position.Add(r.Min), zoom)
			a.markGaniDirty(a.docs[a.active])
		}
	}
	if info.Released {
		gv.movieDrag = false
		gv.movieDragID = -1
	}
}

// drawMovieItem paints one movie item; a nil view draws it without name labels or sounds.
func (a *App) drawMovieItem(c *ui.Context, an *gani.Animation, gv *ganiView, it *gani.MovieItem, state map[string]string, current, ox, oy, zoom int) {
	switch strings.ToUpper(it.Kind) {
	case "TEXT":
		a.drawMovieTextItem(c, state, ox, oy, zoom, 1)
	case "SPRITE":
		idx, _ := strconv.Atoi(state["sprite #"])
		sp := an.Sprites[idx]
		if sp == nil || an.ImageFor(sp) == nil {
			return
		}
		ui.DrawSubImage(c.Ops(), an.ImageFor(sp), image.Rect(sp.Left, sp.Top, sp.Left+sp.Width, sp.Top+sp.Height), image.Rect(ox, oy, ox+sp.Width*zoom, oy+sp.Height*zoom), true)
	case "SOUND":
		if gv != nil && gv.playing {
			if file := movieSoundAt(it, state, current); file != "" {
				key := fmt.Sprintf("%d:%d:%s", it.ID, current, file)
				if gv.movieSfx == nil {
					gv.movieSfx = map[string]bool{}
				}
				if !gv.movieSfx[key] {
					gv.movieSfx[key] = true
					audio.Play(file)
				}
			}
		}
	default:
		name := firstNonEmpty(state["ani"], "idle")
		dir := 2
		if v, ok := state["dir"]; ok {
			dir, _ = strconv.Atoi(v)
		}
		dir = clamp(dir, 0, 3)
		sub := a.movieAni(name)
		if sub == nil {
			a.drawMovieFallbackActor(func(t *gani.Animation, x, y, dir, zoom int) { gani.RenderAt(c, x, y, t, 0, dir, float64(zoom), nil) }, an, state, current, ox, oy, dir, zoom)
		} else {
			frame := movieSubFrame(it, sub, current)
			if gv != nil && gv.playing {
				a.playMovieSubSounds(sub, name, frame, it.ID, gv)
			}
			restore := applyMovieDefaults(sub, state)
			gani.RenderAt(c, ox, oy, sub, frame, movieSubDir(sub, dir), float64(zoom), map[string]bool{"ATTR1": true, "ATTR2": true, "ATTR3": true, "HORSE": true})
			restore()
		}
		if label := firstNonEmpty(state["name"], it.Name); label != "" && gv != nil && movieNamedAni.MatchString(strings.ToLower(name)) {
			drawMovieLabel(c, label, ox+24*zoom, oy+58*zoom, zoom, false)
		}
		if chat := state["chat"]; chat != "" {
			drawMovieLabel(c, chat, ox+24*zoom, oy-3*zoom, zoom, true)
		}
	}
}

func drawMovieLabel(c *ui.Context, label string, x, y, zoom int, above bool) {
	size := c.Gtx.Metric.PxToSp(20 * zoom)
	m := c.Fonts.Measure(c.Gtx, label, size, "TempusSansITC", 1<<20, ui.AlignCenter)
	left, top := x-m.X/2, y-m.Y/2
	if above {
		top = y - m.Y
	}
	c.TextFont(image.Rect(left+2, top+2, left+m.X+2, top+m.Y+2), label, size, "TempusSansITC", color.NRGBA{R: 20, G: 40, B: 200, A: 255}, ui.AlignCenter)
	for bold := range 2 {
		c.TextFont(image.Rect(left+bold, top, left+bold+m.X, top+m.Y), label, size, "TempusSansITC", color.NRGBA{R: 255, G: 255, B: 255, A: 255}, ui.AlignCenter)
	}
}

var movieNamedAni = regexp.MustCompile(`^(cn_|idle|walk|walkslow|sit|sleep|carry|carrystill|dead|corpse|sword|grab|read|gnome|knight|vamp|death|graal|warp|burning)`)

func movieSoundAt(it *gani.MovieItem, state map[string]string, frame int) string {
	ids := it.MovieFrameIDs()
	if len(ids) == 0 || frame != ids[0] {
		return ""
	}
	return strings.TrimSpace(state["file"])
}

func movieSubSoundFiles(sub *gani.Animation, frame int) []string {
	if sub == nil || frame < 0 || frame >= len(sub.Frames) {
		return nil
	}
	var out []string
	for _, snd := range sub.Frames[frame].Sounds {
		tag := max(1, snd.Tag)
		if tag > 1 && frame%tag != 0 {
			continue
		}
		if snd.FileName != "" {
			out = append(out, snd.FileName)
		}
	}
	return out
}

func (a *App) playMovieSubSounds(sub *gani.Animation, aniName string, frame, itemID int, gv *ganiView) {
	for i, file := range movieSubSoundFiles(sub, frame) {
		key := fmt.Sprintf("%d:%s:%d:%d:%s", itemID, aniName, frame, i, file)
		if gv.movieSfx == nil {
			gv.movieSfx = map[string]bool{}
		}
		if gv.movieSfx[key] {
			continue
		}
		gv.movieSfx[key] = true
		audio.Play(file)
	}
}

func movieBoolFromState(state map[string]string, key string, def bool) bool {
	if v, ok := state[key]; ok {
		return v == "true"
	}
	return def
}

func firstNonEmpty(v, def string) string {
	if v != "" {
		return v
	}
	return def
}

func (a *App) ganiMovieInput(gv *ganiView, id string) *ui.InputState {
	if gv.movieInputs == nil {
		gv.movieInputs = map[string]*ui.InputState{}
	}
	if gv.movieInputs[id] == nil {
		gv.movieInputs[id] = &ui.InputState{}
	}
	return gv.movieInputs[id]
}

func (a *App) ganiMoviePrompt(an *gani.Animation, gv *ganiView, doc *Doc) {
	a.toggleGaniMovie(an, gv, doc)
}

// movieEndsEarlier reports whether an empty chat or text value has an earlier key to end, so it must be saved.
func movieEndsEarlier(it *gani.MovieItem, frame int, key string) bool {
	if key != "chat" && key != "text" {
		return false
	}
	last := ""
	for _, id := range it.MovieFrameIDs() {
		if id >= frame {
			continue
		}
		for _, tok := range splitMovieTokens(it.Frames[id]) {
			if movieTokenKey(tok) == key {
				last = movieTokenValue(tok)
			}
		}
	}
	return last != ""
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
