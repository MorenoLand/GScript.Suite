// Package level implements the native level editor.
package level

import (
	"fmt"
	"image"
	"image/draw"
	"maps"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"strings"

	"gioui.org/op"
	"gioui.org/op/paint"
	xdraw "golang.org/x/image/draw"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/fsutil"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

// Tool is the active canvas tool.
type Tool int

const (
	ToolSelect Tool = iota
	ToolDraw
	ToolEraser
	ToolFill
	ToolTerrain
)

// Editor is one open level document.
type Editor struct {
	Level *levelfmt.Level
	Path  string
	Name  string

	TilesetName string
	Tileset     image.Image
	TilesetType int

	Zoom float64
	PanX int
	PanY int
	// CenterPending recenters the view on the next draw, once the real canvas
	// size is known.
	CenterPending bool
	Tool          Tool
	Layer         int
	BrushW        int
	BrushH        int
	Selected      int
	Primary       int
	Secondary     int

	ShowGrid  bool
	Snap      bool
	Fade      bool
	Visible   [8]bool
	ShowNPCs  bool
	ShowChars bool
	ShowLinks bool
	ShowSigns bool

	Dirty bool

	GMap             *levelfmt.GMap
	Holes            map[int]bool
	terrainCache     map[int]*terrainMember
	terrainPix       *image.NRGBA
	terrainPixSource image.Image
	Members          []GMapCell

	Tiledefs   []Tiledef
	ownTileset string

	rev         int
	chunks      map[image.Point]levelChunk
	sheets      map[int]*image.RGBA
	sheetSource image.Image
	source      string

	undo []snapshot
	redo []snapshot
}

const chunkTiles = 64

type levelChunk struct {
	rev, detail int
	sum         uint64
	tileset     image.Image
	op          paint.ImageOp
}

type snapshot struct {
	level    *levelfmt.Level
	terrain  *levelfmt.GMap
	selected int
	layer    int
	holes    map[int]bool
}

// New creates an editor with a blank level and the default tileset.
func New() *Editor {
	e := &Editor{
		Level:       levelfmt.NewLevel(),
		Name:        "untitled.nw",
		TilesetName: "pics1.png",
		Zoom:        1,
		BrushW:      1,
		BrushH:      1,
		Snap:        true,
		ShowNPCs:    true,
		ShowChars:   true,
		ShowLinks:   true,
		ShowSigns:   true,
		ShowGrid:    false,
	}
	for i := range e.Visible {
		e.Visible[i] = true
	}
	e.loadTileset()
	return e
}

// LoadData opens a level from bytes. name is used to pick the format and title.
func LoadData(data []byte, name string) (*Editor, error) {
	if strings.HasPrefix(strings.TrimSpace(string(data)), "GRMAP001") {
		return loadGMapData(data, name)
	}
	lv, err := levelfmt.Decode(data, name)
	if err != nil {
		return nil, err
	}
	e := &Editor{
		Level:       lv,
		Path:        name,
		Name:        filepath.Base(name),
		TilesetName: lv.TilesetName,
		TilesetType: lv.TilesetType,
		Zoom:        1,
		BrushW:      1,
		BrushH:      1,
		Snap:        true,
		ShowNPCs:    true,
		ShowChars:   true,
		ShowLinks:   true,
		ShowSigns:   true,
		ShowGrid:    false,
	}
	for i := range e.Visible {
		e.Visible[i] = true
	}
	e.loadTileset()
	return e, nil
}

func loadGMapData(data []byte, name string) (*Editor, error) {
	gm, err := levelfmt.ParseGMap(data)
	if err != nil {
		return nil, err
	}
	lv, cells := newGMapLevel(gm)
	e := &Editor{
		Level: lv, Path: name, Name: filepath.Base(name),
		TilesetName: lv.TilesetName, TilesetType: lv.TilesetType, Zoom: 1, BrushW: 1, BrushH: 1, Snap: true,
		ShowNPCs: true, ShowChars: true, ShowLinks: true, ShowSigns: true,
		ShowGrid: false,
		GMap:     gm,
		Members:  cells,
	}
	for i := range e.Visible {
		e.Visible[i] = true
	}
	e.loadTileset()
	return e, nil
}

// Open loads a level from disk.
func Open(path string) (*Editor, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	e, err := LoadData(data, path)
	if err != nil {
		return nil, err
	}
	e.Path = path
	e.Name = filepath.Base(path)
	if e.GMap != nil {
		e.LoadMembers()
	}
	return e, nil
}

// OpenBundled loads a level from the embedded assets.
func OpenBundled(name string) (*Editor, error) {
	data, err := assets.Read(filepath.Join("levels", name))
	if err != nil {
		return nil, err
	}
	e, err := LoadData(data, name)
	if err != nil {
		return nil, err
	}
	e.Path = ""
	e.Name = filepath.Base(name)
	return e, nil
}

func (e *Editor) loadTileset() {
	name := e.TilesetName
	if name == "" {
		name = "pics1.png"
	}
	img, err := assets.Image(filepath.Join("images", name))
	if err != nil {
		img, _ = assets.Image("images/pics1.png")
	}
	e.Tileset, e.ownTileset = img, ""
	e.ApplyTiledefs()
}

// SetTileset changes the tileset by filename.
func (e *Editor) SetTileset(name string) error {
	img, err := assets.Image(filepath.Join("images", name))
	if err != nil {
		return err
	}
	e.TilesetName, e.ownTileset = name, ""
	e.Tileset = img
	e.Level.TilesetName = name
	e.Dirty = true
	e.Touch()
	return nil
}

// TileRect returns the source rectangle of a tile index in the tileset.
func (e *Editor) TileRect(idx int) image.Rectangle {
	if idx < 0 {
		idx = 0
	}
	tw, th := 16, 16
	tilesPerRow := e.TileColumns()
	x := (idx % tilesPerRow) * tw
	y := (idx / tilesPerRow) * th
	return image.Rect(x, y, x+tw, y+th)
}

// TileColumns is the number of tile indexes per tileset row, which terrain fixes at 128 whatever the image width.
func (e *Editor) TileColumns() int {
	if e.Tileset == nil || e.Terrain() != nil {
		return levelfmt.TilesPerRow
	}
	return max(1, e.Tileset.Bounds().Dx()/16)
}

// Zooms are the level view scale steps.
var Zooms = []float64{0.25, 0.5, 0.75, 1, 1.5, 2, 3, 4, 6, 8}

// ZoomStep moves delta steps along Zooms from the step nearest to zoom.
func ZoomStep(zoom float64, delta int) float64 {
	return Zooms[max(0, min(len(Zooms)-1, ZoomIndex(zoom)+delta))]
}

// ZoomIndex is the position in Zooms of the step nearest to zoom.
func ZoomIndex(zoom float64) int {
	best := 0
	for i, step := range Zooms {
		if math.Abs(step-zoom) < math.Abs(Zooms[best]-zoom) {
			best = i
		}
	}
	return best
}

// Scaled converts a level pixel length to screen pixels.
func Scaled(v int, zoom float64) int { return int(math.Round(float64(v) * zoom)) }

// ScaledRect converts a level pixel rectangle to screen pixels.
func ScaledRect(r image.Rectangle, zoom float64) image.Rectangle {
	return image.Rect(Scaled(r.Min.X, zoom), Scaled(r.Min.Y, zoom), Scaled(r.Max.X, zoom), Scaled(r.Max.Y, zoom))
}

// Scale is the view zoom, 1 when unset.
func (e *Editor) Scale() float64 {
	if e.Zoom <= 0 {
		return 1
	}
	return e.Zoom
}

// LevelPoint converts a canvas position to level tiles, following the terrain surface.
func (e *Editor) LevelPoint(px, py int) (float64, float64) {
	z := e.Scale()
	x, y := float64(px-e.PanX)/(16*z), float64(py-e.PanY)/(16*z)
	if g := e.Terrain(); g != nil {
		y = g.RowAt(x, y)
	}
	return x, y
}

// SurfacePoint is the screen offset of a level position from the level origin, lifted by the terrain at (hx, hy).
func (e *Editor) SurfacePoint(x, y, hx, hy float64) image.Point {
	z, lift := 16*e.Scale(), 0.0
	if g := e.Terrain(); g != nil {
		lift = g.SurfaceHeight(hx, hy)
	}
	return image.Pt(int(math.Round(x*z)), int(math.Round((y-lift)*z)))
}

// Save serialises and writes the level to Path. It returns the bytes written.
func (e *Editor) Save() ([]byte, error) {
	if e.Path == "" {
		return nil, fmt.Errorf("level has no path")
	}
	if e.GMap != nil {
		return e.saveGMap()
	}
	data := e.Level.Encode()
	if err := fsutil.WriteFile(e.Path, data); err != nil {
		return nil, err
	}
	e.Dirty = false
	return data, nil
}

// SaveAs writes to a new path.
func (e *Editor) SaveAs(path string) ([]byte, error) {
	e.Path = path
	e.Name = filepath.Base(path)
	return e.Save()
}

// Data serialises the level without writing it.
func (e *Editor) Data() []byte {
	if e.GMap != nil {
		return e.GMap.SaveText()
	}
	return e.Level.Encode()
}

// TerrainHeightAt returns the interpolated terrain height at world pixels.
func (e *Editor) TerrainHeightAt(px, py int) float64 {
	if e.GMap != nil && e.GMap.Width > 0 && e.GMap.Height > 0 {
		return e.GMap.MemberHeight(0, 0, px, py)
	}
	if e.Level.Heights == nil {
		return 0
	}
	fx := float64(px) / 128
	fy := float64(py) / 128
	x0, y0 := int(math.Floor(fx)), int(math.Floor(fy))
	if x0 > 7 {
		x0 = 7
	}
	if y0 > 7 {
		y0 = 7
	}
	tx, ty := fx-float64(x0), fy-float64(y0)
	h := func(x, y int) float64 {
		if x < 0 || y < 0 || x > 8 || y > 8 {
			return 0
		}
		return e.Level.Heights[y*9+x]
	}
	return (h(x0, y0)*(1-tx)+h(x0+1, y0)*tx)*(1-ty) + (h(x0, y0+1)*(1-tx)+h(x0+1, y0+1)*tx)*ty
}

// TerrainOffset returns the vertical pixel offset used to warp a tile.
func (e *Editor) TerrainOffset(tx, ty int) int {
	if e.Terrain() == nil {
		return 0
	}
	return -int(math.Round(e.TerrainHeightAt(tx*16+8, ty*16+16) * 16))
}

// Touch invalidates the cached level bitmaps.
func (e *Editor) Touch() { e.rev++ }

// Revision changes whenever the level tiles need to be composited again.
func (e *Editor) Revision() int { return e.rev }

// DrawTiles paints the chunks of the level that overlap view, keeping every texture within GPU size limits.
func (e *Editor) DrawTiles(ops *op.Ops, view image.Rectangle, origin image.Point, zoom float64, nearest bool) {
	area := view.Sub(origin).Intersect(image.Rect(0, 0, Scaled(e.Level.Width*16, zoom), Scaled(e.Level.Height*16, zoom)))
	if e.Tileset == nil || area.Empty() {
		return
	}
	size, detail := Scaled(chunkTiles*16, zoom), 1<<(bits.Len(uint(max(1, min(16, int(1/zoom)))))-1)
	shown := image.Rect(area.Min.X/size, area.Min.Y/size, (area.Max.X-1)/size+1, (area.Max.Y-1)/size+1)
	if e.chunks == nil {
		e.chunks = map[image.Point]levelChunk{}
	}
	if len(e.chunks) > shown.Dx()*shown.Dy()+32 {
		maps.DeleteFunc(e.chunks, func(at image.Point, _ levelChunk) bool { return !at.In(shown) })
	}
	for cy := shown.Min.Y; cy < shown.Max.Y; cy++ {
		for cx := shown.Min.X; cx < shown.Max.X; cx++ {
			at := image.Pt(cx, cy)
			chunk, ok := e.chunks[at]
			if !ok || chunk.rev != e.rev || chunk.detail != detail {
				tiles := image.Rectangle{Min: at.Mul(chunkTiles), Max: at.Add(image.Pt(1, 1)).Mul(chunkTiles)}.Intersect(image.Rect(0, 0, e.Level.Width, e.Level.Height))
				if sum := e.tileSum(tiles); !ok || chunk.sum != sum || chunk.detail != detail || chunk.tileset != e.Tileset {
					chunk = levelChunk{detail: detail, sum: sum, tileset: e.Tileset, op: paint.NewImageOp(e.Bitmap(tiles, detail))}
				}
				chunk.rev = e.rev
				e.chunks[at] = chunk
			}
			bounds := image.Rectangle{Max: chunk.op.Size()}
			ui.DrawImageOp(ops, chunk.op, bounds, ScaledRect(bounds, float64(detail)*zoom).Add(origin).Add(at.Mul(size)), nearest)
		}
	}
}

// tileSum fingerprints the visible tiles inside a tile rectangle.
func (e *Editor) tileSum(tiles image.Rectangle) uint64 {
	sum := uint64(14695981039346656037)
	for li, layer := range e.Level.Layers {
		if li < len(e.Visible) && !e.Visible[li] {
			continue
		}
		sum = (sum ^ uint64(li+1)) * 1099511628211
		for ty := tiles.Min.Y; ty < tiles.Max.Y; ty++ {
			for _, idx := range layer.Tiles[ty*e.Level.Width+tiles.Min.X : ty*e.Level.Width+tiles.Max.X] {
				sum = (sum ^ uint64(uint32(idx))) * 1099511628211
			}
		}
	}
	return sum
}

// tileSheet returns the tileset as RGBA shrunk by detail, so chunks composite at their final size.
func (e *Editor) tileSheet(detail int) *image.RGBA {
	if e.sheetSource != e.Tileset {
		e.sheets, e.sheetSource = map[int]*image.RGBA{}, e.Tileset
	}
	if sheet := e.sheets[detail]; sheet != nil {
		return sheet
	}
	b := e.Tileset.Bounds()
	sheet := image.NewRGBA(image.Rect(0, 0, b.Dx()/detail, b.Dy()/detail))
	if detail == 1 {
		draw.Draw(sheet, sheet.Rect, e.Tileset, b.Min, draw.Src)
	} else {
		full := e.tileSheet(1)
		xdraw.NearestNeighbor.Scale(sheet, sheet.Rect, full, image.Rect(0, 0, sheet.Rect.Dx()*detail, sheet.Rect.Dy()*detail), xdraw.Src, nil)
	}
	e.sheets[detail] = sheet
	return sheet
}

// Bitmap composites the visible tile layers inside a tile rectangle, shrunk by detail.
func (e *Editor) Bitmap(tiles image.Rectangle, detail int) *image.RGBA {
	size := 16 / detail
	img := image.NewRGBA(image.Rect(0, 0, tiles.Dx()*size, tiles.Dy()*size))
	if e.Tileset == nil {
		return img
	}
	sheet, b := e.tileSheet(detail), e.Tileset.Bounds()
	for li := 0; li < len(e.Level.Layers); li++ {
		if li < len(e.Visible) && !e.Visible[li] {
			continue
		}
		layer := e.Level.Layers[li]
		for ty := tiles.Min.Y; ty < tiles.Max.Y; ty++ {
			for tx := tiles.Min.X; tx < tiles.Max.X; tx++ {
				idx := layer.Tiles[ty*e.Level.Width+tx]
				if idx < 0 {
					if li != 0 {
						continue
					}
					idx = 0
				}
				src := e.TileRect(idx)
				if src.Max.X > b.Max.X || src.Max.Y > b.Max.Y {
					continue
				}
				at := image.Pt(tx-tiles.Min.X, ty-tiles.Min.Y).Mul(size)
				draw.Draw(img, image.Rectangle{Min: at, Max: at.Add(image.Pt(size, size))}, sheet, src.Min.Sub(b.Min).Div(detail), draw.Over)
			}
		}
	}
	return img
}

// Snapshot captures the current state for undo.
func (e *Editor) Snapshot() {
	e.undo = append(e.undo, e.state())
	if len(e.undo) > 100 {
		e.undo = e.undo[len(e.undo)-100:]
	}
	e.redo = nil
}

// Undo restores the previous snapshot.
func (e *Editor) Undo() bool {
	if len(e.undo) == 0 {
		return false
	}
	s := e.undo[len(e.undo)-1]
	e.undo = e.undo[:len(e.undo)-1]
	e.redo = append(e.redo, e.state())
	e.restore(s)
	e.Dirty = true
	e.Touch()
	return true
}

// Redo restores an undone snapshot.
func (e *Editor) Redo() bool {
	if len(e.redo) == 0 {
		return false
	}
	s := e.redo[len(e.redo)-1]
	e.redo = e.redo[:len(e.redo)-1]
	e.undo = append(e.undo, e.state())
	e.restore(s)
	e.Dirty = true
	e.Touch()
	return true
}

func (e *Editor) state() snapshot {
	return snapshot{level: cloneLevel(e.Level), terrain: e.GMap.Clone(), selected: e.Selected, layer: e.Layer, holes: maps.Clone(e.Holes)}
}

func (e *Editor) restore(s snapshot) {
	e.Level, e.Selected, e.Layer, e.Holes = s.level, s.selected, s.layer, s.holes
	if s.terrain != nil {
		e.GMap = s.terrain
	}
}

func cloneLevel(l *levelfmt.Level) *levelfmt.Level {
	if l == nil {
		return nil
	}
	c := *l
	c.Layers = make([]levelfmt.Layer, len(l.Layers))
	for i, layer := range l.Layers {
		c.Layers[i] = levelfmt.Layer{Tiles: append([]int(nil), layer.Tiles...), Visible: layer.Visible}
	}
	c.Objects = append([]levelfmt.Object(nil), l.Objects...)
	if l.Heights != nil {
		h := *l.Heights
		c.Heights = &h
	}
	return &c
}

// Paint sets a brush-shaped block of tiles at tx,ty.
func (e *Editor) Paint(tx, ty, tile int) {
	bw, bh := e.BrushW, e.BrushH
	if bw < 1 {
		bw = 1
	}
	if bh < 1 {
		bh = 1
	}
	tpr := e.TileColumns()
	for y := 0; y < bh; y++ {
		for x := 0; x < bw; x++ {
			t := tile
			if t >= 0 {
				// Brush tiles extend to the right/down from the selected tile.
				t = tile + x + y*tpr
			}
			if t >= 0 && e.Layer == 0 {
				delete(e.Holes, (ty+y)*e.Level.Width+tx+x)
			}
			e.Level.SetTile(e.Layer, tx+x, ty+y, t)
		}
	}
	e.Dirty = true
	e.Touch()
}

// Erase clears a brush-shaped block.
func (e *Editor) Erase(tx, ty int) {
	e.Paint(tx, ty, -1)
}

// Fill performs a flood fill on the active layer.
func (e *Editor) Fill(tx, ty, tile int) {
	if tx < 0 || ty < 0 || tx >= e.Level.Width || ty >= e.Level.Height {
		return
	}
	target := e.Level.GetTile(e.Layer, tx, ty)
	if target == tile {
		return
	}
	type pt struct{ x, y int }
	stack := []pt{{tx, ty}}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if p.x < 0 || p.y < 0 || p.x >= e.Level.Width || p.y >= e.Level.Height {
			continue
		}
		if e.Level.GetTile(e.Layer, p.x, p.y) != target {
			continue
		}
		e.Level.SetTile(e.Layer, p.x, p.y, tile)
		stack = append(stack, pt{p.x + 1, p.y}, pt{p.x - 1, p.y}, pt{p.x, p.y + 1}, pt{p.x, p.y - 1})
	}
	e.Dirty = true
	e.Touch()
}

