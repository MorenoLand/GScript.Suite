//go:build !js

package app

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/mcp"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

var mcpMovieKinds = []string{"CHAR", "TEXT", "SPRITE", "SOUND"}

var mcpMovieFlags = []string{"bold", "italic", "centered", "rightaligned", "underline", "strikeout", "wordwrap", "shaded"}

var mcpMovieImages = []string{"head", "body", "sword", "shield", "horse"}

var mcpMovieOrderKeys = append([]string{"visible", "dx", "dy", "layer", "ani", "dir", "playerlook", "chat", "text", "head", "body", "sprite #", "font", "color", "zoom"}, mcpMovieFlags...)

var mcpMovieKindFields = map[string][]string{"CHAR": {"ani", "dir", "chat", "playerlook", "head", "body", "sword", "shield", "horse"}, "TEXT": append([]string{"text", "font", "color", "zoom"}, mcpMovieFlags...), "SPRITE": {"sprite"}, "SOUND": {"file"}}

var mcpMovieColorRe = regexp.MustCompile(`(?i)^(#|0x)?[0-9a-f]{6}$`)

func mcpMovieMap(raw string) map[string]string {
	out := map[string]string{}
	for _, tok := range splitMovieTokens(raw) {
		if key := movieTokenKey(tok); key != "" {
			out[key] = movieTokenValue(tok)
		}
	}
	return out
}

func mcpMovieRaw(item *gani.MovieItem, frame int, key map[string]string) string {
	names := slices.Clone(mcpMovieOrderKeys)
	var extra []string
	for name := range key {
		if !slices.Contains(names, name) && name != "name" {
			extra = append(extra, name)
		}
	}
	slices.Sort(extra)
	var pairs []string
	for _, name := range append(names, extra...) {
		value, ok := key[name]
		if !ok {
			continue
		}
		if value == "" {
			if name != "chat" && name != "text" {
				continue
			}
			last := ""
			for _, id := range item.MovieFrameIDs() {
				if earlier, has := mcpMovieMap(item.Frames[id])[name]; has && id < frame {
					last = earlier
				}
			}
			if last == "" {
				continue
			}
		}
		pairs = append(pairs, name+"="+movieQuote(value))
	}
	return strings.Join(pairs, ",")
}

func mcpRequireMovie(d *Doc) error {
	if !d.Gani.Movie {
		return mcp.Failf("%s is a sprite animation, not a movie. Create a movie with gani_new (movie: true), or switch this one with gani_set_mode.", mcpGaniName(d))
	}
	return nil
}

func mcpMovieItem(d *Doc, an *gani.Animation, ref any) (int, error) {
	text := fmt.Sprint(ref)
	if id, err := strconv.Atoi(text); err == nil {
		if i := slices.IndexFunc(an.MovieItems, func(m gani.MovieItem) bool { return m.ID == id }); i >= 0 {
			return i, nil
		}
	}
	var named []int
	var ids, all []string
	for i, m := range an.MovieItems {
		all = append(all, fmt.Sprintf("%d %s (%s)", m.ID, m.Name, m.Kind))
		if strings.EqualFold(m.Name, text) {
			named, ids = append(named, i), append(ids, strconv.Itoa(m.ID))
		}
	}
	switch {
	case len(named) == 1:
		return named[0], nil
	case len(named) > 1:
		return 0, mcp.Failf("%d items are named %q: use the id (%s).", len(named), text, strings.Join(ids, ", "))
	}
	return 0, mcp.Failf("No movie item %q. Items: %s.", text, mcpDefault(strings.Join(all, ", "), "none"))
}

func mcpDescribeKey(item *gani.MovieItem, frame int) map[string]any {
	out, attrs := map[string]any{"frame": frame}, map[string]string{}
	for name, value := range mcpMovieMap(item.Frames[frame]) {
		number, _ := strconv.ParseFloat(strings.TrimSpace(value), 64)
		switch {
		case name == "name":
		case name == "visible" || name == "playerlook" || slices.Contains(mcpMovieFlags, name):
			out[name] = value == "true" || value == "1"
		case name == "dir" && int(number) >= 0 && int(number) < 4:
			out[name] = mcpDirections[int(number)]
		case name == "dx" || name == "dy" || name == "layer" || name == "dir":
			out[name] = int(number)
		case name == "sprite #":
			out["sprite"] = int(number)
		case name == "zoom":
			out[name] = number
		case slices.Contains([]string{"ani", "chat", "text", "head", "body", "sword", "shield", "horse", "font", "color", "file"}, name):
			out[name] = value
		default:
			attrs[name] = value
		}
	}
	if len(attrs) > 0 {
		out["attrs"] = attrs
	}
	return out
}

