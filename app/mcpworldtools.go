//go:build !js

package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/mcp"
)

const mcpMaxGmapLevels = 100

var mcpStemInvalid = regexp.MustCompile(`[^A-Za-z0-9_-]`)

type mcpTerrain struct {
	name  string
	char  byte
	color lgRGB
	note  string
}

var mcpTerrains = []mcpTerrain{{"grass", '.', lgRGB{24, 140, 24}, "open ground"}, {"trees", 'T', lgRGB{181, 239, 189}, "forest"}, {"water", '~', lgRGB{0, 0, 255}, "sea, lakes and rivers"}, {"mountains", 'M', lgRGB{128, 0, 0}, "raised cliffs"}, {"flowers", 'f', lgRGB{255, 0, 0}, "flower patches"}, {"sand", 's', lgRGB{150, 110, 0}, "sand"}, {"sand_stones", 'o', lgRGB{113, 82, 0}, "sand with small stones"}, {"big_sand_stone", 'O', lgRGB{83, 61, 0}, "sand with a big stone"}, {"swamp", '%', lgRGB{0, 106, 0}, "swamp"}, {"bushes", 'b', lgRGB{0, 66, 0}, "bushes"}, {"puddle", 'p', lgRGB{0, 255, 255}, "puddles"}, {"puddle_stone", 'P', lgRGB{0, 179, 179}, "puddle with a stone"}}

func mcpTerrainIndex(name string) (int, bool) {
	i := slices.IndexFunc(mcpTerrains, func(t mcpTerrain) bool { return t.name == name })
	return i, i >= 0
}

func mcpTerrainNames() string {
	var names []string
	for _, t := range mcpTerrains {
		names = append(names, t.name)
	}
	return strings.Join(names, ", ")
}

func mcpMemberNames(prefix string, columns, rows int, naming string, centreX, centreY int) ([][]string, error) {
	stem := prefix
	if !strings.HasSuffix(stem, "_") && !strings.HasSuffix(stem, "-") {
		stem += "_"
	}
	letter := func(v int) string { return string(rune('a' + v%26)) }
	digits := func(count int) int {
		if count > 99 {
			return 3
		} else if count > 9 {
			return 2
		}
		return 1
	}
	part := func(x, y int) string {
		if naming == "generator_lettered" {
			return letter(x/26) + letter(x) + "-" + letter(y/26) + letter(y)
		}
		out := func(v, centre int) int {
			if v >= centre {
				return v - centre
			}
			return centre - v - 1
		}
		return fmt.Sprintf("%02d-%02d", out(x+1, centreX), out(y+1, centreY))
	}
	names, seen := make([][]string, rows), map[string][2]int{}
	for row := range names {
		for column := range columns {
			var name string
			switch naming {
			case "generator_numbered", "generator_lettered":
				name = prefix + "_" + part(column, row) + ".nw"
			case "numbered":
				name = fmt.Sprintf("%s%0*d-%0*d.nw", stem, digits(10), column, digits(10), row)
			default:
				letters := letter(column)
				if columns > 26 {
					letters = letter(column/26) + letters
				}
				name = fmt.Sprintf("%s%s%0*d.nw", stem, letters, digits(rows), row+1)
			}
			if at, ok := seen[name]; ok {
				return nil, mcp.Failf("With centre %d,%d the levels at column %d, row %d and column %d, row %d would both be named %s: numbers count outwards from the centre without a sign. Use centre 1,1, or another naming.", centreX, centreY, at[0]+1, at[1]+1, column+1, row+1, name)
			}
			seen[name] = [2]int{column, row}
			names[row] = append(names[row], name)
		}
	}
	return names, nil
}

func mcpGmapText(names [][]string, tileset string) string {
	lines := []string{"GRMAP001", "WIDTH " + strconv.Itoa(len(names[0])), "HEIGHT " + strconv.Itoa(len(names))}
	if tileset != "" {
		lines = append(lines, "TILESET "+tileset)
	}
	lines = append(lines, "LEVELNAMES")
	for _, row := range names {
		lines = append(lines, `"`+strings.Join(row, `","`)+`"`)
	}
	return strings.Join(append(lines, "LEVELNAMESEND"), "\n") + "\n"
}

