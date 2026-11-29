//go:build !js

package app

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/fsutil"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/mcp"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

var mcpSheetBack = color.NRGBA{R: 0x1b, G: 0x1b, B: 0x1b, A: 255}

func mcpBackground(value string) (color.NRGBA, error) {
	switch value {
	case "transparent":
		return color.NRGBA{}, nil
	case "canvas":
		return color.NRGBA{G: 0x64, A: 255}, nil
	}
	if parsed, ok := parseHexColor(value); ok && strings.HasPrefix(value, "#") {
		return color.NRGBAModel.Convert(parsed).(color.NRGBA), nil
	}
	return color.NRGBA{}, mcp.Failf(`background must be "transparent", "canvas" or a colour like "#3c8c3c".`)
}

func mcpDirList(an *gani.Animation, direction string) []int {
	if an.SingleDir {
		return []int{0}
	}
	if i := slices.Index(mcpDirections, direction); i >= 0 {
		return []int{i}
	}
	return []int{0, 1, 2, 3}
}

func mcpDirLabel(an *gani.Animation, dir int) string {
	if an.SingleDir {
		return "all"
	}
	return mcpDirections[dir]
}

func mcpExportBounds(an *gani.Animation, dirs []int) (union image.Rectangle) {
	for i := range an.Frames {
		for _, dir := range dirs {
			_, bounds := gani.RenderFrame(an, i, dir, 1)
			union = union.Union(bounds)
		}
	}
	if union.Empty() {
		return image.Rect(-16, -16, 16, 16)
	}
	return union
}

func mcpGaniCell(an *gani.Animation, frame, dir int, bounds image.Rectangle, scale, padding int, fill color.NRGBA) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, bounds.Dx()*scale+padding*2, bounds.Dy()*scale+padding*2))
	draw.Draw(out, out.Bounds(), image.NewUniform(fill), image.Point{}, draw.Src)
	img, box := gani.RenderFrame(an, frame, dir, scale)
	if !box.Empty() {
		draw.Draw(out, img.Bounds().Add(box.Min.Sub(bounds.Min).Mul(scale).Add(image.Pt(padding, padding))), img, image.Point{}, draw.Over)
	}
	return out
}

func mcpOutputPath(args mcp.Args) (string, error) {
	target := args.Str("path")
	if !filepath.IsAbs(target) {
		return "", mcp.Failf("path must be an absolute path.")
	}
	return filepath.Clean(target), nil
}

func mcpWrite(target string, data []byte) error {
	if err := fsutil.WriteFile(target, data); err != nil {
		return mcp.Failf("Could not write %s: %s", target, err.Error())
	}
	return nil
}

func mcpWithMissing(out map[string]any, an *gani.Animation) map[string]any {
	if missing := mcpMissingImages(an); len(missing) > 0 {
		out["missing_images"] = missing
	}
	return out
}