func mcpDescribeItem(an *gani.Animation, item *gani.MovieItem, withKeys bool) map[string]any {
	frames := item.MovieFrameIDs()
	out := map[string]any{"id": item.ID, "name": item.Name, "kind": item.Kind, "key_frames": frames}
	if withKeys {
		keys := []map[string]any{}
		for _, frame := range frames {
			keys = append(keys, mcpDescribeKey(item, frame))
		}
		out["keys"] = keys
	}
	if i := slices.IndexFunc(frames, func(f int) bool { return f >= an.FrameCount }); i >= 0 {
		out["keys_beyond_the_end"] = frames[i:]
	}
	return out
}

func mcpItemAt(item *gani.MovieItem, frame int) map[string]any {
	if len(item.Frames) == 0 {
		return nil
	}
	state, dx, dy := movieState(item, frame)
	out := map[string]any{"id": item.ID, "name": item.Name, "kind": item.Kind, "visible": state["visible"] != "false", "dx": int(dx), "dy": int(dy)}
	switch item.Kind {
	case "CHAR":
		dir := 2
		if v, ok := state["dir"]; ok {
			dir, _ = strconv.Atoi(v)
		}
		out["ani"], out["dir"] = mcpDefault(state["ani"], "idle"), mcpDirections[clamp(dir, 0, 3)]
		if state["chat"] != "" {
			out["chat"] = state["chat"]
		}
	case "TEXT":
		out["text"] = state["text"]
	case "SPRITE":
		out["sprite"], _ = strconv.Atoi(state["sprite #"])
	case "SOUND":
		out["file"], out["plays_now"] = state["file"], item.MovieFrameIDs()[0] == frame
	}
	return out
}

func mcpMovieDuration(an *gani.Animation) int {
	if an.Loop {
		return (an.FrameCount + 1) * mcpTickMs
	}
	return an.FrameCount * mcpTickMs
}

// mcpWriteKey merges attributes into an item's key at a frame.
func mcpWriteKey(an *gani.Animation, name string, item *gani.MovieItem, frame int, patch mcp.Args, where string) error {
	own, wrong := mcpMovieKindFields[item.Kind], []string{}
	for key := range patch {
		if !slices.Contains(own, key) && slices.ContainsFunc(mcpMovieKinds, func(k string) bool { return slices.Contains(mcpMovieKindFields[k], key) }) {
			wrong = append(wrong, key)
		}
	}
	if len(wrong) > 0 {
		slices.Sort(wrong)
		verb := "do"
		if len(wrong) == 1 {
			verb = "does"
		}
		return mcp.Failf("%s: %s %s not apply to %s, which is a %s. A %s key takes: visible, dx, dy, layer, %s, attrs.", where, strings.Join(wrong, ", "), verb, item.Name, item.Kind, item.Kind, strings.Join(own, ", "))
	}
	earlier, exists := item.Frames[frame]
	key := mcpMovieMap(earlier)
	_, hadX := key["dx"]
	_, hadY := key["dy"]
	switch {
	case patch.Has("dx") != patch.Has("dy") && !(hadX && hadY):
		return mcp.Failf("%s: give dx and dy together.", where)
	case patch.Has("sprite") && an.Sprites[patch.Int("sprite")] == nil:
		return mcp.Failf("%s: sprite %d is not defined in %s. Define it with gani_set_sprites.", where, patch.Int("sprite"), name)
	case len(patch) == 0 && !exists:
		return mcp.Failf("%s: give at least one attribute for the key; a key that sets nothing is not kept in the file.", where)
	case patch.Has("color") && !mcpMovieColorRe.MatchString(patch.Str("color")):
		return mcp.Failf(`%s: color must be six hex digits such as "FFFFFF", got %q.`, where, patch.Str("color"))
	}
	for _, image := range mcpMovieImages {
		if patch.Has(image) && patch.Str(image) == "" {
			return mcp.Failf("%s: %s cannot be empty. Use playerlook, or leave %s out to keep what an earlier key set.", where, image, image)
		}
	}
	for attr, value := range patch.Obj("attrs") {
		if text := fmt.Sprint(value); text == "" || strings.ContainsAny(text, "\r\n") {
			return mcp.Failf("%s: attrs.%s must be one line of text that is not empty.", where, attr)
		}
	}
	for _, field := range []string{"text", "chat", "ani", "file", "font"} {
		if strings.ContainsAny(patch.Str(field), "\r\n") {
			return mcp.Failf("%s: %s cannot hold a line break.", where, field)
		}
	}
	for field, value := range patch {
		switch field {
		case "attrs":
			for attr, v := range patch.Obj("attrs") {
				key[strings.ToLower(attr)] = fmt.Sprint(v)
			}
		case "dir":
			key["dir"] = strconv.Itoa(max(0, slices.Index(mcpDirections, patch.Str("dir"))))
		case "sprite":
			key["sprite #"] = strconv.Itoa(patch.Int("sprite"))
		case "color":
			key["color"] = strings.ToUpper(patch.Str("color")[len(patch.Str("color"))-6:])
		default:
			if number, ok := value.(float64); ok {
				key[field] = strconv.FormatFloat(number, 'f', -1, 64)
			} else {
				key[field] = fmt.Sprint(value)
			}
		}
	}
	item.Frames[frame] = mcpMovieRaw(item, frame, key)
	return nil
}