func mcpEdgeLinks(names [][]string, column, row int) (links []levelfmt.Object) {
	add := func(name string, x, y float64, w, h int, nx, ny string) {
		links = append(links, levelfmt.Object{Type: levelfmt.ObjLink, NextLevel: name, X: x, Y: y, Width: w, Height: h, NextX: nx, NextY: ny})
	}
	if column > 0 {
		add(names[row][column-1], 0, 0, 1, 64, "61", "playery")
	}
	if column+1 < len(names[row]) {
		add(names[row][column+1], 63, 0, 1, 64, "0", "playery")
	}
	if row > 0 {
		add(names[row-1][column], 0, 0, 64, 1, "playerx", "61")
	}
	if row+1 < len(names) {
		add(names[row+1][column], 0, 63, 64, 1, "playerx", "0")
	}
	return links
}

func (a *App) mcpGmapName(name string, columns, rows int) (string, error) {
	if columns*rows > mcpMaxGmapLevels {
		return "", mcp.Failf("A gmap of %dx%d is %d levels; this tool creates up to %d. Build larger worlds as several gmaps.", columns, rows, columns*rows, mcpMaxGmapLevels)
	}
	stem := mcpStemInvalid.ReplaceAllString(mcpStem(filepath.Base(name)), "")
	if stem == "" {
		return "", mcp.Failf("name must contain letters or digits.")
	}
	return stem, a.mcpUniqueLevelName(stem + ".gmap")
}

func mcpRefuseExisting(folder string, files []string, overwrite bool) error {
	if folder == "" || overwrite {
		return nil
	}
	var existing []string
	for _, file := range files {
		if _, err := os.Stat(filepath.Join(folder, file)); err == nil {
			existing = append(existing, file)
		}
	}
	if len(existing) > 0 {
		return mcp.Failf("These files already exist in %s: %s. Choose another name or folder, or pass overwrite: true to replace them.", folder, strings.Join(existing, ", "))
	}
	return nil
}

func mcpGmapFiles(stem string, names [][]string) []string {
	files := []string{stem + ".gmap"}
	for _, row := range names {
		files = append(files, row...)
	}
	return files
}

// mcpOpenGmap opens a gmap built in memory and saves it when a folder is given.
func (a *App) mcpOpenGmap(stem, text, folder string, member func(column, row int) *levelfmt.Level) (*mcpTarget, map[string]any, error) {
	ed, err := level.NewGMap([]byte(text), stem+".gmap", func(m level.GMapCell) *levelfmt.Level { return member(m.X, m.Y) })
	if err != nil {
		return nil, nil, mcp.Failf("The gmap could not be built: %v", err)
	}
	ed.Name = stem + ".gmap"
	t, err := a.mcpAddLevel(ed)
	if err != nil {
		return nil, nil, err
	}
	if folder == "" {
		return t, map[string]any{"saved": false, "note": "The gmap is open but not on disk yet. Save it with level_save and a path ending in .gmap."}, nil
	}
	written, err := a.mcpWriteLevel(t.doc, filepath.Join(folder, stem+".gmap"))
	if err != nil {
		return nil, nil, err
	}
	return t, map[string]any{"saved": true, "result": map[string]any{"saved": stem + ".gmap", "folder": mcpSlash(folder), "files": written}}, nil
}

type mcpNewGmap struct {
	stem, folder     string
	names            [][]string
	columns, rows    int
	edges, overwrite bool
}

func (a *App) mcpNewGmapArgs(args mcp.Args) (g mcpNewGmap, err error) {
	g.columns, g.rows, g.folder, g.edges, g.overwrite = args.Int("columns"), args.Int("rows"), args.Str("folder"), args.Bool("edge_links"), args.Bool("overwrite")
	if g.stem, err = a.mcpGmapName(args.Str("name"), g.columns, g.rows); err != nil {
		return g, err
	}
	if g.folder != "" {
		if g.folder, err = mcpAbsolute(g.folder, "folder"); err != nil {
			return g, err
		}
	}
	g.names, err = mcpMemberNames(g.stem, g.columns, g.rows, args.Str("naming"), args.IntOr("center_x", 1), args.IntOr("center_y", 1))
	return g, err
}

