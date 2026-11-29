//go:build !js

package app

import (
	"fmt"
	"image"
	"maps"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/fsutil"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/mcp"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

const mcpTickMs = 50

var mcpSlotRe = regexp.MustCompile(`^(SPRITES|PICS|HEAD|BODY|SWORD|SHIELD|HORSE|ATTR([1-9]|[12][0-9]|30)|PARAM([1-9]|[12][0-9]|30))$`)

var mcpControlRe = regexp.MustCompile("[\x00-\x08\x0e-\x1f]")

var mcpGaniHeadRe = regexp.MustCompile(`^GANI0`)

var mcpGaniLineRe = regexp.MustCompile(`(?m)^\s*(SPRITE\s|ANI\s*$|MOVIE\s*$)`)

var mcpPlaceholderRe = regexp.MustCompile(`(?i)^no-[a-z0-9_-]+\.png$`)

var mcpIndexLikeRe = regexp.MustCompile(`^[-+]?\d|^(?i)0x|^(true|false)$|[\s,]`)

var mcpFallbackImages = map[string]string{"SHIELD": "shield1.png", "SWORD": "sword1.png", "HEAD": "head19.png", "BODY": "body.png", "HORSE": "ride.png", "PICS": "pics1.png", "SPRITES": "sprites.png"}

func mcpGaniName(d *Doc) string { return strings.TrimPrefix(d.Title, "*") }

func (a *App) mcpGanis() (out []*Doc) {
	for _, d := range a.docs {
		if d.Kind == KindGani && d.Gani != nil {
			if d.GV == nil {
				d.GV = newGaniView()
			}
			out = append(out, d)
		}
	}
	return out
}

func (a *App) mcpGaniDoc(args mcp.Args) (*Doc, error) {
	docs := a.mcpGanis()
	if len(docs) == 0 {
		return nil, mcp.Failf("No animation is open. Create one with gani_new or open one with gani_open.")
	}
	ref := args.Str("gani")
	if v, ok := args["gani"].(float64); ok {
		ref = strconv.Itoa(int(v))
	}
	if ref == "" {
		if a.active >= 0 && a.active < len(a.docs) && slices.Contains(docs, a.docs[a.active]) {
			return a.docs[a.active], nil
		}
		return docs[len(docs)-1], nil
	}
	if n, err := strconv.Atoi(ref); err == nil && n >= 0 && n < len(docs) {
		return docs[n], nil
	}
	norm := func(p string) string { return strings.ToLower(filepath.ToSlash(p)) }
	for _, same := range []func(*Doc) bool{
		func(d *Doc) bool { return strings.EqualFold(mcpGaniName(d), ref) },
		func(d *Doc) bool { return d.GaniPath != "" && norm(d.GaniPath) == norm(ref) },
		func(d *Doc) bool {
			return strings.EqualFold(strings.TrimSuffix(mcpGaniName(d), path.Ext(mcpGaniName(d))), ref)
		},
	} {
		if i := slices.IndexFunc(docs, same); i >= 0 {
			return docs[i], nil
		}
	}
	var open []string
	for i, d := range docs {
		open = append(open, fmt.Sprintf("%d: %s", i, mcpGaniName(d)))
	}
	return nil, mcp.Failf("No open animation matches %q. Open animations: %s.", ref, strings.Join(open, ", "))
}

func (a *App) mcpActivate(d *Doc) { a.active = slices.Index(a.docs, d) }

func mcpGaniReset(d *Doc) {
	gv, an := d.GV, d.Gani
	gv.frame = max(0, min(gv.frame, len(an.Frames)-1))
	if an.Movie {
		gv.frame = max(0, gv.frame)
	}
	if an.SingleDir {
		gv.dir = 0
	}
	if an.Sprites[gv.selected] == nil {
		gv.selected = firstSprite(an)
	}
	gv.inputs, gv.spriteInputs, gv.movieInputs = map[string]*ui.InputState{}, nil, nil
	gv.frameFieldFrame, gv.timelineFrame, gv.pieceSel, gv.pieceSelSet = -1, -1, -1, map[int]bool{}
}

// mcpGaniEdit applies a change to an animation as one undo step.
func (a *App) mcpGaniEdit(d *Doc, description string, change func(*gani.Animation)) {
	a.mcpActivate(d)
	a.ganiSnapshot(d.Gani, d.GV)
	d.GV.undoDesc[len(d.GV.undoDesc)-1] = description
	change(d.Gani)
	mcpGaniReset(d)
	a.markGaniDirty(d)
}

func mcpMissingImages(an *gani.Animation) []string {
	var missing []string
	for _, index := range an.Order {
		sp := an.Sprites[index]
		if sp == nil {
			continue
		}
		name := sp.CustomImage
		if sp.Type != "CUSTOM" {
			name = mcpDefault(an.Defaults[sp.Type], mcpFallbackImages[sp.Type])
		}
		if name != "" && !mcpPlaceholderRe.MatchString(name) && an.ImageFor(sp) == nil && !slices.Contains(missing, name) {
			missing = append(missing, name)
		}
	}
	return missing
}

func (a *App) mcpDescribeGani(d *Doc) map[string]any {
	an := d.Gani
	defaults := map[string]string{}
	maps.Copy(defaults, an.Defaults)
	duration := 0
	for _, f := range an.Frames {
		duration += f.Duration
	}
	info := map[string]any{"name": mcpGaniName(d), "index": slices.Index(a.mcpGanis(), d), "path": "", "unsaved": d.GaniDirty, "active": a.active >= 0 && a.active < len(a.docs) && a.docs[a.active] == d,
		"mode": "animation", "directions": 4, "loop": an.Loop, "continuous": an.Continuous, "set_back_to": an.NextAni, "antialias": an.Antialias, "rotate_projectile": an.RotateProjectile,
		"defaults": defaults, "sprites": len(an.Sprites), "frames": len(an.Frames), "duration_ms": duration, "has_script": an.Script != ""}
	if filepath.IsAbs(d.GaniPath) {
		info["path"] = filepath.ToSlash(d.GaniPath)
	}
	if an.SingleDir {
		info["directions"] = 1
	}
	if an.HasLayer {
		info["layer"] = an.Layer
	}
	if an.Movie {
		tracks := []map[string]any{}
		for _, item := range an.MovieItems {
			tracks = append(tracks, map[string]any{"name": item.Name, "kind": strings.ToLower(item.Kind), "keys": len(item.Frames)})
		}
		info["mode"], info["movie"] = "movie", map[string]any{"length_frames": an.FrameCount, "tracks": tracks}
	}
	return info
}

func (a *App) mcpOpenedGani(d *Doc, key string) map[string]any {
	out := map[string]any{key: a.mcpDescribeGani(d)}
	if missing := mcpMissingImages(d.Gani); len(missing) > 0 {
		out["missing_images"] = missing
	}
	return out
}

func mcpCheckGani(text string) error {
	if mcpControlRe.MatchString(text[:min(256, len(text))]) {
		return mcp.Failf("This is not a readable .gani file (it may be encrypted or binary).")
	}
	if !mcpGaniHeadRe.MatchString(strings.TrimSpace(text)) && !mcpGaniLineRe.MatchString(text) {
		return mcp.Failf(`This does not look like a .gani file: it has no GANI0001 header, SPRITE lines or ANI block. See the guide "gani-format".`)
	}
	return nil
}

func (a *App) mcpNameFree(name string) error {
	if slices.ContainsFunc(a.mcpGanis(), func(d *Doc) bool { return strings.EqualFold(mcpGaniName(d), name) }) {
		return mcp.Failf("An animation named %q is already open. Close it first, or use another name.", name)
	}
	return nil
}

func (a *App) mcpOpenGaniText(name, text, file string) (*Doc, error) {
	if err := mcpCheckGani(text); err != nil {
		return nil, err
	}
	if err := a.mcpNameFree(name); err != nil {
		return nil, err
	}
	if err := a.openGani(name, []byte(strings.ReplaceAll(text, "\r\n", "\n")), file); err != nil {
		return nil, mcp.Failf("%s could not be read: %s", name, err.Error())
	}
	return a.docs[a.active], nil
}

func mcpGaniFile(name string) string {
	if !strings.HasSuffix(strings.ToLower(name), ".gani") {
		name += ".gani"
	}
	return name
}

func mcpDescribeSprite(sp *gani.Sprite) map[string]any {
	source := sp.Type
	if sp.Type == "CUSTOM" {
		source = sp.CustomImage
	}
	out := map[string]any{"index": sp.Index, "source": source, "x": sp.Left, "y": sp.Top, "width": sp.Width, "height": sp.Height}
	if sp.Comment != "" {
		out["comment"] = sp.Comment
	}
	if sp.Rotation != 0 {
		out["rotation"] = sp.Rotation
	}
	for key, value := range map[string]float64{"zoom": sp.Zoom, "stretch_x": sp.XScale, "stretch_y": sp.YScale} {
		if value != 1 {
			out[key] = value
		}
	}
	if c := sp.ColorEffect; c != nil {
		out["color"] = []float64{math.Round(c[0] * 255), math.Round(c[1] * 255), math.Round(c[2] * 255), math.Round(c[3] * 255)}
	}
	if sp.Mode != nil {
		out["mode"] = *sp.Mode
	}
	if len(sp.Attached) > 0 {
		var list []map[string]any
		for i, at := range sp.Attached {
			list = append(list, map[string]any{"sprite": at.Index, "x": at.Offset.X, "y": at.Offset.Y, "behind": i < sp.AttachBehind})
		}
		out["attachments"] = list
	}
	return out
}

func mcpDescribeFrame(an *gani.Animation, index int) map[string]any {
	frame, pieces := an.Frames[index], map[string]any{}
	list := func(dir int) []map[string]any {
		out := []map[string]any{}
		for _, p := range frame.Dirs[dir] {
			var sprite any = p.SpriteIndex
			if p.SpriteIndex < 0 {
				sprite = p.SpriteName
			}
			out = append(out, map[string]any{"sprite": sprite, "x": p.XOffset, "y": p.YOffset})
		}
		return out
	}
	if an.SingleDir {
		pieces["all"] = list(0)
	} else {
		for dir, name := range mcpDirections {
			pieces[name] = list(dir)
		}
	}
	out := map[string]any{"frame": index, "duration_ms": frame.Duration, "pieces": pieces}
	if len(frame.Sounds) > 0 {
		var sounds []map[string]any
		for _, s := range frame.Sounds {
			sounds = append(sounds, map[string]any{"file": s.FileName, "x": s.XOffset / 16, "y": s.YOffset / 16, "tick": s.Tag})
		}
		out["sounds"] = sounds
	}
	return out
}

func mcpBuildFrame(an *gani.Animation, name string, item mcp.Args, position int) (gani.Frame, error) {
	frame := gani.Frame{Duration: item.IntOr("duration_ms", mcpTickMs)}
	if d := frame.Duration; d%mcpTickMs != 0 {
		return frame, mcp.Failf("frames[%d].duration_ms is %d; a frame lasts a multiple of %d ms (one game tick), e.g. %d.", position, d, mcpTickMs, max(mcpTickMs, int(math.Round(float64(d)/mcpTickMs))*mcpTickMs))
	}
	pieces, directions := item.Obj("pieces"), 4
	if an.SingleDir {
		directions = 1
	}
	for dir := range directions {
		key := mcpDirections[dir]
		if !pieces.Has(key) {
			key = "all"
		}
		for _, entry := range pieces.Objects(key) {
			piece := gani.Piece{XOffset: int(math.Round(entry.Num("x"))), YOffset: int(math.Round(entry.Num("y")))}
			if text, named := entry["sprite"].(string); named {
				text = strings.TrimSpace(text)
				if text == "" || mcpIndexLikeRe.MatchString(text) {
					return frame, mcp.Failf("frames[%d] names the sprite %q: a sprite name is one word that does not start with a digit.", position, text)
				}
				piece.SpriteIndex, piece.SpriteName = -1, text
				if an.ResolvePiece(piece) == nil {
					return frame, mcp.Failf("frames[%d] names the sprite %q, but no sprite of %s has that image name. A name refers to a sprite whose source is an image file of that name (gani_list_sprites); otherwise use the sprite's index.", position, text, name)
				}
			} else if piece.SpriteIndex = entry.Int("sprite"); an.Sprites[piece.SpriteIndex] == nil {
				return frame, mcp.Failf("frames[%d] places sprite %d, which is not defined. Define it with gani_set_sprites first; gani_list_sprites shows what exists.", position, piece.SpriteIndex)
			}
			frame.Dirs[dir] = append(frame.Dirs[dir], piece)
		}
		if len(frame.Dirs[dir]) == 0 {
			shown := mcpDirections[dir]
			if an.SingleDir {
				shown = "all"
			}
			return frame, mcp.Failf("frames[%d] has nothing placed for direction %q. Every direction of every frame needs at least one sprite (the shadow, for instance); use pieces.all to give all four the same.", position, shown)
		}
	}
	for _, s := range item.Objects("sounds") {
		frame.Sounds = append(frame.Sounds, gani.Sound{FileName: s.Str("file"), XOffset: s.NumOr("x", 1.5) * 16, YOffset: s.NumOr("y", 2) * 16, Tag: s.IntOr("tick", 1)})
	}
	return frame, nil
}

func mcpNotMovie(d *Doc, why string) error {
	if d.Gani.Movie {
		return mcp.Failf("%s is a movie, which %s. Use gani_get_movie, gani_set_movie, gani_set_movie_keys and gani_render_movie.", mcpGaniName(d), why)
	}
	return nil
}

func mcpFrameRange(d *Doc, from int) error {
	if from >= len(d.Gani.Frames) {
		return mcp.Failf("%s has frames 0-%d; got %d.", mcpGaniName(d), len(d.Gani.Frames)-1, from)
	}
	return nil
}

func (a *App) registerGaniTools(r *mcp.Registry) {
	a.registerGaniOutputTools(r)
	tool := func(name string, run func(*Doc, mcp.Args) (any, error)) {
		r.Tool(name, func(args mcp.Args) (any, error) {
			d, err := a.mcpGaniDoc(args)
			if err != nil {
				return nil, err
			}
			return run(d, args)
		})
	}
	r.Tool("gani_new", func(args mcp.Args) (any, error) {
		name := mcpGaniFile(args.Str("name"))
		if err := a.mcpNameFree(name); err != nil {
			return nil, err
		}
		an := &gani.Animation{Sprites: map[int]*gani.Sprite{}, Defaults: map[string]string{}, Loop: args.Bool("loop")}
		if args.Bool("movie") {
			an.Movie, an.FrameCount = true, args.IntOr("frames", 100)
		} else {
			for _, slot := range [][2]string{{"SPRITES", "sprites.png"}, {"PICS", "pics1.png"}, {"HEAD", "head19.png"}, {"BODY", "body.png"}, {"SWORD", "sword1.png"}, {"SHIELD", "shield1.png"}} {
				an.Defaults[slot[0]], an.DefaultOrder = slot[1], append(an.DefaultOrder, slot[0])
			}
			an.Sprites[0], an.Order = &gani.Sprite{Index: 0, Type: "SPRITES", Width: 24, Height: 12, Comment: "shadow", XScale: 1, YScale: 1, Zoom: 1}, []int{0}
			an.SingleDir = args.Bool("single_direction")
			frame := gani.Frame{Duration: mcpTickMs}
			for dir := range 4 {
				if dir == 0 || !an.SingleDir {
					frame.Dirs[dir] = []gani.Piece{{SpriteIndex: 0, XOffset: 12, YOffset: 34 + dir%2*2}}
				}
			}
			an.Frames = []gani.Frame{frame}
		}
		d := &Doc{Kind: KindGani, Title: name, Gani: an, GV: newGaniView()}
		d.GV.selected = firstSprite(an)
		a.openDocument(d)
		mcpGaniReset(d)
		a.markGaniDirty(d)
		out := map[string]any{"created": a.mcpDescribeGani(d)}
		if an.Movie {
			out["next"] = "Add actors, texts, sprites and sounds with gani_set_movie, place them with gani_set_movie_keys, and look at the result with gani_render_movie."
		}
		return out, nil
	})
	r.Tool("gani_open", func(args mcp.Args) (any, error) {
		target, bundled := args.Str("path"), args.Str("bundled")
		if target == "" && bundled == "" {
			names := []string{}
			for _, f := range assets.ListFiles("ganis") {
				if strings.HasSuffix(strings.ToLower(f), ".gani") {
					names = append(names, path.Base(f))
				}
			}
			return map[string]any{"bundled": names}, nil
		}
		var data []byte
		var err error
		var name string
		if target != "" {
			if !filepath.IsAbs(target) {
				return nil, mcp.Failf("path must be an absolute path.")
			}
			for _, d := range a.mcpGanis() {
				if d.GaniPath != "" && strings.EqualFold(filepath.Clean(d.GaniPath), filepath.Clean(target)) {
					a.mcpActivate(d)
					return map[string]any{"opened": a.mcpDescribeGani(d), "already_open": true}, nil
				}
			}
			if data, err = os.ReadFile(target); err != nil {
				return nil, mcp.Failf("No such file: %s", target)
			}
			name = filepath.Base(target)
		} else {
			name = mcpGaniFile(bundled)
			if data, err = assets.Read("ganis/" + name); err != nil {
				return nil, mcp.Failf("No bundled animation %q. Call gani_open with no arguments to list them.", name)
			}
		}
		d, err := a.mcpOpenGaniText(name, string(data), target)
		if err != nil {
			return nil, err
		}
		return a.mcpOpenedGani(d, "opened"), nil
	})
	r.Tool("gani_open_text", func(args mcp.Args) (any, error) {
		d, err := a.mcpOpenGaniText(mcpGaniFile(args.Str("name")), args.Str("text"), "")
		if err != nil {
			return nil, err
		}
		a.markGaniDirty(d)
		return a.mcpOpenedGani(d, "opened"), nil
	})
	tool("gani_get_info", func(d *Doc, _ mcp.Args) (any, error) { return a.mcpDescribeGani(d), nil })
	tool("gani_get_text", func(d *Doc, _ mcp.Args) (any, error) { return string(d.Gani.Encode()), nil })
	tool("gani_set_text", func(d *Doc, args mcp.Args) (any, error) {
		text := args.Str("text")
		if err := mcpCheckGani(text); err != nil {
			return nil, err
		}
		parsed, err := gani.Parse([]byte(strings.ReplaceAll(text, "\r\n", "\n")))
		if err != nil {
			return nil, mcp.Failf("The text could not be read: %s", err.Error())
		}
		a.mcpGaniEdit(d, "Replace animation", func(an *gani.Animation) { *an = *parsed })
		return a.mcpOpenedGani(d, "updated"), nil
	})
	tool("gani_save", func(d *Doc, args mcp.Args) (any, error) {
		name, target := mcpGaniName(d), args.Str("path")
		if target == "" && filepath.IsAbs(d.GaniPath) {
			target = d.GaniPath
		}
		switch {
		case target == "":
			return nil, mcp.Failf(`%s has never been saved. Pass an absolute path, e.g. "<folder>/%s".`, name, name)
		case !filepath.IsAbs(target):
			return nil, mcp.Failf("path must be an absolute path.")
		case !strings.EqualFold(filepath.Ext(target), ".gani"):
			return nil, mcp.Failf("Save an animation to a path ending in .gani; got %q.", target)
		}
		data := d.Gani.Encode()
		if err := fsutil.WriteFile(target, data); err != nil {
			return nil, mcp.Failf("Could not save %s: %s", name, err.Error())
		}
		d.Gani.Raw, d.GaniPath, d.GaniDirty, d.Title = data, target, false, filepath.Base(target)
		return map[string]any{"saved": d.Title, "path": filepath.ToSlash(target)}, nil
	})
	tool("gani_close", func(d *Doc, args mcp.Args) (any, error) {
		name := mcpGaniName(d)
		if d.GaniDirty && !args.Bool("discard_changes") {
			return nil, mcp.Failf("%s has unsaved changes. Save it with gani_save, or pass discard_changes: true.", name)
		}
		d.GaniDirty = false
		a.closeDoc(slices.Index(a.docs, d))
		open := []string{}
		for _, other := range a.mcpGanis() {
			open = append(open, mcpGaniName(other))
		}
		return map[string]any{"closed": name, "open_animations": open}, nil
	})
	tool("gani_undo", func(d *Doc, args mcp.Args) (any, error) {
		a.mcpActivate(d)
		before, kept := string(d.Gani.Encode()), *d.Gani
		key := "undone"
		if args.Bool("redo") {
			key = "redone"
			a.ganiRedo(d.Gani, d.GV)
		} else {
			a.ganiUndo(d.Gani, d.GV)
		}
		d.Gani.Layer, d.Gani.HasLayer, d.Gani.Antialias, d.Gani.RotateProjectile = kept.Layer, kept.HasLayer, kept.Antialias, kept.RotateProjectile
		mcpGaniReset(d)
		changed := string(d.Gani.Encode()) != before
		if changed {
			a.markGaniDirty(d)
		}
		return map[string]any{"gani": mcpGaniName(d), key: changed, "frames": len(d.Gani.Frames), "sprites": len(d.Gani.Sprites)}, nil
	})
	tool("gani_set_properties", func(d *Doc, args mcp.Args) (any, error) {
		defaults := args.Obj("defaults")
		var bad []string
		for slot := range defaults {
			if !mcpSlotRe.MatchString(strings.ToUpper(slot)) {
				bad = append(bad, slot)
			}
		}
		if len(bad) > 0 {
			slices.Sort(bad)
			return nil, mcp.Failf("%s is not a default image slot. Slots: SPRITES, PICS, HEAD, BODY, SWORD, SHIELD, HORSE, ATTR1-30, PARAM1-30.", strings.Join(bad, ", "))
		}
		an := d.Gani
		if args.Has("single_direction") && an.Movie {
			return nil, mcp.Failf("A movie has no directions to change.")
		}
		a.mcpActivate(d)
		for key, field := range map[string]*bool{"loop": &an.Loop, "continuous": &an.Continuous, "antialias": &an.Antialias, "rotate_projectile": &an.RotateProjectile} {
			if args.Has(key) {
				*field = args.Bool(key)
			}
		}
		if single := args.Bool("single_direction"); args.Has("single_direction") && single != an.SingleDir {
			for i := range an.Frames {
				for dir := 1; dir < 4; dir++ {
					an.Frames[i].Dirs[dir] = nil
					if !single {
						an.Frames[i].Dirs[dir] = slices.Clone(an.Frames[i].Dirs[0])
					}
				}
			}
			an.SingleDir, d.GV.undo, d.GV.redo, d.GV.undoDesc = single, nil, nil, nil
			if !single {
				d.GV.dir = 2
			}
		}
		if args.Has("set_back_to") {
			an.NextAni = args.Str("set_back_to")
		}
		if args.Has("layer") {
			an.Layer, an.HasLayer = args.Int("layer"), true
		}
		if args.Has("script") {
			an.Script = strings.ReplaceAll(args.Str("script"), "\r\n", "\n")
		}
		for slot := range defaults {
			key, value := strings.ToUpper(slot), fmt.Sprint(defaults[slot])
			if value == "" {
				delete(an.Defaults, key)
				an.DefaultOrder = slices.DeleteFunc(an.DefaultOrder, func(s string) bool { return s == key })
				continue
			}
			if _, ok := an.Defaults[key]; !ok {
				an.DefaultOrder = append(an.DefaultOrder, key)
			}
			an.Defaults[key] = value
		}
		mcpGaniReset(d)
		a.markGaniDirty(d)
		out := map[string]any{"updated": a.mcpDescribeGani(d)}
		if missing := mcpMissingImages(an); len(defaults) > 0 && len(missing) > 0 {
			out["missing_images"] = missing
		}
		return out, nil
	})
	tool("gani_list_sprites", func(d *Doc, _ mcp.Args) (any, error) {
		list := []map[string]any{}
		for _, index := range slices.Sorted(maps.Keys(d.Gani.Sprites)) {
			list = append(list, mcpDescribeSprite(d.Gani.Sprites[index]))
		}
		return map[string]any{"gani": mcpGaniName(d), "sprites": list}, nil
	})
	tool("gani_set_sprites", func(d *Doc, args mcp.Args) (any, error) {
		items := args.Objects("sprites")
		for position, item := range items {
			if !item.Has("index") || d.Gani.Sprites[item.Int("index")] == nil {
				for _, key := range []string{"source", "x", "y", "width", "height"} {
					if !item.Has(key) {
						return nil, mcp.Failf("sprites[%d] is a new sprite and needs %s.", position, key)
					}
				}
			}
			if n := len(item.List("color")); n != 0 && n != 4 {
				return nil, mcp.Failf("sprites[%d].color needs four numbers: red, green, blue, alpha.", position)
			}
		}
		var changed []int
		a.mcpGaniEdit(d, "Set sprites", func(an *gani.Animation) {
			for _, item := range items {
				var sp *gani.Sprite
				if item.Has("index") {
					sp = an.Sprites[item.Int("index")]
				}
				if sp == nil {
					next := 0
					for index := range an.Sprites {
						next = max(next, index+1)
					}
					sp = &gani.Sprite{Index: item.IntOr("index", next), XScale: 1, YScale: 1, Zoom: 1}
					an.Sprites[sp.Index], an.Order = sp, append(an.Order, sp.Index)
				}
				if item.Has("source") {
					if slot := strings.ToUpper(item.Str("source")); mcpSlotRe.MatchString(slot) {
						sp.Type, sp.CustomImage = slot, ""
					} else {
						sp.Type, sp.CustomImage = "CUSTOM", item.Str("source")
					}
				}
				for key, field := range map[string]*int{"x": &sp.Left, "y": &sp.Top, "width": &sp.Width, "height": &sp.Height} {
					if item.Has(key) {
						*field = item.Int(key)
					}
				}
				for key, field := range map[string]*float64{"rotation": &sp.Rotation, "zoom": &sp.Zoom, "stretch_x": &sp.XScale, "stretch_y": &sp.YScale} {
					if item.Has(key) {
						*field = item.Num(key)
					}
				}
				if item.Has("comment") {
					sp.Comment = item.Str("comment")
				}
				if item.Has("mode") {
					mode := item.Int("mode")
					sp.Mode = &mode
				}
				if item.Has("color") {
					sp.ColorEffect = nil
					if c := item.List("color"); len(c) == 4 {
						sp.ColorEffect = &[4]float64{}
						for i, v := range c {
							n, _ := v.(float64)
							sp.ColorEffect[i] = n / 255
						}
					}
				}
				if item.Has("attachments") {
					sp.Attached, sp.AttachBehind = nil, 0
					for _, behind := range []bool{true, false} {
						for _, at := range item.Objects("attachments") {
							if at.Bool("behind") == behind {
								sp.Attached = append(sp.Attached, gani.Attach{Index: at.Int("sprite"), Offset: image.Pt(int(at.Num("x")), int(at.Num("y")))})
								if behind {
									sp.AttachBehind++
								}
							}
						}
					}
				}
				changed = append(changed, sp.Index)
			}
		})
		list := []map[string]any{}
		for _, index := range changed {
			list = append(list, mcpDescribeSprite(d.Gani.Sprites[index]))
		}
		out := map[string]any{"gani": mcpGaniName(d), "sprites": list}
		if missing := mcpMissingImages(d.Gani); len(missing) > 0 {
			out["missing_images"] = missing
		}
		return out, nil
	})
	tool("gani_delete_sprites", func(d *Doc, args mcp.Args) (any, error) {
		var indices []int
		for _, v := range args.List("indices") {
			n, _ := v.(float64)
			indices = append(indices, int(n))
		}
		var unknown []string
		for _, index := range indices {
			if d.Gani.Sprites[index] == nil {
				unknown = append(unknown, strconv.Itoa(index))
			}
		}
		if len(unknown) > 0 {
			return nil, mcp.Failf("%s has no sprite %s. Call gani_list_sprites for the indices.", mcpGaniName(d), strings.Join(unknown, ", "))
		}
		doomed := map[gani.Piece]bool{}
		var emptied []string
		for i, frame := range d.Gani.Frames {
			for dir := range 4 {
				gone := 0
				for _, p := range frame.Dirs[dir] {
					if sp := d.Gani.ResolvePiece(p); sp != nil && slices.Contains(indices, sp.Index) || p.SpriteIndex >= 0 && slices.Contains(indices, p.SpriteIndex) {
						doomed[p], gone = true, gone+1
					}
				}
				if gone > 0 && gone == len(frame.Dirs[dir]) && (dir == 0 || !d.Gani.SingleDir) {
					label := fmt.Sprintf("frame %d %s", i, mcpDirections[dir])
					if d.Gani.SingleDir {
						label = fmt.Sprintf("frame %d", i)
					}
					emptied = append(emptied, label)
				}
			}
		}
		if len(emptied) > 0 && !d.Gani.Movie {
			what, more := "this sprite", ""
			if len(indices) > 1 {
				what = "these sprites"
			}
			if len(emptied) > 6 {
				more, emptied = fmt.Sprintf(" and %d more", len(emptied)-6), emptied[:6]
			}
			return nil, mcp.Failf("Deleting %s would leave nothing placed in %s%s. Put something else there with gani_set_frames first, or delete those frames.", what, strings.Join(emptied, ", "), more)
		}
		removed := 0
		a.mcpGaniEdit(d, "Delete sprites", func(an *gani.Animation) {
			for i := range an.Frames {
				for dir := range 4 {
					an.Frames[i].Dirs[dir] = slices.DeleteFunc(an.Frames[i].Dirs[dir], func(p gani.Piece) bool {
						if doomed[p] {
							removed++
						}
						return doomed[p]
					})
				}
			}
			for _, index := range indices {
				delete(an.Sprites, index)
			}
			an.Order = slices.DeleteFunc(an.Order, func(i int) bool { return slices.Contains(indices, i) })
			for _, sp := range an.Sprites {
				for i := len(sp.Attached) - 1; i >= 0; i-- {
					if slices.Contains(indices, sp.Attached[i].Index) {
						if i < sp.AttachBehind {
							sp.AttachBehind--
						}
						sp.Attached = slices.Delete(sp.Attached, i, i+1)
					}
				}
			}
		})
		return map[string]any{"gani": mcpGaniName(d), "deleted": len(indices), "placements_removed": removed, "sprites": len(d.Gani.Sprites)}, nil
	})
	tool("gani_get_frames", func(d *Doc, args mcp.Args) (any, error) {
		from := args.Int("from")
		if err := mcpFrameRange(d, from); err != nil {
			return nil, err
		}
		frames := []map[string]any{}
		for i := from; i < min(len(d.Gani.Frames), from+args.IntOr("count", 20)); i++ {
			frames = append(frames, mcpDescribeFrame(d.Gani, i))
		}
		return map[string]any{"gani": mcpGaniName(d), "total_frames": len(d.Gani.Frames), "frames": frames}, nil
	})
	tool("gani_set_frames", func(d *Doc, args mcp.Args) (any, error) {
		if err := mcpNotMovie(d, "has no frames of sprites"); err != nil {
			return nil, err
		}
		items, count, mode := args.Objects("frames"), len(d.Gani.Frames), mcpDefault(args.Str("mode"), "replace")
		if len(items) == 0 {
			return nil, mcp.Failf("frames is empty.")
		}
		at := args.IntOr("at", count)
		if at > count {
			plural := "s"
			if count == 1 {
				plural = ""
			}
			return nil, mcp.Failf("%s has %d frame%s; `at` can be 0-%d (%d appends), got %d.", mcpGaniName(d), count, plural, count, count, at)
		}
		if mode == "replace_all" {
			at = 0
		}
		built := make([]gani.Frame, len(items))
		for i, item := range items {
			frame, err := mcpBuildFrame(d.Gani, mcpGaniName(d), item, i)
			if err != nil {
				return nil, err
			}
			built[i] = frame
		}
		a.mcpGaniEdit(d, "Set frames", func(an *gani.Animation) {
			switch mode {
			case "replace_all":
				an.Frames = built
			case "insert":
				an.Frames = slices.Insert(an.Frames, at, built...)
			default:
				an.Frames = slices.Replace(an.Frames, at, min(len(an.Frames), at+len(built)), built...)
			}
		})
		duration := 0
		for _, f := range d.Gani.Frames {
			duration += f.Duration
		}
		return map[string]any{"gani": mcpGaniName(d), "wrote": len(built), "at": at, "total_frames": len(d.Gani.Frames), "duration_ms": duration}, nil
	})
	tool("gani_delete_frames", func(d *Doc, args mcp.Args) (any, error) {
		if err := mcpNotMovie(d, "has no frames of sprites"); err != nil {
			return nil, err
		}
		from := args.Int("from")
		if err := mcpFrameRange(d, from); err != nil {
			return nil, err
		}
		count := min(args.IntOr("count", 1), len(d.Gani.Frames)-from)
		if count >= len(d.Gani.Frames) {
			return nil, mcp.Failf(`That would delete every frame; an animation needs at least one. Use gani_set_frames with mode "replace_all" to start over.`)
		}
		a.mcpGaniEdit(d, "Delete frames", func(an *gani.Animation) { an.Frames = slices.Delete(an.Frames, from, from+count) })
		return map[string]any{"gani": mcpGaniName(d), "deleted": count, "total_frames": len(d.Gani.Frames)}, nil
	})
}