func (a *App) registerGaniOutputTools(r *mcp.Registry) {
	a.registerMovieTools(r)
	tool := func(name string, run func(*Doc, mcp.Args) (any, error)) {
		r.Tool(name, func(args mcp.Args) (any, error) {
			d, err := a.mcpGaniDoc(args)
			if err != nil {
				return nil, err
			}
			return run(d, args)
		})
	}
	tool("gani_render", func(d *Doc, args mcp.Args) (any, error) {
		an, frame := d.Gani, args.Int("frame")
		if err := mcpNotMovie(d, "is not drawn frame by direction"); err != nil {
			return nil, err
		}
		if err := mcpFrameRange(d, frame); err != nil {
			return nil, err
		}
		fill, err := mcpBackground(mcpDefault(args.Str("background"), "#3c8c3c"))
		if err != nil {
			return nil, err
		}
		dir := mcpDirList(an, mcpDefault(args.Str("direction"), "down"))[0]
		img := mcpGaniCell(an, frame, dir, mcpExportBounds(an, mcpDirList(an, "all")), args.IntOr("scale", 4), 8, fill)
		meta := map[string]any{"gani": mcpGaniName(d), "frame": frame, "direction": mcpDirLabel(an, dir), "duration_ms": an.Frames[frame].Duration, "image": fmt.Sprintf("%dx%d", img.Bounds().Dx(), img.Bounds().Dy())}
		return mcp.Parts(mcpWithMissing(meta, an), mcpPicture(img)), nil
	})
	tool("gani_render_sheet", func(d *Doc, args mcp.Args) (any, error) {
		an, from := d.Gani, args.Int("from")
		if err := mcpNotMovie(d, "is not drawn frame by direction"); err != nil {
			return nil, err
		}
		if err := mcpFrameRange(d, from); err != nil {
			return nil, err
		}
		fill, err := mcpBackground(mcpDefault(args.Str("background"), "#3c8c3c"))
		if err != nil {
			return nil, err
		}
		const padding, header, labels, gap = 4, 30, 46, 2
		dirs, count := mcpDirList(an, mcpDefault(args.Str("direction"), "all")), min(args.IntOr("count", 16), len(an.Frames)-from)
		bounds := mcpExportBounds(an, dirs)
		scale := args.IntOr("scale", max(1, min(4, (1600-labels)/count/(bounds.Dx()+4), 1200/len(dirs)/(bounds.Dy()+4))))
		cell := image.Pt(bounds.Dx()*scale+padding*2, bounds.Dy()*scale+padding*2)
		size := image.Pt(max(1, labels+count*(cell.X+gap)), header+len(dirs)*(cell.Y+gap))
		if size.X > 8000 || size.Y > 8000 {
			return nil, mcp.Failf("That sheet would be %dx%d pixels. Lower scale or count.", size.X, size.Y)
		}
		sheet, err := a.mcpPaint(size, func(c *ui.Context) {
			ui.Fill(c.Ops(), image.Rectangle{Max: size}, mcpSheetBack)
			for column := range count {
				x, index := labels+column*(cell.X+gap), from+column
				c.Text(image.Rect(x, 2, x+cell.X, 16), fmt.Sprintf("#%d", index), unit.Sp(11), color.NRGBA{R: 255, G: 255, B: 255, A: 255}, ui.AlignCenter)
				c.Text(image.Rect(x, 15, x+cell.X, header), fmt.Sprintf("%dms", an.Frames[index].Duration), unit.Sp(11), color.NRGBA{R: 0x99, G: 0xcc, B: 0x99, A: 255}, ui.AlignCenter)
				for row, dir := range dirs {
					at := image.Rectangle{Max: cell}.Add(image.Pt(x, header+row*(cell.Y+gap)))
					if fill.A == 0 {
						ui.Fill(c.Ops(), at, color.NRGBA{R: 0x33, G: 0x33, B: 0x33, A: 255})
					}
					ui.DrawImage(c.Ops(), mcpGaniCell(an, index, dir, bounds, scale, padding, fill), at, true)
				}
			}
			for row, dir := range dirs {
				y := header + row*(cell.Y+gap) + cell.Y/2
				c.Text(image.Rect(4, y-7, labels, y+9), mcpDirLabel(an, dir), unit.Sp(11), color.NRGBA{R: 255, G: 255, B: 255, A: 255}, ui.AlignStart)
			}
		})
		if err != nil {
			return nil, err
		}
		var rows []string
		for _, dir := range dirs {
			rows = append(rows, mcpDirLabel(an, dir))
		}
		total := 0
		for _, f := range an.Frames {
			total += f.Duration
		}
		meta := map[string]any{"gani": mcpGaniName(d), "total_frames": len(an.Frames), "showing_frames": fmt.Sprintf("%d-%d", from, from+count-1), "rows": rows, "scale": scale, "cell": fmt.Sprintf("%dx%d", cell.X, cell.Y), "loop": an.Loop, "total_duration_ms": total}
		return mcp.Parts(mcpWithMissing(meta, an), mcpPicture(sheet)), nil
	})
	tool("gani_export_gif", func(d *Doc, args mcp.Args) (any, error) {
		target, err := mcpOutputPath(args)
		if err != nil {
			return nil, err
		}
		if !strings.EqualFold(filepath.Ext(target), ".gif") {
			return nil, mcp.Failf("The export is a GIF; give a path ending in .gif, got %q.", target)
		}
		fill, err := mcpBackground(mcpDefault(args.Str("background"), "transparent"))
		if err != nil {
			return nil, err
		}
		if d.Gani.Movie {
			return a.mcpExportMovie(d, args, target, fill)
		}
		frames, delays, err := renderGaniExportFrames(d.Gani, mcpDirList(d.Gani, mcpDefault(args.Str("direction"), "down"))[0], args.IntOr("scale", 2), args.IntOr("padding", 4), fill, args.BoolOr("crop", true))
		if err != nil {
			return nil, mcp.Failf("The GIF could not be made: %s", err.Error())
		}
		data, err := encodeGanGIF(frames, delays, args.BoolOr("loop", true))
		if err != nil {
			return nil, mcp.Failf("The GIF could not be made: %s", err.Error())
		}
		if err := mcpWrite(target, data); err != nil {
			return nil, err
		}
		size := frames[0].img.Bounds()
		return mcpWithMissing(map[string]any{"gani": mcpGaniName(d), "path": filepath.ToSlash(target), "frames": len(frames), "size": fmt.Sprintf("%dx%d", size.Dx(), size.Dy()), "bytes": len(data)}, d.Gani), nil
	})
	tool("gani_export_video", func(d *Doc, args mcp.Args) (any, error) {
		target, err := mcpOutputPath(args)
		if err != nil {
			return nil, err
		}
		format := strings.TrimPrefix(strings.ToLower(filepath.Ext(target)), ".")
		if format != "mp4" && format != "webm" {
			return nil, mcp.Failf("A video is exported as .mp4 or .webm; got %q. For a GIF use gani_export_gif.", filepath.Base(target))
		}
		if d.Gani.Movie {
			return nil, mcp.Failf("Movie-mode animations are exported with gani_export_gif.")
		}
		fill, err := mcpBackground(mcpDefault(args.Str("background"), "canvas"))
		if err != nil {
			return nil, err
		}
		frames, delays, err := renderGaniExportFrames(d.Gani, mcpDirList(d.Gani, mcpDefault(args.Str("direction"), "down"))[0], args.IntOr("scale", 2), args.IntOr("padding", 4), fill, false)
		if err != nil {
			return nil, mcp.Failf("The video could not be made: %s", err.Error())
		}
		var data []byte
		if format == "mp4" {
			data, err = encodeGanMP4(d.Gani, frames, delays)
		} else {
			data, err = encodeGanWebM(frames, delays)
		}
		if err != nil {
			return nil, mcp.Failf("The %s could not be made (%s). gani_export_gif always works.", strings.ToUpper(format), err.Error())
		}
		if err := mcpWrite(target, data); err != nil {
			return nil, err
		}
		duration, sounds := 0, false
		for _, f := range d.Gani.Frames {
			duration, sounds = duration+f.Duration, sounds || len(f.Sounds) > 0
		}
		out := map[string]any{"gani": mcpGaniName(d), "path": filepath.ToSlash(target), "format": format, "frames": len(frames), "duration_ms": duration, "bytes": len(data)}
		if format == "mp4" && sounds {
			out["audio"] = "the frame sounds are mixed in when their files could be found"
		}
		return mcpWithMissing(out, d.Gani), nil
	})
	tool("gani_set_view", func(d *Doc, args mcp.Args) (any, error) {
		a.mcpActivate(d)
		gv, an := d.GV, d.Gani
		if args.Has("frame") {
			frame := args.Int("frame")
			if an.Movie {
				if frame >= an.FrameCount {
					return nil, mcp.Failf("%s has frames 0-%d; got %d.", mcpGaniName(d), an.FrameCount-1, frame)
				}
			} else if err := mcpFrameRange(d, frame); err != nil {
				return nil, err
			}
			gv.frame = frame
		}
		if i := slices.Index(mcpDirections, args.Str("direction")); i >= 0 && !an.SingleDir {
			gv.dir = i
		}
		if args.Has("playing") && args.Bool("playing") != gv.playing {
			gv.playing, gv.playStart = args.Bool("playing"), time.Now()
		}
		return map[string]any{"gani": mcpGaniName(d), "frame": int(math.Max(0, float64(gv.frame))), "direction": mcpDirLabel(an, gv.dir), "playing": gv.playing}, nil
	})
}