func mcpReadNW(path string) (*levelfmt.Level, []byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, mcp.Failf("No such file: %s", path)
	}
	if !bytes.HasPrefix(data, []byte("GLEVNW01")) {
		return nil, nil, mcp.Failf("%s is not a .nw level: it does not start with GLEVNW01.", filepath.Base(path))
	}
	lv, err := levelfmt.DecodeNW(data)
	if err != nil {
		return nil, nil, mcp.Failf("%s could not be read: %v", filepath.Base(path), err)
	}
	return lv, data, nil
}

func mcpTerrainCells(w, h int, args mcp.Args, rows []string) ([]int, error) {
	base, ok := mcpTerrainIndex(mcpDefault(args.Str("base"), "grass"))
	if !ok {
		return nil, mcp.Failf("base %q is not a terrain. Terrains: %s.", args.Str("base"), mcpTerrainNames())
	}
	scale := args.IntOr("scale", 4)
	cells := make([]int, w*h)
	for i := range cells {
		cells[i] = base
	}
	if rows != nil {
		if len(rows) != h/scale {
			return nil, mcp.Failf("map has %d rows; a %dx%d-tile world at scale %d needs %d rows of %d characters.", len(rows), w, h, scale, h/scale, w/scale)
		}
		for row, line := range rows {
			if len(line) != w/scale {
				return nil, mcp.Failf("map row %d has %d characters; it needs %d.", row, len(line), w/scale)
			}
			for column := range len(line) {
				if line[column] == 0 {
					continue
				}
				terrain := slices.IndexFunc(mcpTerrains, func(t mcpTerrain) bool { return t.char == line[column] })
				if terrain < 0 {
					var legend []string
					for _, t := range mcpTerrains {
						legend = append(legend, fmt.Sprintf("%q %s", string(t.char), t.name))
					}
					return nil, mcp.Failf("map row %d has an unknown character %q. Legend: %s.", row, string(line[column]), strings.Join(legend, ", "))
				}
				for dy := range scale {
					for dx := range scale {
						cells[(row*scale+dy)*w+column*scale+dx] = terrain
					}
				}
			}
		}
	}
	for i, shape := range args.Objects("shapes") {
		terrain, ok := mcpTerrainIndex(shape.Str("terrain"))
		if !ok {
			return nil, mcp.Failf("shapes[%d].terrain %q is not a terrain. Terrains: %s.", i, shape.Str("terrain"), mcpTerrainNames())
		}
		x, y, sw, sh := shape.Int("x"), shape.Int("y"), shape.Int("width"), shape.Int("height")
		if x >= w || y >= h || x+sw <= 0 || y+sh <= 0 {
			return nil, mcp.Failf("shapes[%d] at %d,%d (%dx%d) lies outside the world, which is %dx%d tiles.", i, x, y, sw, sh, w, h)
		}
		rx, ry := float64(sw)/2, float64(sh)/2
		for ty := max(0, y); ty < min(h, y+sh); ty++ {
			for tx := max(0, x); tx < min(w, x+sw); tx++ {
				if shape.Str("shape") != "ellipse" || math.Pow((float64(tx)+0.5-float64(x)-rx)/rx, 2)+math.Pow((float64(ty)+0.5-float64(y)-ry)/ry, 2) <= 1 {
					cells[ty*w+tx] = terrain
				}
			}
		}
	}
	return cells, nil
}

