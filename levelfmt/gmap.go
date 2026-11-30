package levelfmt

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// GMap is a GRMAP001 terrain map.
type GMap struct {
	Width, Height int
	Generated     string
	MapImage      string
	MinimapImage  string
	TileMapLevel  string
	TileMapBlocks string
	NoAutomapping bool
	EvenBorders   bool
	MapSeed       uint32
	BaseHeight    float64
	MapHeight     float64
	MapChaos      float64
	LevelHeight   float64
	LevelChaos    float64
	HeightMap     []float64
	RandomSeeds   []uint32
	MemberNames   []string
	Overrides     []*GMapOverride
	Raw           []byte
	HasTerrain    bool
	Modified      bool
	horizontal    []float64
	vertical      []float64
	levels        [][]float64
}

// GMapOverride replaces the 9x9 height samples of one member level.
type GMapOverride struct {
	Name    string
	Samples [81]float64
}

const (
	gmapGrid  = 9
	gmapField = 65
	zeroLimit = 0.0001
)

var gmapTerrainKey = regexp.MustCompile(`^(GENSEED|GENBASE|GENEVENBORDERS|GENHEIGHT|GENCHAOS|LEVHEIGHT|LEVCHAOS)(\s|$)`)
var gmapHeightLine = regexp.MustCompile(`^\s*HEIGHT(\s|$)`)

type terrainRandom struct{ state uint32 }

func (r *terrainRandom) next() uint32 {
	r.state = r.state*0x08088405 + 1
	return r.state
}

func (r *terrainRandom) drand() float64 { return float64(r.next()) / 4294967296 }

func roundFloor(v float64) float64 { return math.Floor(v + zeroLimit) }

func gmapNumber(s string, fallback float64) float64 {
	if s = strings.TrimSpace(s); s == "" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	return v
}

func gmapSeed(s string) uint32 {
	v := math.Mod(math.Trunc(gmapNumber(s, 0)), 4294967296)
	if v < 0 {
		v += 4294967296
	}
	return uint32(v)
}

// ParseGMap reads a GRMAP001 map.
func ParseGMap(data []byte) (*GMap, error) {
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "GRMAP001" {
		return nil, fmt.Errorf("not a GRMAP001 terrain map")
	}
	g := &GMap{MapChaos: 0.6, LevelChaos: 0.6, Raw: append([]byte(nil), data...)}
	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		key, value := line, ""
		if idx := strings.IndexAny(line, " \t"); idx >= 0 {
			key, value = line[:idx], strings.TrimSpace(line[idx+1:])
		}
		section := func(end string, item func(string)) {
			for i++; i < len(lines) && strings.TrimSpace(lines[i]) != end; i++ {
				for _, v := range strings.Split(lines[i], ",") {
					if v = strings.TrimSpace(v); v != "" {
						item(v)
					}
				}
			}
		}
		terrain := true
		switch key {
		case "GENSEED":
			g.MapSeed = gmapSeed(value)
		case "GENBASE":
			g.BaseHeight = gmapNumber(value, 0)
		case "GENEVENBORDERS":
			g.EvenBorders = strings.EqualFold(value, "true")
		case "GENHEIGHT":
			g.MapHeight = gmapNumber(value, 0)
		case "GENCHAOS":
			g.MapChaos = gmapNumber(value, 0.6)
		case "LEVHEIGHT":
			g.LevelHeight = gmapNumber(value, 0)
		case "LEVCHAOS":
			g.LevelChaos = gmapNumber(value, 0)
		case "HEIGHTMAP":
			g.HeightMap = nil
			section("HEIGHTMAPEND", func(v string) { g.HeightMap = append(g.HeightMap, gmapNumber(v, 0)) })
		case "RANDOMSEEDS":
			g.RandomSeeds = nil
			section("RANDOMSEEDSEND", func(v string) { g.RandomSeeds = append(g.RandomSeeds, gmapSeed(v)) })
		case "HEIGHTS":
			parts := strings.Fields(value)
			if len(parts) == 0 {
				return nil, fmt.Errorf("invalid terrain override header")
			}
			if (len(parts) > 1 && parts[1] != "8") || (len(parts) > 2 && parts[2] != "8") {
				return nil, fmt.Errorf("invalid terrain override dimensions")
			}
			o := &GMapOverride{Name: gmapUnquote(parts[0])}
			row := 0
			for i++; i < len(lines) && strings.TrimSpace(lines[i]) != "HEIGHTSEND"; i++ {
				if row >= gmapGrid {
					return nil, fmt.Errorf("terrain override has too many rows")
				}
				values := strings.Fields(strings.ReplaceAll(lines[i], ",", " "))
				if len(values) < gmapGrid {
					return nil, fmt.Errorf("terrain override row is incomplete")
				}
				for col := range gmapGrid {
					o.Samples[row*gmapGrid+col] = gmapNumber(values[col], 0)
				}
				row++
			}
			if row != gmapGrid {
				return nil, fmt.Errorf("invalid terrain override")
			}
			g.Overrides = append(g.Overrides, o)
		default:
			terrain = false
		}
		g.HasTerrain = g.HasTerrain || terrain
		switch key {
		case "WIDTH":
			g.Width = atoi(value)
		case "HEIGHT":
			g.Height = atoi(value)
		case "GENERATED":
			g.Generated = value
		case "MAPIMG":
			g.MapImage = value
		case "MINIMAPIMG":
			g.MinimapImage = value
		case "TILEMAP":
			parts := strings.Fields(value)
			if len(parts) > 0 {
				g.TileMapLevel = parts[0]
			}
			if len(parts) > 1 {
				g.TileMapBlocks = parts[1]
			}
		case "NOAUTOMAPPING":
			g.NoAutomapping = value == "" || strings.EqualFold(value, "true")
		case "LEVELNAMES":
			g.MemberNames = nil
			section("LEVELNAMESEND", func(v string) {
				if v = gmapUnquote(v); v != "" {
					g.MemberNames = append(g.MemberNames, v)
				}
			})
		}
	}
	g.EnsureMemberNames()
	if g.HasTerrain {
		g.Ensure()
	}
	g.Modified = false
	return g, nil
}

