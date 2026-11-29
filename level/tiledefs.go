package level

import (
	"fmt"
	"image"
	"image/draw"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
)

var overlayCanvases = map[string]image.Image{}

var (
	reTiledef  = regexp.MustCompile(`(?i)addtiledef\s*(?:\(\s*["']([^"']+)["']\s*,\s*|([^\s,(]+)\s*,\s*)([^,);]+)\s*,\s*(\d+)`)
	reTiledef2 = regexp.MustCompile(`(?i)addtiledef2\s*\(\s*["']([^"']+)["']\s*,\s*["']([^"']+)["']\s*,\s*(\d+)\s*,\s*(\d+)`)
)

// Tiledef is an image that replaces a level's tileset or is drawn over part of it.
type Tiledef struct {
	Image   string
	Prefix  string
	Overlay bool
	X, Y    int
	Visible bool
}

// ScriptTiledef is a tile definition an NPC script declares.
type ScriptTiledef struct {
	Tiledef
	Object  int
	Applies bool
}

// ScriptTiledefs lists the addtiledef and addtiledef2 calls of the level's NPCs.
func (e *Editor) ScriptTiledefs() []ScriptTiledef {
	name := strings.TrimSuffix(strings.ToLower(e.Name), ".nw")
	matches := func(prefix string) bool {
		switch p := strings.TrimSuffix(strings.ToLower(prefix), ".nw"); p {
		case "this.level", "this.level.name", "this.gmap", "this.gmap.name":
			return true
		default:
			return strings.HasPrefix(name, p)
		}
	}
	var out []ScriptTiledef
	for i, o := range e.Level.Objects {
		if o.Type != levelfmt.ObjNPC {
			continue
		}
		for _, m := range reTiledef.FindAllStringSubmatch(o.Code, -1) {
			prefix := strings.NewReplacer(`"`, "", "'", "").Replace(strings.TrimSpace(m[3]))
			out = append(out, ScriptTiledef{Tiledef{Image: strings.TrimSpace(m[1] + m[2]), Prefix: prefix, Visible: true}, i, matches(prefix)})
		}
		for _, m := range reTiledef2.FindAllStringSubmatch(o.Code, -1) {
			x, _ := strconv.Atoi(m[3])
			y, _ := strconv.Atoi(m[4])
			prefix := strings.TrimSpace(m[2])
			out = append(out, ScriptTiledef{Tiledef{Image: strings.TrimSpace(m[1]), Prefix: prefix, Overlay: true, X: x, Y: y, Visible: true}, i, prefix == "" || matches(prefix)})
		}
	}
	return out
}

func tilesetImage(name string) (image.Image, error) {
	return assets.Image(filepath.Join("images", name))
}

// ApplyTiledefs rebuilds the tileset from the managed and scripted definitions and reports the images it could not load.
func (e *Editor) ApplyTiledefs() (bool, []string) {
	own := e.ownTileset
	if own == "" {
		own = e.TilesetName
	}
	if own == "" {
		own = "pics1.png"
	}
	base, overlays := "", []Tiledef(nil)
	add := func(d Tiledef) {
		if d.Overlay {
			overlays = append(overlays, d)
		} else if base == "" {
			base = d.Image
		}
	}
	for _, d := range e.Tiledefs {
		if d.Visible {
			add(d)
		}
	}
	for _, d := range e.ScriptTiledefs() {
		if d.Applies {
			add(d.Tiledef)
		}
	}
	if base == "" && len(overlays) == 0 {
		if e.ownTileset != "" {
			e.TilesetName, e.Level.TilesetName, e.ownTileset = own, own, ""
			if img, err := tilesetImage(own); err == nil {
				e.Tileset = img
			}
			e.Touch()
		}
		return false, nil
	}
	name := base
	if name == "" {
		name = own
	}
	img, err := tilesetImage(name)
	if err != nil {
		return false, []string{name}
	}
	var missing []string
	if len(overlays) > 0 {
		key := fmt.Sprintf("%p", img)
		var images []image.Image
		var at []image.Point
		for _, d := range overlays {
			over, err := tilesetImage(d.Image)
			if err != nil {
				missing = append(missing, d.Image)
				continue
			}
			images, at = append(images, over), append(at, image.Pt(d.X, d.Y))
			key += fmt.Sprintf("|%p%v", over, at[len(at)-1])
		}
		if cached, ok := overlayCanvases[key]; ok {
			img = cached
		} else {
			canvas := image.NewNRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
			draw.Draw(canvas, canvas.Bounds(), img, img.Bounds().Min, draw.Src)
			for i, over := range images {
				draw.Draw(canvas, image.Rectangle{Max: over.Bounds().Size()}.Add(at[i]), over, over.Bounds().Min, draw.Over)
			}
			assets.Retain(canvas)
			overlayCanvases[key], img = canvas, canvas
		}
	}
	e.ownTileset = own
	if base != "" {
		e.TilesetName, e.Level.TilesetName = base, base
	}
	e.Tileset = img
	e.Touch()
	return true, missing
}