func mcpFirstKey(an *gani.Animation, kind string, given mcp.Args, where string) (mcp.Args, error) {
	if kind == "SOUND" && given.Str("file") == "" {
		return nil, mcp.Failf(`%s: a SOUND item needs the file it plays, e.g. key: { file: "sword.wav" }.`, where)
	}
	if kind == "SPRITE" && !given.Has("sprite") {
		first := 0
		if len(an.Order) > 0 {
			first = slices.Min(an.Order)
		}
		return nil, mcp.Failf("%s: a SPRITE item needs the sprite it shows, e.g. key: { sprite: %d } (gani_list_sprites).", where, first)
	}
	key := mcp.Args{"visible": true, "dx": -16.0, "dy": -24.0, "layer": 1.0}
	switch kind {
	case "TEXT":
		key = mcp.Args{"visible": true, "dx": 0.0, "dy": -32.0, "layer": 1.0, "text": "text", "font": "Tempus Sans ITC", "color": "FFFFFF", "zoom": 1.0}
	case "CHAR":
		key["ani"], key["dir"] = "idle", "down"
	}
	for name, value := range given {
		key[name] = value
	}
	return key, nil
}

func (a *App) mcpContext(ops *op.Ops, size image.Point) *ui.Context {
	return &ui.Context{Gtx: layout.Context{Ops: ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size), Now: a.lastFrame}, Th: a.theme, Metrics: a.metrics, Fonts: a.fonts, Invalidate: func() {}}
}

func (a *App) mcpMovieAssets(an *gani.Animation) (images, anis []string) {
	images = mcpMissingImages(an)
	note := func(list *[]string, name string) {
		if !slices.Contains(*list, name) {
			*list = append(*list, name)
		}
	}
	for _, item := range an.MovieItems {
		if item.Kind != "CHAR" {
			continue
		}
		for _, frame := range item.MovieFrameIDs() {
			key := mcpMovieMap(item.Frames[frame])
			name := mcpDefault(key["ani"], "idle")
			if sub := a.movieAni(name); sub == nil {
				note(&anis, name)
			} else {
				for _, missing := range mcpMissingImages(sub) {
					note(&images, missing)
				}
			}
			for _, slot := range mcpMovieImages {
				if file := key[slot]; file != "" && !assets.ImageExists(file) && !assets.ImageExists("images/"+file) {
					note(&images, file)
				}
			}
		}
	}
	return images, anis
}