// SelectedTileCoords converts a canvas position to a tile coordinate.
func (e *Editor) SelectedTileCoords(px, py int) (int, int, bool) {
	x, y := e.LevelPoint(px, py)
	tx, ty := int(math.Floor(x)), int(math.Floor(y))
	if tx < 0 || ty < 0 || tx >= e.Level.Width || ty >= e.Level.Height {
		return tx, ty, false
	}
	return tx, ty, true
}

// CenterView centres the level in a viewport.
func (e *Editor) CenterView(w, h int) {
	e.PanX = (w - Scaled(e.Level.Width*16, e.Scale())) / 2
	e.PanY = (h - Scaled(e.Level.Height*16, e.Scale())) / 2
}

// ZoomAt changes zoom level and keeps the world point under (ax, ay) stable.
func (e *Editor) ZoomAt(delta, ax, ay int) {
	old := e.Scale()
	z := ZoomStep(old, delta)
	if z == old {
		return
	}
	e.PanX = ax - Scaled(ax-e.PanX, z/old)
	e.PanY = ay - Scaled(ay-e.PanY, z/old)
	e.Zoom = z
}

// ZoomBy changes zoom and keeps the viewport centre stable.
func (e *Editor) ZoomBy(delta, w, h int) {
	e.ZoomAt(delta, w/2, h/2)
}

// AddObject appends an object and marks dirty.
func (e *Editor) AddObject(o levelfmt.Object) {
	e.Level.AddObject(o)
	e.Dirty = true
	e.Touch()
}

// NonEmptyLayers reports how many layers contain tiles.
func (e *Editor) NonEmptyLayers() int {
	n := 0
	for _, l := range e.Level.Layers {
		for _, t := range l.Tiles {
			if t >= 0 {
				n++
				break
			}
		}
	}
	if n == 0 {
		n = 1
	}
	return n
}

// Title returns the document title including the dirty marker.
func (e *Editor) Title() string {
	t := e.Name
	if t == "" {
		t = "untitled.nw"
	}
	if e.Dirty {
		return "*" + t
	}
	return t
}

// Ext returns the lower-case extension.
func (e *Editor) Ext() string { return strings.ToLower(filepath.Ext(e.Path)) }

// ReloadTileset loads the tileset image again without marking the level changed.
func (e *Editor) ReloadTileset() {
	if e.ownTileset != "" {
		e.TilesetName, e.Level.TilesetName = e.ownTileset, e.ownTileset
	}
	e.loadTileset()
	e.Touch()
}
