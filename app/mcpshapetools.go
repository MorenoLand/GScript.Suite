//go:build !js

package app

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/MorenoLand/GScript.Suite2/mcp"
	"github.com/MorenoLand/GScript.Suite2/particle"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

var mcpShapeTypes = map[int]string{0: "nonblock", 2: "hurt", 3: "chair", 4: "bed_upper", 5: "bed_lower", 6: "swamp", 7: "lava_swamp", 8: "shallow_water", 11: "water", 12: "lava", 20: "throw_through", 21: "jumping", 22: "blocking"}

var mcpShapeRe = regexp.MustCompile(`setshape2\s*\(?\s*["']?(\d+)["']?\s*,\s*(\d+)\s*,\s*\{([\s\S]*?)\}`)

var mcpNumberRe = regexp.MustCompile(`\d+`)

var mcpEmitterRe = regexp.MustCompile(`(?i)emitter`)

const mcpParticleBudget = 200e6

func mcpShapeLegend() string {
	var ids []int
	for id := range mcpShapeTypes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var out []string
	for _, id := range ids {
		out = append(out, fmt.Sprintf("%d %s", id, mcpShapeTypes[id]))
	}
	return strings.Join(out, ", ")
}

func mcpShapeCode(width, height int, tiles []int, style string, indent int) string {
	return setshapeOutput(&setshapeTool{W: width, H: height, Tiles: tiles, GS1: style == "gs1", Indent: indent})
}

func mcpShapeRows(width int, tiles []int) (rows [][]int) {
	return slices.AppendSeq(rows, slices.Chunk(tiles, width))
}

// mcpShowShape puts a shape into the Setshape2 grid, top-left aligned, as one undo step.
func (a *App) mcpShowShape(width, height int, tiles []int) {
	s := &a.tool.setshape
	w, h := max(s.W, width, 64), max(s.H, height, 64)
	seedSetshapeHistory(s)
	grid := make([]int, w*h)
	for row := range height {
		copy(grid[row*w:row*w+width], tiles[row*width:(row+1)*width])
	}
	s.W, s.H, s.Tiles = w, h, grid
	pushSetshapeHistory(s)
}

func mcpParticleSummary(cfg particle.Config) (out []map[string]any, images []string) {
	emitters := cfg.Emitters
	if len(emitters) == 0 {
		emitters = []particle.Config{cfg}
	}
	for _, e := range emitters {
		own := []string{}
		for _, t := range e.Particles {
			if t.Image != "" && !slices.Contains(own, t.Image) {
				own = append(own, t.Image)
			}
		}
		for _, name := range own {
			if !slices.Contains(images, name) {
				images = append(images, name)
			}
		}
		out = append(out, map[string]any{"particle_types": len(e.Particles), "images": own, "delay": []float64{e.DelayMin, e.DelayMax}, "particles_per_emission": e.NrofParticles, "max_particles": e.MaxParticles, "emits_automatically": e.EmitAutomatically, "modifiers": len(e.Modifiers)})
	}
	return out, images
}

func (a *App) mcpParticleTab() *particleTool {
	a.openUtility(KindParticle, "ParticleEmu")
	p := &a.tool.particle
	if p.system == nil {
		p.preset, p.zoom, p.showCode = 0, 1, true
		p.system = particle.New(particle.Presets[0])
	}
	if p.code == nil {
		p.setCode(particle.Source(p.system.Config))
	}
	return p
}

// mcpParticleScript reads the given script, or the one in the ParticleEmu tab.
func (a *App) mcpParticleScript(args mcp.Args, missing string) (particle.Config, []string, []map[string]any, error) {
	code := args.Str("code")
	if !args.Has("code") {
		p := &a.tool.particle
		if p.system == nil || !slices.ContainsFunc(a.docs, func(d *Doc) bool { return d.Kind == KindParticle }) {
			return particle.Config{}, nil, nil, mcp.Failf("Give the particle script in `code`, or open the ParticleEmu tab first (particle_set_code).")
		}
		if p.code != nil {
			code = p.code.Text()
		} else {
			code = particle.Source(p.system.Config)
		}
	}
	if !mcpEmitterRe.MatchString(code) {
		return particle.Config{}, nil, nil, mcp.Failf("%s", missing)
	}
	cfg := particle.Parse(code)
	summary, images := mcpParticleSummary(cfg)
	var absent []string
	for _, name := range images {
		if particleImage(name) == nil {
			absent = append(absent, name)
		}
	}
	return cfg, absent, summary, nil
}