// mcpMapPicture reads a terrain map picture into rows of map characters, a zero byte where a pixel is no terrain colour.
func (a *App) mcpMapPicture(source string) (w, h int, rows []string, unmatched int, err error) {
	var colours []lgRGB
	if source == "tab" {
		g := &a.tool.levelGen
		if len(g.Grid) == 0 {
			return 0, 0, nil, 0, mcp.Failf("The Level Generator tab has no map yet. Open it with app_open_tool, or give a picture file.")
		}
		w, h, colours = g.W, g.H, g.Grid
	} else {
		var data []byte
		label := "The example map"
		if source == "example" {
			data, err = assets.Read("images/levelgen.png")
		} else {
			if source, err = mcpAbsolute(source, "map_image"); err != nil {
				return 0, 0, nil, 0, err
			}
			if ext := strings.ToLower(filepath.Ext(source)); ext != ".png" && ext != ".gif" {
				return 0, 0, nil, 0, mcp.Failf("A terrain map picture is a .png or .gif, got %q.", filepath.Base(source))
			}
			label = filepath.Base(source)
			if data, err = os.ReadFile(source); err != nil {
				return 0, 0, nil, 0, mcp.Failf("No such file: %s", source)
			}
		}
		picture, _, decodeErr := image.Decode(bytes.NewReader(data))
		if err != nil || decodeErr != nil {
			return 0, 0, nil, 0, mcp.Failf("%s could not be read as a picture.", label)
		}
		b := picture.Bounds()
		w, h = b.Dx(), b.Dy()
		for y := range h {
			for x := range w {
				c := color.NRGBAModel.Convert(picture.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA)
				colours = append(colours, lgRGB{int(c.R), int(c.G), int(c.B)})
			}
		}
	}
	for y := range h {
		row := make([]byte, w)
		for x := range w {
			c := colours[y*w+x]
			if i := slices.IndexFunc(mcpTerrains, func(t mcpTerrain) bool { return lgNear(c, t.color.R, t.color.G, t.color.B) }); i >= 0 {
				row[x] = mcpTerrains[i].char
			} else {
				unmatched++
			}
		}
		rows = append(rows, string(row))
	}
	return w, h, rows, unmatched, nil
}

func (a *App) mcpShowInLevelGen(w, h int, grid []lgRGB) bool {
	g := &a.tool.levelGen
	if g.W == 0 || w > 128 || h > 128 {
		return false
	}
	g.remember()
	g.W, g.H, g.Grid = w, h, slices.Clone(grid)
	a.syncLevelGenSize(g)
	g.changed()
	return true
}

