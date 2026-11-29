//go:build !js

package app

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/mcp"
)

const mcpWalkLegend = ". walkable, # blocking, : throw-through (blocks walking; thrown things pass over), ~ water, w shallow water, s swamp, S lava swamp, L lava, ! hurt, c chair, B/b bed, j jumping, o hole, N blocking NPC"

var mcpWalkChars = map[int]string{0: ".", 2: "!", 3: "c", 4: "B", 5: "b", 6: "s", 7: "S", 8: "w", 9: "o", 10: "o", 11: "~", 12: "L", 20: ":", 21: "j", 22: "#"}

// mcpRegion reads x, y, width and height, defaulting the size to the rest of the target, and checks they fit.
func mcpRegion(t *mcpTarget, args mcp.Args) (x, y, w, h int, err error) {
	x, y = args.Int("x"), args.Int("y")
	w, h = args.IntOr("width", t.w-x), args.IntOr("height", t.h-y)
	return x, y, w, h, mcpCheckRegion(t, x, y, w, h)
}

func mcpCheckRegion(t *mcpTarget, x, y, w, h int) error {
	size := fmt.Sprintf("%s, which is %dx%d tiles (x 0-%d, y 0-%d).", t.label(), t.w, t.h, t.w-1, t.h-1)
	switch {
	case x < 0 || y < 0 || x >= t.w || y >= t.h:
		return mcp.Failf("Position x=%d y=%d is outside %s", x, y, size)
	case w < 1 || h < 1:
		return mcp.Failf("The region is empty: width and height must be at least 1.")
	case x+w > t.w || y+h > t.h:
		return mcp.Failf("The region x=%d y=%d %dx%d does not fit in %s", x, y, w, h, size)
	}
	return nil
}

func mcpTile(value any, name string) (int, error) {
	n, ok := value.(float64)
	if !ok || n != math.Trunc(n) || n < -1 || n > mcpMaxTile {
		return 0, mcp.Failf("%s must be a tile index from 0 to %d, or -1 for empty; got %v.", name, mcpMaxTile, value)
	}
	return int(n), nil
}

// mcpLayer makes sure a layer can be painted, adding layers when the level format allows more.
func mcpLayer(t *mcpTarget, layer int) error {
	lv := t.ed.Level
	switch {
	case layer < len(lv.Layers):
		return nil
	case t.ed.GMap != nil:
		return mcp.Failf("A gmap has layers 0-%d; got %d.", len(lv.Layers)-1, layer)
	case lv.SourceFormat == "graal" || lv.SourceFormat == "zelda":
		return mcp.Failf("%s is a .%s level, which only has layer 0.", t.name(), lv.SourceFormat)
	case layer >= mcpMaxLayers:
		return mcp.Failf("Levels have at most %d layers (0-%d); got %d.", mcpMaxLayers, mcpMaxLayers-1, layer)
	}
	lv.EnsureLayer(layer)
	return nil
}

func mcpHasLayer(t *mcpTarget, layer int) error {
	if layer >= len(t.ed.Level.Layers) {
		return mcp.Failf("%s has layers 0-%d; got %d.", t.label(), len(t.ed.Level.Layers)-1, layer)
	}
	return nil
}

func mcpRows(t *mcpTarget, layer, x, y, w, h int) [][]int {
	rows := make([][]int, h)
	for row := range rows {
		rows[row] = make([]int, w)
		for column := range rows[row] {
			rows[row][column] = t.tile(layer, x+column, y+row)
		}
	}
	return rows
}

func mcpTilesPerRow(ed *level.Editor) int {
	if ed == nil || ed.Tileset == nil {
		return levelfmt.TilesPerRow
	}
	return max(1, ed.Tileset.Bounds().Dx()/16)
}

func mcpGraalID(tile, columns int) int {
	column := tile % columns
	return column/16*512 + column%16 + tile/columns*16
}

func mcpDescribeTile(tile, table, columns int) map[string]any {
	id := mcpGraalID(tile, columns)
	name := level.TileTypeNames[level.TileType(id, table)]
	if name == "" {
		name = "normal"
	}
	return map[string]any{"tile": tile, "column": tile % columns, "row": tile / columns, "graal_id": id, "type": name}
}

func mcpCommonTile(t *mcpTarget, layer int) int {
	counts := map[int]int{}
	best, most := -1, 0
	for y := range t.h {
		for x := range t.w {
			tile := t.tile(layer, x, y)
			if counts[tile]++; counts[tile] > most {
				best, most = tile, counts[tile]
			}
		}
	}
	return best
}