func (a *App) mcpMovieBounds(an *gani.Animation, frames []int) image.Rectangle {
	var ops op.Ops
	c, union := a.mcpContext(&ops, image.Pt(64, 64)), image.Rectangle{}
	for _, frame := range frames {
		for i := range an.MovieItems {
			item := &an.MovieItems[i]
			if item.Kind == "SOUND" {
				continue
			}
			box := a.movieItemBounds(c, an, item, frame, image.Rectangle{}, 1)
			if box.Empty() {
				continue
			}
			union = union.Union(box)
			if state, dx, dy := movieState(item, frame); item.Kind == "CHAR" && state["chat"] != "" {
				m := c.Fonts.Measure(c.Gtx, state["chat"], unit.Sp(20), "TempusSansITC", 1<<20, ui.AlignCenter)
				x, y := int(dx)+16, int(dy)-3
				union = union.Union(image.Rect(x-m.X/2, y-m.Y, x+m.X/2+3, y+2))
			}
		}
	}
	if union.Empty() {
		return image.Rect(-32, -32, 32, 32)
	}
	return union.Inset(-4)
}

// mcpMovieCell draws one movie frame, mapping the view's top left corner to at.
func (a *App) mcpMovieCell(c *ui.Context, an *gani.Animation, frame int, view image.Rectangle, scale float64, at image.Rectangle, fill color.NRGBA) {
	defer clip.Rect(at).Push(c.Ops()).Pop()
	if fill.A > 0 {
		ui.Fill(c.Ops(), at, fill)
	}
	s := float32(scale)
	defer op.Affine(f32.Affine2D{}.Offset(f32.Pt(float32(-view.Min.X), float32(-view.Min.Y))).Scale(f32.Point{}, f32.Pt(s, s)).Offset(f32.Pt(float32(at.Min.X), float32(at.Min.Y)))).Push(c.Ops()).Pop()
	var order []*gani.MovieItem
	layers := map[*gani.MovieItem]int{}
	for i := range an.MovieItems {
		item := &an.MovieItems[i]
		state, _, _ := movieState(item, frame)
		if state["visible"] != "false" {
			order = append(order, item)
			layers[item], _ = strconv.Atoi(state["layer"])
		}
	}
	slices.SortStableFunc(order, func(x, y *gani.MovieItem) int {
		if layers[x] != layers[y] {
			return layers[x] - layers[y]
		}
		return x.ID - y.ID
	})
	for _, item := range order {
		state, dx, dy := movieState(item, frame)
		a.drawMovieItem(c, an, nil, item, state, frame, int(dx), int(dy), 1)
	}
}

func mcpMovieView(args mcp.Args) (image.Rectangle, bool) {
	view := args.Obj("view")
	if view.Num("width") <= 0 || view.Num("height") <= 0 {
		return image.Rectangle{}, false
	}
	x, y := view.Int("x"), view.Int("y")
	return image.Rect(x, y, x+int(math.Ceil(view.Num("width"))), y+int(math.Ceil(view.Num("height")))), true
}

func (a *App) mcpExportMovie(d *Doc, args mcp.Args, target string, fill color.NRGBA) (any, error) {
	an, from, step := d.Gani, args.Int("from"), args.IntOr("step", 1)
	last := min(args.IntOr("to", an.FrameCount-1), an.FrameCount-1)
	if from > last {
		return nil, mcp.Failf("from (%d) is beyond the last frame to export (%d).", from, last)
	}
	var picked []int
	for frame := from; frame <= last; frame += max(1, step) {
		picked = append(picked, frame)
	}
	if len(picked) > 600 {
		return nil, mcp.Failf("That is %d frames; export at most 600 at a time (use step, or from and to).", len(picked))
	}
	images, anis := a.mcpMovieAssets(an)
	view, given := mcpMovieView(args)
	if !given {
		view = a.mcpMovieBounds(an, picked)
	}
	scale, padding := args.IntOr("scale", 2), args.IntOr("padding", 4)
	size := view.Size().Mul(scale).Add(image.Pt(padding*2, padding*2))
	if size.X > 4000 || size.Y > 4000 {
		return nil, mcp.Failf("A frame of that export would be %dx%d pixels. Lower scale or give a view around the part to export.", size.X, size.Y)
	}
	if float64(len(picked))*float64(size.X)*float64(size.Y)*4 > 400e6 {
		return nil, mcp.Failf("That export is too large to hold in memory: lower scale, export fewer frames (step, from, to) or give a smaller view.")
	}
	window, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		return nil, mcp.Failf("The picture could not be drawn: %v", err)
	}
	defer window.Release()
	frames, delays := make([]peFrame, len(picked)), make([]int, len(picked))
	var ops op.Ops
	for i, frame := range picked {
		ops.Reset()
		shown := image.Rectangle{Min: view.Min.Sub(image.Pt(padding/scale, padding/scale)), Max: view.Max}
		at := image.Rectangle{Min: image.Pt(padding%scale, padding%scale), Max: size}
		c := a.mcpContext(&ops, size)
		if fill.A > 0 {
			ui.Fill(&ops, image.Rectangle{Max: size}, fill)
		}
		a.mcpMovieCell(c, an, frame, shown, float64(scale), at, fill)
		img := image.NewRGBA(image.Rectangle{Max: size})
		if err := window.Frame(&ops); err != nil {
			return nil, mcp.Failf("The picture could not be drawn: %v", err)
		}
		if err := window.Screenshot(img); err != nil {
			return nil, mcp.Failf("The picture could not be drawn: %v", err)
		}
		frames[i], delays[i] = peFrame{rect: img.Bounds(), img: img}, mcpTickMs*max(1, step)
	}
	data, err := encodeGanGIF(frames, delays, args.BoolOr("loop", true))
	if err != nil {
		return nil, mcp.Failf("The GIF could not be made: %s", err.Error())
	}
	if err := mcpWrite(target, data); err != nil {
		return nil, err
	}
	out := map[string]any{"gani": mcpGaniName(d), "path": target, "frames": len(picked), "size": fmt.Sprintf("%dx%d", size.X, size.Y), "bytes": len(data)}
	if len(images) > 0 {
		out["missing_images"] = images
	}
	if len(anis) > 0 {
		out["missing_actor_animations"] = anis
	}
	return out, nil
}