func (a *App) registerWorldTools(r *mcp.Registry) {
	r.Tool("gmap_new", func(args mcp.Args) (any, error) {
		g, err := a.mcpNewGmapArgs(args)
		if err != nil {
			return nil, err
		}
		tileset, fill := args.Str("tileset"), args.IntOr("fill_tile", mcpGrassTile)
		var template []byte
		if path := args.Str("template"); path != "" {
			if path, err = mcpAbsolute(path, "template"); err != nil {
				return nil, err
			}
			var lv *levelfmt.Level
			if lv, template, err = mcpReadNW(path); err != nil {
				return nil, err
			}
			tileset = mcpDefault(tileset, lv.TilesetName)
		}
		tileset = mcpDefault(tileset, "pics1.png")
		if err := mcpRefuseExisting(g.folder, mcpGmapFiles(g.stem, g.names), g.overwrite); err != nil {
			return nil, err
		}
		named := tileset
		if named == "pics1.png" {
			named = ""
		}
		t, saved, err := a.mcpOpenGmap(g.stem, mcpGmapText(g.names, named), g.folder, func(column, row int) *levelfmt.Level {
			lv := levelfmt.NewLevel()
			if template != nil {
				lv, _ = levelfmt.DecodeNW(template)
			} else {
				for i := range lv.Layers[0].Tiles {
					lv.Layers[0].Tiles[i] = fill
				}
			}
			if g.edges {
				lv.Objects = append(lv.Objects, mcpEdgeLinks(g.names, column, row)...)
			}
			lv.TilesetName = tileset
			return lv
		})
		if err != nil {
			return nil, err
		}
		saved["created"] = a.mcpDescribeLevel(t)
		return saved, nil
	})
	r.Unlocked("gmap_from_levels", func(args mcp.Args) (any, error) {
		folder, err := mcpAbsolute(args.Str("folder"), "folder")
		if err != nil {
			return nil, err
		}
		stem := mcpStemInvalid.ReplaceAllString(mcpStem(filepath.Base(args.Str("name"))), "")
		if stem == "" {
			return nil, mcp.Failf("name must contain letters or digits.")
		}
		var levels [][]string
		if err := args.Decode("levels", &levels); err != nil || len(levels) == 0 || slices.ContainsFunc(levels, func(row []string) bool { return len(row) == 0 || len(row) != len(levels[0]) }) {
			return nil, mcp.Failf("levels must be a grid: at least one row, every row the same length.")
		}
		var missing []string
		for _, row := range levels {
			for _, member := range row {
				if _, err := os.Stat(filepath.Join(folder, member)); err != nil {
					missing = append(missing, member)
				}
			}
		}
		if len(missing) > 0 {
			return nil, mcp.Failf("These levels are not in %s: %s.", folder, strings.Join(missing, ", "))
		}
		a.mu.Lock()
		err = a.mcpUniqueLevelName(stem + ".gmap")
		a.mu.Unlock()
		if err != nil {
			return nil, err
		}
		if err := mcpRefuseExisting(folder, []string{stem + ".gmap"}, args.Bool("overwrite")); err != nil {
			return nil, err
		}
		target := filepath.Join(folder, stem+".gmap")
		if err := mcpWriteFile(target, []byte(mcpGmapText(levels, ""))); err != nil {
			return nil, err
		}
		return r.Call("level_open", mustJSON(map[string]any{"path": target})), nil
	})
	r.Tool("gmap_set_terrain", func(args mcp.Args) (any, error) {
		t, err := a.mcpUse(args.Str("level"))
		if err != nil {
			return nil, err
		}
		if t.ed.GMap == nil {
			return nil, mcp.Failf("%s is a single level; heightmap terrain belongs to gmaps.", t.name())
		}
		g := t.ed.GMap
		first := !g.HasTerrain
		settings := slices.ContainsFunc([]string{"seed", "map_height", "chaos", "level_height", "level_chaos", "base_height", "flat_borders"}, args.Has)
		regenerate := args.Str("regenerate")
		if regenerate == "" {
			if regenerate = "none"; first || settings {
				regenerate = "map"
			}
		}
		if first && regenerate == "levels" {
			regenerate = "map"
		}
		controls, spots := args.Objects("controls"), args.Objects("spots")
		for i, c := range controls {
			if c.Int("x") > g.Width || c.Int("y") > g.Height {
				return nil, mcp.Failf("controls[%d] is at corner %d,%d; %s has corners 0-%d across and 0-%d down.", i, c.Int("x"), c.Int("y"), t.name(), g.Width, g.Height)
			}
		}
		for i, s := range spots {
			if x, y := s.Int("x"), s.Int("y"); x%8 != 0 || y%8 != 0 {
				return nil, mcp.Failf("spots[%d] is at %d,%d; spots sit on every 8th tile (0, 8, 16, ...).", i, x, y)
			} else if x > g.Width*64 || y > g.Height*64 {
				return nil, mcp.Failf("spots[%d] at %d,%d is outside %s, which is %dx%d tiles.", i, x, y, t.name(), g.Width*64, g.Height*64)
			}
		}
		if first && regenerate == "none" {
			return nil, mcp.Failf(`%s has no terrain yet. Generate it first (regenerate: "map", the default), then shape it.`, t.name())
		}
		t.ed.Snapshot()
		g = t.ed.GMap
		if first {
			g.MapSeed, g.MapHeight, g.MapChaos, g.LevelChaos = 1, 4, 0.6, 0.6
		}
		if args.Has("seed") {
			g.MapSeed = uint32(args.Num("seed"))
		}
		g.MapHeight, g.MapChaos, g.LevelHeight, g.LevelChaos, g.BaseHeight = args.NumOr("map_height", g.MapHeight), args.NumOr("chaos", g.MapChaos), args.NumOr("level_height", g.LevelHeight), args.NumOr("level_chaos", g.LevelChaos), args.NumOr("base_height", g.BaseHeight)
		g.EvenBorders = args.BoolOr("flat_borders", g.EvenBorders)
		if first || settings {
			g.HasTerrain, g.Modified = true, true
		}
		if regenerate != "none" {
			g.Regenerate(regenerate == "map")
		} else {
			g.Ensure()
		}
		if args.Bool("clear_spots") {
			g.ClearOverrides()
		}
		for _, c := range controls {
			g.SetMapControl(c.Int("x"), c.Int("y"), c.Num("height"))
		}
		for _, s := range spots {
			g.SetHeightSpot(s.Int("x"), s.Int("y"), s.Num("height"))
		}
		g.ShiftAll(args.Num("shift"))
		t.ed.Level.TilesetType, t.ed.TilesetType = 5, 5
		if first && (t.ed.TilesetName == "" || t.ed.TilesetName == "pics1.png") {
			if err := t.ed.SetTileset("picso.png"); err != nil {
				return nil, err
			}
		}
		a.mcpCommit(t, false)
		round := func(v float64) float64 { return math.Round(v*100) / 100 }
		corners := make([][]float64, g.Height+1)
		for row := range corners {
			for column := range g.Width + 1 {
				corners[row] = append(corners[row], round(g.HeightAt(column, row)))
			}
		}
		low, high := g.Extents()
		result := map[string]any{"gmap": t.name(), "tileset": t.ed.TilesetName, "terrain": map[string]any{"seed": g.MapSeed, "map_height": g.MapHeight, "chaos": g.MapChaos, "level_height": g.LevelHeight, "level_chaos": g.LevelChaos, "base_height": g.BaseHeight, "lowest": round(low), "highest": round(high)}, "corner_heights": corners}
		if n := len(g.Overrides); n > 0 {
			result["hand_set_spots"] = fmt.Sprintf("%d level(s) have spots set by hand", n)
		}
		if t.warning != "" {
			result["warning"] = t.warning
		}
		return result, nil
	})
	r.Tool("world_generate", func(args mcp.Args) (any, error) {
		g, err := a.mcpNewGmapArgs(args)
		if err != nil {
			return nil, err
		}
		scale := args.IntOr("scale", 4)
		if scale != 1 && scale != 2 && scale != 4 && scale != 8 {
			return nil, mcp.Failf("scale must be 1, 2, 4 or 8.")
		}
		save := args.Str("save_map_image")
		if save != "" {
			if save, err = mcpAbsolute(save, "save_map_image"); err != nil {
				return nil, err
			}
			if !strings.EqualFold(filepath.Ext(save), ".png") {
				return nil, mcp.Failf("save_map_image must end in .png, got %q.", filepath.Base(save))
			}
		}
		w, h := g.columns*level.MemberSize, g.rows*level.MemberSize
		if err := mcpRefuseExisting(g.folder, mcpGmapFiles(g.stem, g.names), g.overwrite); err != nil {
			return nil, err
		}
		var rows []string
		if args.Has("map") {
			rows = append([]string{}, args.Strings("map")...)
		}
		unmatched := 0
		if source := args.Str("map_image"); source != "" {
			if args.Has("map") {
				return nil, mcp.Failf("Give map or map_image, not both. Shapes can be painted over either.")
			}
			pw, ph, picture, missed, err := a.mcpMapPicture(source)
			if err != nil {
				return nil, err
			}
			if pw*scale != w || ph*scale != h {
				return nil, mcp.Failf("The terrain picture is %dx%d pixels, which at scale %d makes a world of %dx%d tiles; %dx%d levels need %dx%d tiles (%dx%d pixels). Change columns, rows or scale to fit.", pw, ph, scale, pw*scale, ph*scale, g.columns, g.rows, w, h, w/scale, h/scale)
			}
			rows, unmatched = picture, missed
		}
		cells, err := mcpTerrainCells(w, h, args, rows)
		if err != nil {
			return nil, err
		}
		grid := make([]lgRGB, len(cells))
		for i, cell := range cells {
			grid[i] = mcpTerrains[cell].color
		}
		if save != "" {
			picture := image.NewNRGBA(image.Rect(0, 0, w, h))
			for i, c := range grid {
				picture.SetNRGBA(i%w, i/w, color.NRGBA{R: uint8(c.R), G: uint8(c.G), B: uint8(c.B), A: 255})
			}
			if _, err := mcpSavePNG(picture, save); err != nil {
				return nil, err
			}
		}
		boards := paintLevelGenWorld(&levelGenTool{W: w, H: h, Grid: grid})
		members := make([]*levelfmt.Level, len(boards))
		for i, board := range boards {
			if members[i], err = levelfmt.DecodeNW([]byte(lgLevelText(board, nil))); err != nil {
				return nil, err
			}
		}
		t, saved, err := a.mcpOpenGmap(g.stem, mcpGmapText(g.names, ""), g.folder, func(column, row int) *levelfmt.Level {
			lv := members[row*g.columns+column]
			if g.edges {
				lv.Objects = append(lv.Objects, mcpEdgeLinks(g.names, column, row)...)
			}
			lv.TilesetName = "pics1.png"
			return lv
		})
		if err != nil {
			return nil, err
		}
		counts, share := map[int]int{}, map[string]string{}
		for _, cell := range cells {
			counts[cell]++
		}
		for terrain, count := range counts {
			share[mcpTerrains[terrain].name] = fmt.Sprintf("%.0f%%", math.Round(float64(count)/float64(len(cells))*100))
		}
		saved["created"], saved["terrain_share"] = a.mcpDescribeLevel(t), share
		if a.mcpShowInLevelGen(w, h, grid) {
			saved["level_generator_tab"] = "The terrain map is also loaded in the Level Generator tab."
		}
		if save != "" {
			saved["map_image_saved"] = mcpSlash(save)
		}
		if unmatched > 0 {
			saved["unmatched_pixels"] = fmt.Sprintf("%d pixels of the picture are not one of the twelve terrain colours (world_terrain_legend) and became %s", unmatched, mcpDefault(args.Str("base"), "grass"))
		}
		if !args.BoolOr("preview", true) {
			return saved, nil
		}
		_, img, err := a.mcpShoot(mcp.Args{"level": t.name()}, true)
		if err != nil {
			return saved, nil
		}
		return mcp.Parts(saved, mcpPicture(img)), nil
	})
	r.Tool("world_terrain_legend", func(mcp.Args) (any, error) {
		var out []map[string]any
		for _, t := range mcpTerrains {
			out = append(out, map[string]any{"terrain": t.name, "character": string(t.char), "color": fmt.Sprintf("rgb(%d,%d,%d)", t.color.R, t.color.G, t.color.B), "makes": t.note})
		}
		return out, nil
	})
	r.Tool("workspace_set_directory", func(args mcp.Args) (any, error) {
		target, err := mcpAbsolute(args.Str("path"), "path")
		if err != nil {
			return nil, err
		}
		if info, err := os.Stat(target); err != nil || !info.IsDir() {
			return nil, mcp.Failf("%s is not a folder. Create it with fs_make_directory first.", target)
		}
		assets.SetWorkspace(target)
		counts := map[string]int{}
		for _, file := range assets.WorkspaceFiles() {
			if kind := mcpFileKind(file); kind != "" {
				counts[kind]++
			}
		}
		for _, d := range a.mcpLevels() {
			d.Level.SetTileset(d.Level.TilesetName)
			d.Level.Touch()
		}
		return map[string]any{"workspace": mcpSlash(target), "files": map[string]int{"images": counts["image"], "ganis": counts["gani"], "levels": counts["level"], "sounds": counts["sound"]}}, nil
	})
	r.Tool("workspace_find_files", func(args mcp.Args) (any, error) {
		workspace := assets.Workspace()
		if workspace == "" {
			return nil, mcp.Failf("No workspace folder is set. Use workspace_set_directory.")
		}
		query, kind := strings.ToLower(args.Str("query")), mcpDefault(args.Str("kind"), "any")
		matches, files := 0, []map[string]any{}
		for _, file := range assets.WorkspaceFiles() {
			found := mcpFileKind(file)
			if found == "" || found == "sound" || kind != "any" && kind != found || !strings.Contains(strings.ToLower(filepath.Base(file)), query) {
				continue
			}
			if matches++; len(files) < args.IntOr("limit", 100) {
				files = append(files, map[string]any{"name": filepath.Base(file), "path": mcpSlash(file)})
			}
		}
		return map[string]any{"workspace": mcpSlash(workspace), "matches": matches, "files": files}, nil
	})
}

func mcpFileKind(file string) string {
	switch strings.ToLower(filepath.Ext(file)) {
	case ".gani":
		return "gani"
	case ".nw", ".gmap", ".graal", ".zelda":
		return "level"
	case ".png", ".gif", ".jpg", ".jpeg", ".webp", ".bmp", ".mng":
		return "image"
	case ".wav", ".mp3", ".ogg", ".mid":
		return "sound"
	}
	return ""
}