func (a *App) registerTileTools(r *mcp.Registry) {
	r.Tool("level_get_tiles", func(args mcp.Args) (any, error) {
		t, err := a.mcpResolve(args.Str("level"))
		if err != nil {
			return nil, err
		}
		x, y, w, h, err := mcpRegion(t, args)
		if err != nil {
			return nil, err
		}
		layer := args.Int("layer")
		if err := mcpHasLayer(t, layer); err != nil {
			return nil, err
		}
		return map[string]any{"level": t.label(), "layer": layer, "x": x, "y": y, "width": w, "height": h, "tiles": mcpRows(t, layer, x, y, w, h)}, nil
	})
	r.Tool("level_set_tiles", func(args mcp.Args) (any, error) {
		t, err := a.mcpUse(args.Str("level"))
		if err != nil {
			return nil, err
		}
		rows := args.List("tiles")
		x, y, w, h := args.Int("x"), args.Int("y"), 0, len(rows)
		for _, row := range rows {
			cells, _ := row.([]any)
			w = max(w, len(cells))
		}
		if err := mcpCheckRegion(t, x, y, w, h); err != nil {
			return nil, err
		}
		type cell struct{ x, y, tile int }
		var cells []cell
		for rowIndex, row := range rows {
			line, _ := row.([]any)
			for column, value := range line {
				if value == nil {
					continue
				}
				tile, err := mcpTile(value, fmt.Sprintf("tiles[%d][%d]", rowIndex, column))
				if err != nil {
					return nil, err
				}
				cells = append(cells, cell{t.ox + x + column, t.oy + y + rowIndex, tile})
			}
		}
		layer := args.Int("layer")
		if err := mcpLayer(t, layer); err != nil {
			return nil, err
		}
		t.ed.Snapshot()
		for _, c := range cells {
			t.ed.Level.SetTile(layer, c.x, c.y, c.tile)
		}
		a.mcpCommit(t, false)
		return map[string]any{"level": t.label(), "layer": layer, "x": x, "y": y, "width": w, "height": h, "tiles_written": len(cells)}, nil
	})
	r.Tool("level_fill_rect", func(args mcp.Args) (any, error) {
		t, err := a.mcpUse(args.Str("level"))
		if err != nil {
			return nil, err
		}
		x, y, w, h, err := mcpRegion(t, args)
		if err != nil {
			return nil, err
		}
		given := 0
		for _, key := range []string{"tile", "pattern", "tile_object"} {
			if args.Has(key) {
				given++
			}
		}
		if given != 1 {
			return nil, mcp.Failf("Give exactly one of tile, pattern or tile_object.")
		}
		var pattern [][]int
		switch {
		case args.Has("tile_object"):
			found, err := a.mcpTileObject(args.Str("tile_object"), "")
			if err != nil {
				return nil, err
			}
			pattern = found.object.Tiles
		case args.Has("tile"):
			pattern = [][]int{{args.Int("tile")}}
		default:
			if err := args.Decode("pattern", &pattern); err != nil {
				return nil, mcp.Failf("pattern must be rows of tile indices.")
			}
		}
		if len(pattern) == 0 || slices.ContainsFunc(pattern, func(row []int) bool { return len(row) == 0 }) {
			return nil, mcp.Failf("The pattern is empty: every row needs at least one tile.")
		}
		for rowIndex, row := range pattern {
			for column, value := range row {
				if _, err := mcpTile(float64(value), fmt.Sprintf("pattern[%d][%d]", rowIndex, column)); err != nil {
					return nil, err
				}
			}
		}
		layer := args.Int("layer")
		if err := mcpLayer(t, layer); err != nil {
			return nil, err
		}
		t.ed.Snapshot()
		for row := range h {
			source := pattern[row%len(pattern)]
			for column := range w {
				if value := source[column%len(source)]; value >= 0 || !args.Has("tile_object") {
					t.ed.Level.SetTile(layer, t.ox+x+column, t.oy+y+row, value)
				}
			}
		}
		a.mcpCommit(t, false)
		return map[string]any{"level": t.label(), "layer": layer, "x": x, "y": y, "width": w, "height": h}, nil
	})
	r.Tool("level_copy_region", func(args mcp.Args) (any, error) {
		source, err := a.mcpResolve(args.Str("from_level"))
		if err != nil {
			return nil, err
		}
		to := args.Str("to_level")
		if !args.Has("to_level") {
			to = args.Str("from_level")
		}
		t, err := a.mcpUse(to)
		if err != nil {
			return nil, err
		}
		x, y, w, h, tx, ty := args.Int("x"), args.Int("y"), args.Int("width"), args.Int("height"), args.Int("to_x"), args.Int("to_y")
		if err := mcpCheckRegion(source, x, y, w, h); err != nil {
			return nil, err
		}
		if err := mcpCheckRegion(t, tx, ty, w, h); err != nil {
			return nil, err
		}
		var layers []int
		if args.Has("layers") {
			if err := args.Decode("layers", &layers); err != nil {
				return nil, mcp.Failf("layers must be a list of layer numbers.")
			}
		} else {
			for layer := range source.ed.Level.Layers {
				layers = append(layers, layer)
			}
		}
		copied := map[int][][]int{}
		for _, layer := range layers {
			if layer >= len(source.ed.Level.Layers) {
				return nil, mcp.Failf("%s has no layer %d.", source.label(), layer)
			}
			copied[layer] = mcpRows(source, layer, x, y, w, h)
		}
		var objects []levelfmt.Object
		if args.Bool("include_objects") {
			for _, o := range source.ed.Level.Objects {
				if o.X >= float64(source.ox+x) && o.X < float64(source.ox+x+w) && o.Y >= float64(source.oy+y) && o.Y < float64(source.oy+y+h) {
					o.X, o.Y, o.ID = o.X-float64(source.ox+x)+float64(t.ox+tx), o.Y-float64(source.oy+y)+float64(t.oy+ty), ""
					objects = append(objects, o)
				}
			}
		}
		for _, layer := range layers {
			if err := mcpLayer(t, layer); err != nil {
				return nil, err
			}
		}
		t.ed.Snapshot()
		for _, layer := range layers {
			for row, line := range copied[layer] {
				for column, tile := range line {
					if tile >= 0 || !args.Bool("skip_empty") && layer != 0 {
						t.ed.Level.SetTile(layer, t.ox+tx+column, t.oy+ty+row, tile)
					}
				}
			}
		}
		for _, o := range objects {
			t.ed.Level.AddObject(o)
		}
		a.mcpCommit(t, len(objects) > 0)
		return map[string]any{"from": source.label(), "to": t.label(), "width": w, "height": h, "layers": layers, "objects_copied": len(objects)}, nil
	})
	r.Tool("level_get_tile_info", func(args mcp.Args) (any, error) {
		position := args.Has("x") || args.Has("y")
		if args.Has("tiles") {
			if position {
				return nil, mcp.Failf("Give either tiles, or x and y, not both.")
			}
			var tiles []int
			if err := args.Decode("tiles", &tiles); err != nil {
				return nil, mcp.Failf("tiles must be a list of tile indices.")
			}
			table, columns := 0, levelfmt.TilesPerRow
			if len(a.mcpLevels()) > 0 {
				t, err := a.mcpResolve(args.Str("level"))
				if err != nil {
					return nil, err
				}
				table, columns = t.ed.Level.TilesetType, mcpTilesPerRow(t.ed)
			}
			out := []map[string]any{}
			for _, tile := range tiles {
				out = append(out, mcpDescribeTile(tile, table, columns))
			}
			return map[string]any{"tiles": out}, nil
		}
		if !args.Has("x") || !args.Has("y") {
			return nil, mcp.Failf("Give tiles, or x and y.")
		}
		t, err := a.mcpResolve(args.Str("level"))
		if err != nil {
			return nil, err
		}
		x, y := args.Int("x"), args.Int("y")
		if err := mcpCheckRegion(t, x, y, 1, 1); err != nil {
			return nil, err
		}
		layers := []map[string]any{}
		for layer := range t.ed.Level.Layers {
			info := map[string]any{"tile": -1}
			if tile := t.tile(layer, x, y); tile >= 0 {
				info = mcpDescribeTile(tile, t.ed.Level.TilesetType, mcpTilesPerRow(t.ed))
			}
			info["layer"] = layer
			layers = append(layers, info)
		}
		a.mcpObjectIDs(t.ed.Level)
		objects := []map[string]any{}
		for _, o := range t.ed.Level.Objects {
			if int(math.Floor(o.X)) == t.ox+x && int(math.Floor(o.Y)) == t.oy+y {
				objects = append(objects, mcpDescribeObject(t, o, false))
			}
		}
		return map[string]any{"level": t.label(), "x": x, "y": y, "layers": layers, "objects": objects}, nil
	})
	r.Tool("level_get_walkability", func(args mcp.Args) (any, error) {
		t, err := a.mcpUse(args.Str("level"))
		if err != nil {
			return nil, err
		}
		x, y, w, h, err := mcpRegion(t, args)
		if err != nil {
			return nil, err
		}
		if w*h > 128*128 {
			return nil, mcp.Failf("That is %dx%d tiles; ask for at most 128x128 at a time.", w, h)
		}
		blockers := map[[2]int]bool{}
		for _, o := range t.ed.Level.Objects {
			if o.Type != levelfmt.ObjNPC || !t.holds(o) || o.Image == "" && !strings.Contains(strings.ToLower(o.Code), "setshape") {
				continue
			}
			size := level.NPCImageSize(o)
			for dy := range max(1, int(math.Round(float64(size.Y)/16))) {
				for dx := range max(1, int(math.Round(float64(size.X)/16))) {
					blockers[[2]int{int(math.Floor(o.X)) + dx, int(math.Floor(o.Y)) + dy}] = true
				}
			}
		}
		rows := make([]string, h)
		for row := range rows {
			var line strings.Builder
			for column := range w {
				tx, ty := t.ox+x+column, t.oy+y+row
				kind := t.ed.TileTypeAt(float64(tx*16+8), float64(ty*16+8))
				switch {
				case blockers[[2]int{tx, ty}] && kind != 22 && kind != 20:
					line.WriteString("N")
				case mcpWalkChars[kind] != "":
					line.WriteString(mcpWalkChars[kind])
				default:
					line.WriteString("?")
				}
			}
			rows[row] = line.String()
		}
		return map[string]any{"level": t.label(), "x": x, "y": y, "width": w, "height": h, "legend": mcpWalkLegend, "note": "Row 0 of `rows` is tile row y; character 0 of each row is tile column x. A player takes up 2x2 tiles, so it needs a 2x2 walkable block to stand in and passages 2 tiles wide.", "rows": rows}, nil
	})
	r.Tool("level_set_layers", func(args mcp.Args) (any, error) {
		t, err := a.mcpUse(args.Str("level"))
		if err != nil {
			return nil, err
		}
		ed, lv, action, layer, to := t.ed, t.ed.Level, args.Str("action"), args.IntOr("layer", -1), args.IntOr("to", -1)
		warning := ""
		if action == "add" {
			if err := mcpLayer(t, len(lv.Layers)); err != nil {
				return nil, err
			}
			a.mcpCommit(t, false)
		} else {
			if layer < 0 || layer >= len(lv.Layers) {
				return nil, mcp.Failf("Give a layer from 0 to %d.", len(lv.Layers)-1)
			}
			switch action {
			case "move":
				switch {
				case lv.SourceFormat == "graal" || lv.SourceFormat == "zelda":
					return nil, mcp.Failf("%s is a .%s level, which has a single layer.", t.label(), lv.SourceFormat)
				case to < 0 || to >= len(lv.Layers) || to == layer:
					return nil, mcp.Failf("Give to: a position from 0 to %d other than %d.", len(lv.Layers)-1, layer)
				case (layer == 0 || to == 0) && ed.GMap != nil && ed.GMap.HasTerrain:
					return nil, mcp.Failf("In a gmap with heightmap terrain the ground layer is drawn by the terrain and cannot be moved.")
				}
				ed.ClearHistory()
				moved, visible := lv.Layers[layer], ed.Visible
				lv.Layers = slices.Insert(slices.Delete(lv.Layers, layer, layer+1), to, moved)
				copy(ed.Visible[:], slices.Insert(slices.Delete(slices.Clone(visible[:]), layer, layer+1), to, visible[layer]))
				if layer == 0 || to == 0 {
					warning = "The ground layer changed. Empty tiles on layer 0 are drawn and saved as tile 0, so holes in the layer that is now the ground become solid."
				}
				a.mcpCommit(t, false)
			case "remove":
				if ed.GMap != nil {
					return nil, mcp.Failf("A gmap always has three layers.")
				}
				if layer == 0 {
					return nil, mcp.Failf("Layer 0 is the ground and cannot be removed. To clear it, fill it with level_fill_rect.")
				}
				ed.ClearHistory()
				lv.Layers = slices.Delete(lv.Layers, layer, layer+1)
				copy(ed.Visible[:], append(slices.Delete(slices.Clone(ed.Visible[:]), layer, layer+1), true))
				ed.Layer = min(ed.Layer, len(lv.Layers)-1)
				a.mcpCommit(t, false)
			default:
				if layer < len(ed.Visible) {
					ed.Visible[layer] = action == "show"
				}
				ed.Touch()
			}
		}
		layers := []map[string]any{}
		for i := range lv.Layers {
			layers = append(layers, map[string]any{"layer": i, "visible": i >= len(ed.Visible) || ed.Visible[i]})
		}
		result := map[string]any{"level": t.label(), "layers": layers}
		if warning != "" {
			result["warning"] = warning
		}
		return result, nil
	})
}