func (a *App) registerMovieTools(r *mcp.Registry) {
	tool := func(name string, movie bool, run func(*Doc, mcp.Args) (any, error)) {
		r.Tool(name, func(args mcp.Args) (any, error) {
			d, err := a.mcpGaniDoc(args)
			if err == nil && movie {
				err = mcpRequireMovie(d)
			}
			if err != nil {
				return nil, err
			}
			return run(d, args)
		})
	}
	tool("gani_set_mode", false, func(d *Doc, args mcp.Args) (any, error) {
		an, toMovie, name := d.Gani, args.Str("mode") == "movie", mcpGaniName(d)
		target := "a sprite animation"
		if toMovie {
			target = "a movie"
		}
		if toMovie == an.Movie {
			return nil, mcp.Failf("%s already is %s.", name, target)
		}
		lost := ""
		if placed := len(slices.DeleteFunc(slices.Clone(an.Frames), func(f gani.Frame) bool { return len(f.Dirs[0])+len(f.Dirs[1])+len(f.Dirs[2])+len(f.Dirs[3]) == 0 })); toMovie && placed > 0 {
			lost = fmt.Sprintf("the sprites placed in %d frame(s)", placed)
		} else if !toMovie && len(an.MovieItems) > 0 {
			lost = fmt.Sprintf("%d movie item(s) with their keyframes", len(an.MovieItems))
		}
		if lost != "" && !args.Bool("confirm") {
			return nil, mcp.Failf("Switching %s to %s removes %s. Pass confirm: true to go ahead (gani_undo brings them back).", name, target, lost)
		}
		description := "Switch to Sprite Mode"
		if toMovie {
			description = "Switch to Movie Mode"
		}
		count := args.IntOr("frames", max(100, len(an.Frames)))
		a.mcpGaniEdit(d, description, func(an *gani.Animation) {
			an.Movie, an.SingleDir, an.Frames, d.GV.movieSel = toMovie, false, nil, -1
			if toMovie {
				an.FrameCount = count
				return
			}
			shadow := 0
			if an.Sprites[0] == nil && len(an.Order) > 0 {
				shadow = an.Order[0]
			}
			frame := gani.Frame{Duration: mcpTickMs}
			for dir := range 4 {
				frame.Dirs[dir] = []gani.Piece{{SpriteIndex: shadow, XOffset: 12, YOffset: 34 + dir%2*2}}
			}
			an.MovieItems, an.Frames, an.FrameCount, d.GV.frame = nil, []gani.Frame{frame}, 0, 0
		})
		out := map[string]any{"changed": a.mcpDescribeGani(d)}
		if lost != "" {
			out["removed"] = lost
		}
		return out, nil
	})
	tool("gani_get_movie", true, func(d *Doc, args mcp.Args) (any, error) {
		an, frame := d.Gani, args.Int("frame")
		if args.Has("frame") && frame >= an.FrameCount {
			return nil, mcp.Failf("%s has frames 0-%d; got %d.", mcpGaniName(d), an.FrameCount-1, frame)
		}
		only := -1
		if args.Has("item") {
			i, err := mcpMovieItem(d, an, args["item"])
			if err != nil {
				return nil, err
			}
			only = i
		}
		items := []map[string]any{}
		for i := range an.MovieItems {
			if only >= 0 && i != only {
				continue
			}
			entry := mcpDescribeItem(an, &an.MovieItems[i], true)
			if args.Has("frame") {
				entry["at_frame"] = mcpItemAt(&an.MovieItems[i], frame)
			}
			items = append(items, entry)
		}
		return map[string]any{"gani": mcpGaniName(d), "frame_count": an.FrameCount, "duration_ms": mcpMovieDuration(an), "loop": an.Loop, "set_back_to": an.NextAni, "items": items}, nil
	})
	tool("gani_set_movie", true, func(d *Doc, args mcp.Args) (any, error) {
		if !args.Has("length") && !args.Has("add") && !args.Has("change") && !args.Has("delete") {
			return nil, mcp.Failf("Nothing to change: give length, add, change or delete.")
		}
		next := d.Gani.Clone()
		end := args.IntOr("length", next.FrameCount)
		validName := func(item mcp.Args) bool {
			return !item.Has("name") || strings.TrimSpace(item.Str("name")) != "" && !strings.ContainsAny(item.Str("name"), "\r\n")
		}
		for i, entry := range args.Objects("add") {
			if entry.Int("frame") >= end {
				return nil, mcp.Failf("add[%d].frame is %d; the movie has frames 0-%d.", i, entry.Int("frame"), end-1)
			}
			if !validName(entry) {
				return nil, mcp.Failf("add[%d].name must be one line of text.", i)
			}
		}
		for i, entry := range args.Objects("change") {
			at, err := mcpMovieItem(d, next, entry["item"])
			if err != nil {
				return nil, err
			}
			item := &next.MovieItems[at]
			if !validName(entry) {
				return nil, mcp.Failf("change[%d].name must be one line of text.", i)
			}
			if kind := entry.Str("kind"); kind != "" && kind != item.Kind {
				if len(item.Frames) > 0 {
					return nil, mcp.Failf("%s has keys made for a %s; delete it and add a %s instead.", item.Name, item.Kind, kind)
				}
				item.Kind = kind
			}
			if entry.Has("name") {
				item.Name = strings.TrimSpace(entry.Str("name"))
			}
		}
		var doomed []int
		for _, ref := range args.List("delete") {
			at, err := mcpMovieItem(d, next, ref)
			if err != nil {
				return nil, err
			}
			doomed = append(doomed, next.MovieItems[at].ID)
		}
		pruned := 0
		if args.Has("length") {
			next.FrameCount = end
			if args.Bool("prune_keys") {
				for i := range next.MovieItems {
					for _, frame := range next.MovieItems[i].MovieFrameIDs() {
						if frame >= end {
							delete(next.MovieItems[i].Frames, frame)
							pruned++
						}
					}
				}
			}
		}
		next.MovieItems = slices.DeleteFunc(next.MovieItems, func(m gani.MovieItem) bool { return slices.Contains(doomed, m.ID) })
		var added []int
		for i, entry := range args.Objects("add") {
			id := 0
			for _, item := range next.MovieItems {
				id = max(id, item.ID+1)
			}
			kind := entry.Str("kind")
			prefix := "Actor"
			if kind == "TEXT" {
				prefix = "Text"
			}
			item := gani.MovieItem{ID: id, Kind: kind, Name: mcpDefault(strings.TrimSpace(entry.Str("name")), prefix+strconv.Itoa(id)), Frames: map[int]string{}}
			key, err := mcpFirstKey(next, kind, entry.Obj("key"), fmt.Sprintf("add[%d]", i))
			if err == nil {
				err = mcpWriteKey(next, mcpGaniName(d), &item, entry.Int("frame"), key, fmt.Sprintf("add[%d].key", i))
			}
			if err != nil {
				return nil, err
			}
			next.MovieItems, added = append(next.MovieItems, item), append(added, id)
		}
		a.mcpGaniEdit(d, "Edit movie", func(an *gani.Animation) { *an = *next })
		d.GV.movieSel = -1
		items := []map[string]any{}
		for i := range d.Gani.MovieItems {
			items = append(items, mcpDescribeItem(d.Gani, &d.Gani.MovieItems[i], false))
		}
		out := map[string]any{"gani": mcpGaniName(d), "frame_count": d.Gani.FrameCount, "duration_ms": mcpMovieDuration(d.Gani), "items": items}
		if len(added) > 0 {
			out["added"] = added
		}
		if len(doomed) > 0 {
			out["deleted"] = len(doomed)
		}
		if pruned > 0 {
			out["keys_pruned"] = pruned
		}
		return out, nil
	})
	tool("gani_set_movie_keys", true, func(d *Doc, args mcp.Args) (any, error) {
		keys, removals := args.Objects("keys"), args.Objects("delete")
		if len(keys) == 0 && len(removals) == 0 {
			return nil, mcp.Failf("Give keys to write, or delete.")
		}
		next, deleted, touched := d.Gani.Clone(), 0, []int{}
		touch := func(i int) {
			if !slices.Contains(touched, i) {
				touched = append(touched, i)
			}
		}
		for _, entry := range removals {
			at, err := mcpMovieItem(d, next, entry["item"])
			if err != nil {
				return nil, err
			}
			for _, v := range entry.List("frames") {
				frame, _ := v.(float64)
				if _, ok := next.MovieItems[at].Frames[int(frame)]; ok {
					delete(next.MovieItems[at].Frames, int(frame))
					deleted++
				}
			}
		}
		for i, entry := range keys {
			frame := entry.Int("frame")
			if frame >= next.FrameCount {
				return nil, mcp.Failf("keys[%d].frame is %d; %s has frames 0-%d (gani_set_movie changes the length).", i, frame, mcpGaniName(d), next.FrameCount-1)
			}
			at, err := mcpMovieItem(d, next, entry["item"])
			if err != nil {
				return nil, err
			}
			patch := mcp.Args{}
			for name, value := range entry {
				if name != "item" && name != "frame" && name != "unset" {
					patch[name] = value
				}
			}
			item := &next.MovieItems[at]
			unset := entry.Strings("unset")
			if len(patch) > 0 || len(unset) == 0 {
				if err := mcpWriteKey(next, mcpGaniName(d), item, frame, patch, fmt.Sprintf("keys[%d]", i)); err != nil {
					return nil, err
				}
			}
			if raw, ok := item.Frames[frame]; ok && len(unset) > 0 {
				key := mcpMovieMap(raw)
				for _, name := range unset {
					switch name = strings.ToLower(name); name {
					case "dx", "dy":
						delete(key, "dx")
						delete(key, "dy")
					case "sprite":
						delete(key, "sprite #")
					default:
						delete(key, name)
					}
				}
				if item.Frames[frame] = mcpMovieRaw(item, frame, key); item.Frames[frame] == "" {
					delete(item.Frames, frame)
				}
			}
			touch(at)
		}
		for _, entry := range removals {
			if at, err := mcpMovieItem(d, next, entry["item"]); err == nil {
				touch(at)
			}
		}
		a.mcpGaniEdit(d, "Set movie keys", func(an *gani.Animation) { *an = *next })
		items, hidden := []map[string]any{}, []string{}
		for _, i := range touched {
			item := &d.Gani.MovieItems[i]
			items = append(items, mcpDescribeItem(d.Gani, item, false))
			if item.Kind != "SOUND" && len(item.Frames) > 0 && !slices.ContainsFunc(item.MovieFrameIDs(), func(f int) bool { return mcpMovieMap(item.Frames[f])["visible"] == "true" }) {
				hidden = append(hidden, item.Name)
			}
		}
		out := map[string]any{"gani": mcpGaniName(d), "written": len(keys), "items": items}
		if deleted > 0 {
			out["deleted"] = deleted
		}
		if len(hidden) > 0 {
			out["warning"] = strings.Join(hidden, ", ") + " never becomes visible: one of its keys has to set visible: true."
		}
		return out, nil
	})
	tool("gani_render_movie", true, func(d *Doc, args mcp.Args) (any, error) {
		an, count := d.Gani, args.IntOr("count", 8)
		var picked []int
		for _, v := range args.List("frames") {
			n, _ := v.(float64)
			picked = append(picked, int(n))
		}
		switch {
		case len(picked) > 0:
			if i := slices.IndexFunc(picked, func(f int) bool { return f >= an.FrameCount }); i >= 0 {
				return nil, mcp.Failf("%s has frames 0-%d; got %d.", mcpGaniName(d), an.FrameCount-1, picked[i])
			}
		case args.Has("from") || args.Has("step"):
			first := args.Int("from")
			if first >= an.FrameCount {
				return nil, mcp.Failf("%s has frames 0-%d; got %d.", mcpGaniName(d), an.FrameCount-1, first)
			}
			for i := 0; i < count && first+i*args.IntOr("step", 1) < an.FrameCount; i++ {
				picked = append(picked, first+i*args.IntOr("step", 1))
			}
		default:
			shown := min(count, an.FrameCount)
			for i := range shown {
				picked = append(picked, int(math.Round(float64(i*(an.FrameCount-1))/float64(max(1, shown-1)))))
			}
		}
		if len(picked) > 48 {
			return nil, mcp.Failf("That is %d frames; at most 48 fit in one picture.", len(picked))
		}
		fill, err := mcpBackground(mcpDefault(args.Str("background"), "#3c8c3c"))
		if err != nil {
			return nil, err
		}
		images, anis := a.mcpMovieAssets(an)
		view, given := mcpMovieView(args)
		if !given {
			view = a.mcpMovieBounds(an, picked)
		}
		columns := min(len(picked), 8)
		rows := (len(picked) + columns - 1) / columns
		scale := args.NumOr("scale", max(0.25, min(4, math.Floor(min(1600/float64(columns*view.Dx()), 1200/float64(rows*view.Dy()))*4)/4)))
		const header, gap = 16, 4
		cell := image.Pt(max(1, int(math.Round(float64(view.Dx())*scale))), max(1, int(math.Round(float64(view.Dy())*scale))))
		if columns*cell.X > 8000 || rows*cell.Y > 8000 {
			return nil, mcp.Failf("That picture would be %dx%d pixels: the items are %dx%d pixels apart. Draw fewer frames, lower scale, or give a view around the part to look at.", columns*cell.X, rows*cell.Y, view.Dx(), view.Dy())
		}
		size := image.Pt(columns*(cell.X+gap)+gap, rows*(cell.Y+header+gap)+gap)
		sheet, err := a.mcpPaint(size, func(c *ui.Context) {
			ui.Fill(c.Ops(), image.Rectangle{Max: size}, mcpSheetBack)
			for i, frame := range picked {
				x, y := gap+i%columns*(cell.X+gap), gap+i/columns*(cell.Y+header+gap)
				c.Text(image.Rect(x+2, y+1, x+cell.X, y+header), fmt.Sprintf("#%d  %d ms", frame, frame*mcpTickMs), unit.Sp(11), color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 255}, ui.AlignStart)
				a.mcpMovieCell(c, an, frame, view, scale, image.Rectangle{Max: cell}.Add(image.Pt(x, y+header)), fill)
			}
		})
		if err != nil {
			return nil, err
		}
		var shows []map[string]any
		for _, frame := range picked {
			list := []map[string]any{}
			for i := range an.MovieItems {
				if state := mcpItemAt(&an.MovieItems[i], frame); state != nil && (state["visible"] == true || state["plays_now"] == true) {
					list = append(list, state)
				}
			}
			shows = append(shows, map[string]any{"frame": frame, "shows": list})
		}
		meta := map[string]any{"gani": mcpGaniName(d), "frame_count": an.FrameCount, "duration_ms": mcpMovieDuration(an), "scale": scale, "cell": fmt.Sprintf("%dx%d", cell.X, cell.Y),
			"view": map[string]any{"x": view.Min.X, "y": view.Min.Y, "width": view.Dx(), "height": view.Dy()}, "frames": shows}
		if len(images) > 0 {
			meta["missing_images"] = images
		}
		if len(anis) > 0 {
			meta["missing_actor_animations"] = anis
		}
		return mcp.Parts(meta, mcpPicture(sheet)), nil
	})
}