func gmapUnquote(s string) string {
	if s = strings.TrimSpace(s); len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

// Ensure fills missing terrain data and builds the level height fields.
func (g *GMap) Ensure() {
	g.EnsureMemberNames()
	if g.Width <= 0 || g.Height <= 0 {
		return
	}
	g.levelDefaults()
	if len(g.HeightMap) != (g.Width+1)*(g.Height+1) || len(g.RandomSeeds) != g.Width*g.Height {
		g.GenerateTerrain()
	}
	g.generateFields()
}

// Regenerate rebuilds the terrain, optionally with a new control height map.
func (g *GMap) Regenerate(generateMap bool) bool {
	if g.Width <= 0 || g.Height <= 0 {
		return false
	}
	g.levelDefaults()
	if generateMap {
		g.GenerateTerrain()
	}
	g.Ensure()
	g.Modified, g.HasTerrain = true, true
	return true
}

func (g *GMap) levelDefaults() {
	if g.LevelHeight == 0 {
		g.LevelHeight = g.MapHeight * math.Pow(g.MapChaos, math.Log2(math.Max(2, float64(g.Width))))
	}
	if g.LevelChaos == 0 {
		g.LevelChaos = g.MapChaos
	}
}

// SetMapControl changes one control height and rebuilds the level fields.
func (g *GMap) SetMapControl(x, y int, value float64) bool {
	index := y*(g.Width+1) + x
	if x < 0 || y < 0 || x > g.Width || y > g.Height || index >= len(g.HeightMap) || g.HeightMap[index] == value {
		return false
	}
	g.HeightMap[index] = value
	g.generateFields()
	g.Modified, g.HasTerrain = true, true
	return true
}

// EnsureMemberNames fills missing member names.
func (g *GMap) EnsureMemberNames() {
	if g.Width <= 0 || g.Height <= 0 {
		return
	}
	count := g.Width * g.Height
	if len(g.MemberNames) > count {
		g.MemberNames = g.MemberNames[:count]
	}
	for len(g.MemberNames) < count {
		idx := len(g.MemberNames)
		name := ""
		if g.Generated != "" {
			name = g.GeneratedName(idx%g.Width, idx/g.Width)
		}
		if name == "" {
			name = fmt.Sprintf("level_%d_%d.nw", idx%g.Width, idx/g.Width)
		}
		g.MemberNames = append(g.MemberNames, name)
	}
}

// GeneratedName builds a member name from the GENERATED template.
func (g *GMap) GeneratedName(levelX, levelY int) string {
	gen := g.Generated
	dot := strings.LastIndex(gen, ".")
	base, suffix := gen, ""
	if dot >= 0 {
		base, suffix = gen[:dot], gen[dot:]
	}
	under := strings.Index(base, "_")
	if under < 0 {
		return ""
	}
	prefix := base[:under]
	tens := levelX / 26
	letter := byte('a' + levelX - tens*26)
	letters := string(letter)
	if g.Width >= 26 {
		letters = string([]byte{byte('a' + tens%26), letter})
	}
	number := strconv.Itoa(levelY + 1)
	if g.Height >= 10 && len(number) < 2 {
		number = "0" + number
	}
	if g.Height >= 100 && len(number) < 3 {
		number = "0" + number
	}
	return prefix + "_" + letters + "-" + number + suffix
}

// GenerateTerrain runs the midpoint displacement generator.
func (g *GMap) GenerateTerrain() {
	if g.Width <= 0 || g.Height <= 0 {
		return
	}
	g.HeightMap = make([]float64, (g.Width+1)*(g.Height+1))
	for i := range g.HeightMap {
		g.HeightMap[i] = g.BaseHeight
	}
	r := &terrainRandom{state: g.MapSeed}
	stride := g.Width + 1
	if !g.EvenBorders {
		generateMidpoint(g.HeightMap, stride, r, g.MapChaos, g.MapHeight, 0, g.Width, 0, 0)
		generateMidpoint(g.HeightMap, stride, r, g.MapChaos, g.MapHeight, g.Height, g.Width, g.Height, 0)
		generateMidpoint(g.HeightMap, stride, r, g.MapChaos, g.MapHeight, g.Height, 0, 0, 0)
		generateMidpoint(g.HeightMap, stride, r, g.MapChaos, g.MapHeight, g.Height, g.Width, 0, g.Width)
	}
	generateQuadrant(g.HeightMap, stride, r, g.MapChaos, g.MapHeight, g.Height, g.Width, 0, 0)
	for i := range g.HeightMap {
		g.HeightMap[i] = roundFloor(g.HeightMap[i])
	}
	g.RandomSeeds = make([]uint32, g.Width*g.Height)
	for x := 0; x < g.Width; x++ {
		for y := 0; y < g.Height; y++ {
			g.RandomSeeds[y*g.Width+x] = uint32(r.drand() * 2147483647)
		}
	}
	g.HasTerrain, g.Modified = true, true
}

func generateMidpoint(values []float64, stride int, r *terrainRandom, scale, chaos float64, bottom, right, top, left int) {
	if right-left <= 1 && bottom-top <= 1 {
		return
	}
	mx, my := (right+left)/2, (bottom+top)/2
	values[my*stride+mx] = (values[top*stride+left]+values[bottom*stride+right])/2 + (r.drand()-0.5)*2*chaos
	generateMidpoint(values, stride, r, scale, chaos*scale, my, mx, top, left)
	generateMidpoint(values, stride, r, scale, chaos*scale, bottom, right, my, mx)
}

func generateQuadrant(values []float64, stride int, r *terrainRandom, scale, chaos float64, bottom, right, top, left int) {
	if right-left <= 1 && bottom-top <= 1 {
		return
	}
	mx, my := (left+right)/2, (top+bottom)/2
	generateMidpoint(values, stride, r, scale, chaos, my, right, my, left)
	generateMidpoint(values, stride, r, scale, chaos*scale, my, mx, top, mx)
	generateMidpoint(values, stride, r, scale, chaos*scale, bottom, mx, my, mx)
	generateQuadrant(values, stride, r, scale, chaos*scale, my, mx, top, left)
	generateQuadrant(values, stride, r, scale, chaos*scale, my, right, top, mx)
	generateQuadrant(values, stride, r, scale, chaos*scale, bottom, mx, my, left)
	generateQuadrant(values, stride, r, scale, chaos*scale, bottom, right, my, mx)
}

func (g *GMap) generateFields() {
	across, down := g.Width*64+1, g.Height*64+1
	g.horizontal, g.vertical = make([]float64, across*(g.Height+1)), make([]float64, down*(g.Width+1))
	r := &terrainRandom{state: g.MapSeed}
	for x := 0; x <= g.Width; x++ {
		for y := 0; y <= g.Height; y++ {
			g.horizontal[y*across+x*64], g.vertical[y*64*(g.Width+1)+x] = g.HeightAt(x, y), g.HeightAt(x, y)
		}
	}
	for x := 0; x <= g.Width; x++ {
		for y := 0; y <= g.Height; y++ {
			if x < g.Width {
				generateMidpoint(g.horizontal, across, r, g.LevelChaos, g.LevelHeight, y, (x+1)*64, y, x*64)
			}
			if y < g.Height {
				generateMidpoint(g.vertical, g.Width+1, r, g.LevelChaos, g.LevelHeight, (y+1)*64, x, y*64, x)
			}
		}
	}
	g.levels = make([][]float64, g.Width*g.Height)
	for y := range g.Height {
		for x := range g.Width {
			g.levels[y*g.Width+x] = g.generateLevel(x, y)
		}
	}
}

func (g *GMap) generateLevel(levelX, levelY int) []float64 {
	values := make([]float64, gmapField*gmapField)
	across := g.Width*64 + 1
	for tile := 0; tile <= 64; tile++ {
		values[tile] = g.horizontal[levelY*across+levelX*64+tile]
		values[64*gmapField+tile] = g.horizontal[(levelY+1)*across+levelX*64+tile]
		values[tile*gmapField] = g.vertical[(levelY*64+tile)*(g.Width+1)+levelX]
		values[tile*gmapField+64] = g.vertical[(levelY*64+tile)*(g.Width+1)+levelX+1]
	}
	index := levelY*g.Width + levelX
	generateQuadrant(values, gmapField, &terrainRandom{state: g.RandomSeeds[index]}, g.LevelChaos, g.LevelHeight*g.LevelChaos, 64, 64, 0, 0)
	for _, o := range g.Overrides {
		if o.Name == g.MemberNames[index] {
			applyGMapOverride(values, &o.Samples)
			break
		}
	}
	return values
}

func applyGMapOverride(values []float64, samples *[81]float64) {
	for cellX := range 8 {
		for cellY := range 8 {
			c00, c01 := samples[cellY*gmapGrid+cellX], samples[(cellY+1)*gmapGrid+cellX]
			c10, c11 := samples[cellY*gmapGrid+cellX+1], samples[(cellY+1)*gmapGrid+cellX+1]
			originX, originY := cellX*8, cellY*8
			endX, endY := originX+8, originY+8
			if cellX < 7 {
				endX--
			}
			if cellY < 7 {
				endY--
			}
			if c00 == c01 && c00 == c10 && c00 == c11 {
				for y := originY; y <= endY; y++ {
					for x := originX; x <= endX; x++ {
						values[y*gmapField+x] = c00
					}
				}
				continue
			}
			r00, r01 := c00-values[originY*gmapField+originX], c01-values[(originY+8)*gmapField+originX]
			r10, r11 := c10-values[originY*gmapField+originX+8], c11-values[(originY+8)*gmapField+originX+8]
			for y := originY; y <= endY; y++ {
				offset := float64(y - originY)
				left, right := r00+(r01-r00)*offset/8, r10+(r11-r10)*offset/8
				for x := originX; x <= endX; x++ {
					values[y*gmapField+x] += left + (right-left)*float64(x-originX)/8
				}
			}
		}
	}
}

// HeightAt returns a control-point height clamped to the map.
func (g *GMap) HeightAt(x, y int) float64 {
	x, y = max(0, min(g.Width, x)), max(0, min(g.Height, y))
	idx := y*(g.Width+1) + x
	if idx < 0 || idx >= len(g.HeightMap) {
		return 0
	}
	return g.HeightMap[idx]
}

func (g *GMap) sample(x, y int) float64 {
	x, y = max(0, min(g.Width*64, x)), max(0, min(g.Height*64, y))
	levelX, levelY := min(g.Width-1, x/64), min(g.Height-1, y/64)
	return g.levels[levelY*g.Width+levelX][(y-levelY*64)*gmapField+x-levelX*64]
}

// MemberHeight returns the interpolated height at pixel coordinates inside a member level.
func (g *GMap) MemberHeight(levelX, levelY, px, py int) float64 {
	return g.SurfaceHeight(float64(levelX*64)+float64(px)/16, float64(levelY*64)+float64(py)/16)
}

// SurfaceHeight returns the interpolated height at map tile coordinates.
func (g *GMap) SurfaceHeight(x, y float64) float64 {
	if len(g.levels) == 0 {
		return 0
	}
	x, y = max(0, min(float64(g.Width*64), x)), max(0, min(float64(g.Height*64), y))
	x0, y0 := int(x), int(y)
	tx, ty := x-float64(x0), y-float64(y0)
	top := g.sample(x0, y0) + (g.sample(x0+1, y0)-g.sample(x0, y0))*tx
	bottom := g.sample(x0, y0+1) + (g.sample(x0+1, y0+1)-g.sample(x0, y0+1))*tx
	return top + (bottom-top)*ty
}

// RowAt returns the map row drawn at the projected row of column x.
func (g *GMap) RowAt(x, projected float64) float64 {
	low, high := g.Extents()
	for row := max(0, math.Floor(projected-high-2)); row < min(float64(g.Height*64), math.Ceil(projected-low+2)); row++ {
		top, bottom := row-g.SurfaceHeight(x, row), row+1-g.SurfaceHeight(x, row+1)
		if projected <= bottom && top < projected {
			if math.Abs(bottom-top) < 0.0001 {
				return row
			}
			return row + (projected-top)/(bottom-top)
		}
	}
	return projected
}

// SaveText serialises the map, preserving the source lines and replacing the terrain sections.
func (g *GMap) SaveText() []byte {
	if !g.HasTerrain && !g.Modified {
		return append([]byte(nil), g.Raw...)
	}
	source, newline := string(g.Raw), "\n"
	if strings.Contains(source, "\r\n") {
		newline = "\r\n"
	}
	var kept []string
	section := ""
	for _, raw := range strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n") {
		clean := strings.TrimSpace(raw)
		switch {
		case section != "":
			if clean == section+"END" {
				section = ""
			}
		case clean == "HEIGHTMAP" || clean == "RANDOMSEEDS":
			section = clean
		case clean == "HEIGHTS" || strings.HasPrefix(clean, "HEIGHTS ") || strings.HasPrefix(clean, "HEIGHTS\t"):
			section = "HEIGHTS"
		case !gmapTerrainKey.MatchString(clean):
			kept = append(kept, raw)
		}
	}
	at := 1
	for i := 1; i < len(kept); i++ {
		if gmapHeightLine.MatchString(kept[i]) {
			at = i + 1
			break
		}
	}
	at = min(at, len(kept))
	insert := []string{"GENSEED " + strconv.FormatUint(uint64(g.MapSeed), 10), "GENBASE " + gmapFormat(g.BaseHeight), "GENEVENBORDERS " + strconv.FormatBool(g.EvenBorders), "GENHEIGHT " + gmapFormat(g.MapHeight), "GENCHAOS " + gmapFormat(g.MapChaos), "LEVHEIGHT " + gmapFormat(g.LevelHeight), "LEVCHAOS " + gmapFormat(g.LevelChaos)}
	out := append(append(append([]string(nil), kept[:at]...), insert...), kept[at:]...)
	for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
		out = out[:len(out)-1]
	}
	row := func(count int, separator string, value func(int) string) {
		values := make([]string, count)
		for i := range values {
			values[i] = value(i)
		}
		out = append(out, strings.Join(values, separator))
	}
	out = append(out, "HEIGHTMAP")
	for y := 0; y <= g.Height; y++ {
		row(g.Width+1, ",", func(x int) string { return gmapFormat(g.HeightAt(x, y)) })
	}
	out = append(out, "HEIGHTMAPEND", "RANDOMSEEDS")
	for y := 0; y < g.Height && (y+1)*g.Width <= len(g.RandomSeeds); y++ {
		row(g.Width, ",", func(x int) string { return strconv.FormatUint(uint64(g.RandomSeeds[y*g.Width+x]), 10) })
	}
	out = append(out, "RANDOMSEEDSEND")
	for _, o := range g.Overrides {
		out = append(out, "", "HEIGHTS "+o.Name+" 8 8")
		for y := range gmapGrid {
			row(gmapGrid, " ", func(x int) string { return gmapFormat(o.Samples[y*gmapGrid+x]) })
		}
		out = append(out, "HEIGHTSEND")
	}
	return []byte(strings.Join(out, newline) + newline)
}

func gmapFormat(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) < zeroLimit {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// Grid is the member names by row and column as the map lists them.
func (g *GMap) Grid() [][]string {
	var grid [][]string
	inside := false
	for _, line := range strings.Split(strings.ReplaceAll(string(g.Raw), "\r\n", "\n"), "\n") {
		switch clean := strings.TrimSpace(line); {
		case clean == "LEVELNAMES":
			inside = true
		case clean == "LEVELNAMESEND":
			inside = false
		case inside:
			var row []string
			for _, name := range strings.Split(clean, ",") {
				row = append(row, gmapUnquote(strings.TrimSpace(name)))
			}
			grid = append(grid, row)
		}
	}
	if len(grid) == 0 && g.Width > 0 {
		for i := 0; i+g.Width <= len(g.MemberNames); i += g.Width {
			grid = append(grid, g.MemberNames[i:i+g.Width])
		}
	}
	return grid
}

// Tileset is the tileset image the map names, if any.
func (g *GMap) Tileset() string {
	for _, line := range strings.Split(string(g.Raw), "\n") {
		if f := strings.Fields(line); len(f) > 1 && f[0] == "TILESET" {
			return f[1]
		}
	}
	return ""
}
