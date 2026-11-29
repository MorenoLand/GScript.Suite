//go:build !js

package app

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"golang.org/x/image/draw"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/mcp"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

// mcpPaint draws UI operations into an offscreen image of the given size.
func (a *App) mcpPaint(size image.Point, paint func(*ui.Context)) (*image.RGBA, error) {
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		return nil, mcp.Failf("The picture could not be drawn: %v", err)
	}
	defer w.Release()
	var ops op.Ops
	paint(&ui.Context{Gtx: layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size), Now: a.lastFrame}, Th: a.theme, Metrics: a.metrics, Fonts: a.fonts, Invalidate: func() {}})
	if err := w.Frame(&ops); err != nil {
		return nil, mcp.Failf("The picture could not be drawn: %v", err)
	}
	img := image.NewRGBA(image.Rectangle{Max: size})
	return img, w.Screenshot(img)
}

// mcpWithGrid frames an image with tile coordinates along its top and left edges.
func (a *App) mcpWithGrid(source *image.RGBA, area image.Rectangle, pixelsPerTile float64, step, dividers int) (*image.RGBA, error) {
	const margin = 22
	size := source.Bounds().Size().Add(image.Pt(margin, margin))
	return a.mcpPaint(size, func(c *ui.Context) {
		ui.Fill(c.Ops(), image.Rectangle{Max: size}, color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 255})
		ui.DrawImage(c.Ops(), source, image.Rectangle{Min: image.Pt(margin, margin), Max: size}, true)
		style := func(n int) (color.NRGBA, color.NRGBA) {
			if dividers > 0 && n%dividers == 0 {
				return color.NRGBA{R: 255, G: 255, A: 230}, color.NRGBA{R: 255, G: 255, A: 255}
			}
			return color.NRGBA{R: 255, G: 255, B: 255, A: 71}, color.NRGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 255}
		}
		for column := (area.Min.X + step - 1) / step * step; column <= area.Max.X; column += step {
			line, text := style(column)
			x := margin + int(math.Round(float64(column-area.Min.X)*pixelsPerTile))
			ui.Fill(c.Ops(), image.Rect(x, margin-4, x+1, size.Y), line)
			if column < area.Max.X {
				c.Text(image.Rect(x+2, 4, x+60, margin), strconv.Itoa(column), unit.Sp(10), text, ui.AlignStart)
			}
		}
		for row := (area.Min.Y + step - 1) / step * step; row <= area.Max.Y; row += step {
			line, text := style(row)
			y := margin + int(math.Round(float64(row-area.Min.Y)*pixelsPerTile))
			ui.Fill(c.Ops(), image.Rect(margin-4, y, size.X, y+1), line)
			if row < area.Max.Y {
				c.Text(image.Rect(0, y+1, margin-2, y+15), strconv.Itoa(row), unit.Sp(10), text, ui.AlignEnd)
			}
		}
	})
}

// mcpRender draws a tile region of a level, one member-sized chunk at a time.
func (a *App) mcpRender(ed *level.Editor, region image.Rectangle, pixelsPerTile float64, opt level.RenderOptions, layers []int) (*image.RGBA, error) {
	at := func(v int) int { return int(math.Round(float64(v) * pixelsPerTile)) }
	out := image.NewRGBA(image.Rect(0, 0, max(1, at(region.Dx())), max(1, at(region.Dy()))))
	for cy := region.Min.Y; cy < region.Max.Y; cy += level.MemberSize {
		for cx := region.Min.X; cx < region.Max.X; cx += level.MemberSize {
			w, h := min(level.MemberSize, region.Max.X-cx), min(level.MemberSize, region.Max.Y-cy)
			view := ed.View(-cx*16, -cy*16, layers)
			chunk, err := a.mcpPaint(image.Pt(w*16, h*16), func(c *ui.Context) { level.Render(c, image.Rect(0, 0, w*16, h*16), view, opt) })
			if err != nil {
				return nil, err
			}
			scaler := draw.Scaler(draw.ApproxBiLinear)
			if pixelsPerTile >= 16 {
				scaler = draw.NearestNeighbor
			}
			x, y := at(cx-region.Min.X), at(cy-region.Min.Y)
			scaler.Scale(out, image.Rect(x, y, at(cx-region.Min.X+w), at(cy-region.Min.Y+h)), chunk, chunk.Bounds(), draw.Src, nil)
		}
	}
	return out, nil
}