func mcpParticleBackground(value string) (color.NRGBA, error) {
	if value == "transparent" {
		return color.NRGBA{}, nil
	}
	col, ok := parseHexColor(value)
	if !ok || len(value) != 7 || value[0] != '#' {
		return col, mcp.Failf(`background must be "transparent" or a colour like "#101820".`)
	}
	return col, nil
}

func (a *App) mcpParticleRender(args mcp.Args) (any, error) {
	cfg, missing, summary, err := a.mcpParticleScript(args, "No particle emitter was found in the script. A particle script sets up `emitter` on an image, e.g. `with (findimg(200)) { with (emitter) { ... with (particles[0]) { image = \"g4_particle_spark.png\"; ... } } }`. See the guide \"particles\", or start from particle_load_preset.")
	if err != nil {
		return nil, err
	}
	fill, err := mcpParticleBackground(mcpDefault(args.Str("background"), "#101820"))
	if err != nil {
		return nil, err
	}
	if fill.A == 0 {
		fill = color.NRGBA{0x10, 0x18, 0x20, 0xff}
	}
	const stage, fps, header = 1280, 30, 18
	seconds, snapshots, size := args.NumOr("seconds", 3), args.IntOr("snapshots", 4), args.IntOr("size", 320)
	steps := max(1, int(math.Round(seconds*fps)))
	marks := make([]int, snapshots)
	for i := range marks {
		marks[i] = max(0, int(math.Round(float64((i+1)*steps)/float64(snapshots)))-1)
	}
	system := particle.NewAt(cfg, 0, 0)
	system.ScreenW, system.ScreenH = stage, stage
	type shot struct {
		time  float64
		live  int
		image *image.RGBA
	}
	var shots []shot
	var found image.Rectangle
	peak := 0
	background := image.NewUniform(fill)
	for i := range steps {
		system.Step(1.0 / fps)
		live := system.Count()
		peak = max(peak, live)
		if !slices.Contains(marks, i) {
			continue
		}
		frame := image.NewRGBA(image.Rect(0, 0, stage, stage))
		draw.Draw(frame, frame.Rect, background, image.Point{}, draw.Src)
		drawParticles(frame, system, stage/2, stage/2, 1)
		for y := range stage {
			for x := range stage {
				p := frame.Pix[y*frame.Stride+x*4:]
				if max(int(p[0])-int(fill.R), int(fill.R)-int(p[0]))+max(int(p[1])-int(fill.G), int(fill.G)-int(p[1]))+max(int(p[2])-int(fill.B), int(fill.B)-int(p[2])) > 12 {
					found = found.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		shots = append(shots, shot{float64(i+1) / fps, live, frame})
	}
	const minimum = 96
	view := image.Rect(0, 0, minimum, minimum).Add(image.Pt((stage-minimum)/2, (stage-minimum)/2))
	if !found.Empty() {
		side := min(stage, max(minimum, found.Dx()+32, found.Dy()+32))
		corner := func(low, high int) int { return max(0, min(stage-side, (low+high-1-side)/2)) }
		view = image.Rect(0, 0, side, side).Add(image.Pt(corner(found.Min.X, found.Max.X), corner(found.Min.Y, found.Max.Y)))
	}
	sheet, err := a.mcpPaint(image.Pt(len(shots)*(size+2), size+header), func(c *ui.Context) {
		ui.Fill(c.Ops(), image.Rect(0, 0, len(shots)*(size+2), size+header), color.NRGBA{0x1b, 0x1b, 0x1b, 0xff})
		for column, s := range shots {
			x := column * (size + 2)
			ui.DrawImage(c.Ops(), mcpResize(s.image.SubImage(view), float64(size)/float64(view.Dx()), view.Dx() > size, nil), image.Rect(x, header, x+size, header+size), true)
			c.Text(image.Rect(x+4, 2, x+size, header), fmt.Sprintf("t=%.2fs  %d particles", s.time, s.live), 11, color.NRGBA{255, 255, 255, 255}, ui.AlignStart)
		}
	})
	if err != nil {
		return nil, err
	}
	moments := []map[string]any{}
	for _, s := range shots {
		moments = append(moments, map[string]any{"time": math.Round(s.time*100) / 100, "particles": s.live})
	}
	meta := map[string]any{"emitters": summary, "snapshots": moments, "peak_particles": peak,
		"view": map[string]any{"note": "pixels relative to the emitter position", "x": view.Min.X - stage/2, "y": view.Min.Y - stage/2, "width": view.Dx(), "height": view.Dy()}}
	if len(missing) > 0 {
		meta["missing_images"] = missing
	}
	if peak == 0 {
		meta["note"] = "No particle was ever alive. Check that the emitter emits automatically (emitautomatically = true) and that delaymin/delaymax are short enough for the time simulated."
	}
	return mcp.Parts(meta, mcpPicture(sheet)), nil
}

func (a *App) mcpParticleExport(args mcp.Args) (any, error) {
	target := args.Str("path")
	if !filepath.IsAbs(target) {
		return nil, mcp.Failf("path must be an absolute path.")
	}
	format := map[string]string{".gif": "gif", ".png": "apng", ".webm": "webm"}[strings.ToLower(filepath.Ext(target))]
	if format == "" {
		return nil, mcp.Failf("The export is a .gif, a .png (animated) or a .webm; got %q.", filepath.Base(target))
	}
	seconds, fps, width, height, crop := args.NumOr("seconds", 3), args.IntOr("fps", 30), args.IntOr("width", 800), args.IntOr("height", 600), args.BoolOr("crop", true)
	count := max(1, int(math.Round(seconds*float64(fps))))
	if !crop && float64(count*width*height*4) > mcpParticleBudget {
		return nil, mcp.Failf("%d frames of %dx%d is too much to hold in memory; turn crop on, or lower seconds, fps or the size.", count, width, height)
	}
	cfg, missing, _, err := a.mcpParticleScript(args, "No particle emitter was found in the script. A particle script sets up `emitter` on an image, e.g. `with (findimg(200)) { with (emitter) { ... } }`.")
	if err != nil {
		return nil, err
	}
	background := mcpDefault(args.Str("background"), "transparent")
	var fill color.NRGBA
	if background == "canvas" {
		if fill = a.tool.particle.bg; fill.A == 0 {
			fill = particleDefaultBg
		}
	} else if fill, err = mcpParticleBackground(background); err != nil {
		return nil, err
	}
	frames, box, peak, err := recordParticles(cfg, width, height, fps, seconds, fill, crop, mcpParticleBudget, nil)
	if err != nil {
		return nil, mcp.Failf("%s", err.Error())
	}
	var data []byte
	switch format {
	case "gif":
		data, err = encodeGIF(frames, fps)
	case "apng":
		data, err = encodeAPNG(frames, fps)
	default:
		data, err = encodeWebM(frames, fps)
	}
	if err != nil {
		return nil, mcp.Failf("The %s could not be written: %s", format, err.Error())
	}
	if err = os.WriteFile(target, data, 0o644); err != nil {
		return nil, mcp.Failf("Could not write %s: %s", target, err.Error())
	}
	out := map[string]any{"path": filepath.ToSlash(target), "format": format, "frames": len(frames), "size": strconv.Itoa(box.Dx()) + "x" + strconv.Itoa(box.Dy()), "bytes": len(data)}
	if crop && peak > 0 {
		out["cropped_to"] = map[string]any{"note": "pixels relative to the emitter", "x": float64(box.Min.X) - float64(width)/2, "y": float64(box.Min.Y) - float64(height)/2, "width": box.Dx(), "height": box.Dy()}
	}
	if peak == 0 {
		out["note"] = "No particle was ever alive, so the file is empty. Check that the emitter emits automatically and that its delays are short enough for the time simulated."
	}
	if len(missing) > 0 {
		out["missing_images"] = missing
	}
	return out, nil
}

func (a *App) registerShapeTools(r *mcp.Registry) {
	r.Tool("particle_render", a.mcpParticleRender)
	r.Tool("particle_export", a.mcpParticleExport)
	r.Tool("particle_get_state", func(mcp.Args) (any, error) {
		p := a.mcpParticleTab()
		return map[string]any{"code": p.code.Text(), "playing": p.system.Emit, "visual_editor": !p.showCode, "presets": particle.PresetNames()}, nil
	})
	r.Tool("particle_set_code", func(args mcp.Args) (any, error) {
		code := strings.ReplaceAll(args.Str("code"), "\r\n", "\n")
		cfg := particle.Parse(code)
		p := a.mcpParticleTab()
		p.setCode(code)
		p.system, p.preset, p.selected, p.showCode, p.nodeGraph = particle.New(cfg), -1, 0, true, false
		p.system.Emit = true
		summary, _ := mcpParticleSummary(cfg)
		return map[string]any{"loaded": true, "emitters": summary}, nil
	})
	r.Tool("particle_load_preset", func(args mcp.Args) (any, error) {
		names := particle.PresetNames()
		i := slices.IndexFunc(names, func(n string) bool { return strings.EqualFold(n, args.Str("preset")) })
		if i < 0 {
			return nil, mcp.Failf("No preset %q. Presets: %s.", args.Str("preset"), strings.Join(names, ", "))
		}
		p := a.mcpParticleTab()
		p.system, p.preset, p.selected = particle.New(particle.Presets[i]), i, 0
		p.setCode(particle.Source(p.system.Config))
		return map[string]any{"preset": names[i], "code": p.code.Text()}, nil
	})
	r.Tool("setshape_generate", func(args mcp.Args) (any, error) {
		raw := args.List("rows")
		rows := make([][]any, len(raw))
		width := 0
		for i, row := range raw {
			rows[i], _ = row.([]any)
			width = max(width, len(rows[i]))
		}
		height := len(rows)
		if width == 0 || height == 0 {
			return nil, mcp.Failf("rows is empty.")
		}
		if width > 64 || height > 64 {
			return nil, mcp.Failf("A shape can be at most 64x64 tiles.")
		}
		if i := slices.IndexFunc(rows, func(row []any) bool { return len(row) != width }); i >= 0 {
			return nil, mcp.Failf("rows[%d] has %d tiles and the widest row has %d; every row needs the same number (use 0 for tiles that do not block).", i, len(rows[i]), width)
		}
		var tiles []int
		for y, row := range rows {
			for x, value := range row {
				id := -1
				switch v := value.(type) {
				case float64:
					if v == math.Trunc(v) {
						id = int(v)
					}
				case string:
					for k, name := range mcpShapeTypes {
						if strings.EqualFold(name, v) {
							id = k
						}
					}
				}
				if _, ok := mcpShapeTypes[id]; !ok {
					return nil, mcp.Failf(`rows[%d][%d] is "%v", which is not a tile type. Types: %s.`, y, x, value, mcpShapeLegend())
				}
				tiles = append(tiles, id)
			}
		}
		a.mcpShowShape(width, height, tiles)
		return map[string]any{"width": width, "height": height, "code": mcpShapeCode(width, height, tiles, args.Str("style"), args.Int("indent"))}, nil
	})
	r.Tool("setshape_parse", func(args mcp.Args) (any, error) {
		m := mcpShapeRe.FindStringSubmatch(args.Str("code"))
		if m == nil {
			return nil, mcp.Failf("No setshape2 statement found. It looks like `setshape2(2,2,{22,22,22,22});` (GS2) or `setshape2 2,2,{22,22,22,22};` (GS1).")
		}
		width, _ := strconv.Atoi(m[1])
		height, _ := strconv.Atoi(m[2])
		var tiles []int
		for _, v := range mcpNumberRe.FindAllString(m[3], -1) {
			n, _ := strconv.Atoi(v)
			tiles = append(tiles, n)
		}
		if width < 1 || height < 1 || width > 1024 || height > 1024 || len(tiles) != width*height {
			return nil, mcp.Failf("The setshape2 statement says %dx%d (%d tiles) but lists %d.", width, height, width*height, len(tiles))
		}
		a.mcpShowShape(width, height, tiles)
		return map[string]any{"width": width, "height": height, "rows": mcpShapeRows(width, tiles), "types": mcpShapeTypes}, nil
	})
	r.Tool("setshape_get", func(args mcp.Args) (any, error) {
		s := &a.tool.setshape
		width, height := 0, 0
		for i, v := range s.Tiles {
			if v > 0 && s.W > 0 {
				width, height = max(width, i%s.W+1), max(height, i/s.W+1)
			}
		}
		if width == 0 {
			return map[string]any{"empty": true, "note": "Nothing is painted in the Setshape2 editor."}, nil
		}
		var tiles []int
		for row := range height {
			tiles = append(tiles, s.Tiles[row*s.W:row*s.W+width]...)
		}
		out := map[string]any{"width": width, "height": height, "rows": mcpShapeRows(width, tiles), "code": mcpShapeCode(width, height, tiles, args.Str("style"), 0)}
		if s.imported != nil && s.BGName != "" {
			out["image"] = s.BGName
		}
		return out, nil
	})
	r.Tool("setshape_setimgpart", func(args mcp.Args) (any, error) {
		name := args.Str("image")
		if strings.ContainsAny(name, "\"\\\r\n") {
			return nil, mcp.Failf("The image name cannot contain a double quote, a backslash or a line break.")
		}
		format := "setimgpart(\"%s\", %d, %d, %d, %d);"
		if args.Str("style") == "gs1" {
			format = "setimgpart %s,%d,%d,%d,%d;"
		}
		return map[string]any{"code": fmt.Sprintf(format, name, args.Int("x"), args.Int("y"), args.Int("width"), args.Int("height"))}, nil
	})
}