func (a *App) mcpShoot(args mcp.Args, grid bool) (map[string]any, *image.RGBA, error) {
	t, err := a.mcpUse(args.Str("level"))
	if err != nil {
		return nil, nil, err
	}
	x, y, w, h, err := mcpRegion(t, args)
	if err != nil {
		return nil, nil, err
	}
	var layers []int
	if args.Has("layers") {
		if err := args.Decode("layers", &layers); err != nil {
			return nil, nil, mcp.Failf("layers must be a list of layer numbers.")
		}
		for _, layer := range layers {
			if err := mcpHasLayer(t, layer); err != nil {
				return nil, nil, err
			}
		}
		layers = append([]int{}, layers...)
	}
	pixelsPerTile := math.Min(16, math.Floor(float64(args.IntOr("max_size", 1024))/float64(max(w, h))*100)/100)
	objects := args.BoolOr("objects", true)
	show := func(key string) bool { return args.BoolOr(key, objects) }
	opt := level.RenderOptions{ShowNPCs: show("show_npcs"), HideCharacters: !show("show_characters"), ShowSigns: show("show_signs"), ShowLinks: show("show_links"), HideChests: !show("show_chests"), ShowPlaceholders: a.showPlaceholders, NickSize: a.nickFontSize, ChatSize: a.chatFontSize, Void: color.NRGBA{A: 255}}
	img, err := a.mcpRender(t.ed, image.Rect(t.ox+x, t.oy+y, t.ox+x+w, t.oy+y+h), pixelsPerTile, opt, layers)
	if err != nil {
		return nil, nil, err
	}
	if grid = args.BoolOr("grid", grid); grid {
		step := 64
		for _, s := range []int{1, 2, 4, 8, 16, 32} {
			if float64(s)*pixelsPerTile >= 28 {
				step = s
				break
			}
		}
		dividers := 0
		if t.w > level.MemberSize || t.h > level.MemberSize {
			dividers = level.MemberSize
		}
		if img, err = a.mcpWithGrid(img, image.Rect(x, y, x+w, y+h), pixelsPerTile, step, dividers); err != nil {
			return nil, nil, err
		}
	}
	meta := map[string]any{"level": t.label(), "x": x, "y": y, "width": w, "height": h, "pixels_per_tile": pixelsPerTile, "image": fmt.Sprintf("%dx%d", img.Bounds().Dx(), img.Bounds().Dy())}
	if grid && t.ed.GMap != nil && t.member < 0 {
		meta["note"] = "Yellow lines separate member levels (64x64 tiles each). Pass a member name or a smaller region for detail."
	}
	if t.warning != "" {
		meta["warning"] = t.warning
	}
	return meta, img, nil
}

func (a *App) registerLevelImageTools(r *mcp.Registry) {
	r.Tool("level_screenshot", func(args mcp.Args) (any, error) {
		meta, img, err := a.mcpShoot(args, true)
		if err != nil {
			return nil, err
		}
		return mcp.Parts(meta, mcpPicture(img)), nil
	})
	r.Tool("level_export_image", func(args mcp.Args) (any, error) {
		target, err := mcpAbsolute(args.Str("path"), "path")
		if err != nil {
			return nil, err
		}
		if !strings.EqualFold(filepath.Ext(target), ".png") {
			return nil, mcp.Failf("path must end in .png, got %q.", filepath.Base(target))
		}
		meta, img, err := a.mcpShoot(args, false)
		if err != nil {
			return nil, err
		}
		if meta["saved"], err = mcpSavePNG(img, target); err != nil {
			return nil, err
		}
		return mcp.Parts(meta, mcpPicture(img)), nil
	})
	r.Tool("level_view_tileset", func(args mcp.Args) (any, error) {
		var source image.Image
		name := "pics1.png"
		if len(a.mcpLevels()) > 0 {
			t, err := a.mcpResolve(args.Str("level"))
			if err != nil {
				return nil, err
			}
			source, name = t.ed.Tileset, mcpDefault(t.ed.TilesetName, name)
		}
		if source == nil {
			img, err := assets.Image("images/pics1.png")
			if err != nil {
				return nil, err
			}
			source = img
		}
		column, row, scale := args.Int("column"), args.Int("row"), args.IntOr("scale", 2)
		total, totalRows := source.Bounds().Dx()/16, source.Bounds().Dy()/16
		columns, rows := min(args.IntOr("columns", 32), total-column), min(args.IntOr("rows", 32), totalRows-row)
		if columns < 1 || rows < 1 {
			return nil, mcp.Failf("%s has %d columns and %d rows of tiles.", name, total, totalRows)
		}
		crop := image.NewRGBA(image.Rect(0, 0, columns*16, rows*16))
		draw.Draw(crop, crop.Bounds(), source, source.Bounds().Min.Add(image.Pt(column*16, row*16)), draw.Src)
		step := 1
		if columns > 48 || rows > 48 {
			step = 8
		} else if columns > 16 || rows > 16 {
			step = 4
		}
		framed, err := a.mcpWithGrid(mcpResize(crop, float64(scale), false, color.NRGBA{R: 0x20, G: 0x20, B: 0x20, A: 255}), image.Rect(column, row, column+columns, row+rows), float64(16*scale), step, 0)
		if err != nil {
			return nil, err
		}
		return mcp.Parts(map[string]any{"tileset": name, "columns": total, "rows": totalRows, "showing": map[string]any{"column": column, "row": row, "columns": columns, "rows": rows}, "tile_index": fmt.Sprintf("row * %d + column", total), "pixels_per_tile": 16 * scale}, mcpPicture(framed)), nil
	})
}
