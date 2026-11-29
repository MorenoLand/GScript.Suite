package app

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

var bundledTilesets = []string{"pics1.png", "picso.png", "picso2-sky.png", "zlttp_tiles_lightworld_day.png"}

func (a *App) ensureTilesets() {
	if a.tilesets != nil {
		return
	}
	a.tilesets = map[string][]byte{}
	if data := a.readTilesetStore(); len(data) > 0 && json.Unmarshal(data, &a.tilesets) != nil {
		a.tilesets = map[string][]byte{}
	}
	for name, data := range a.tilesets {
		assets.SetCustomImage(name, data)
	}
}

func (a *App) customTilesetNames() []string {
	a.ensureTilesets()
	var names []string
	for name := range a.tilesets {
		names = append(names, name)
	}
	slices.SortFunc(names, func(x, y string) int { return strings.Compare(strings.ToLower(x), strings.ToLower(y)) })
	return names
}

func (a *App) tilesetNames() []string {
	names := append(slices.Clone(bundledTilesets), a.customTilesetNames()...)
	rank := func(n string) int {
		if i := slices.Index(a.tilesetOrder, n); i >= 0 {
			return i
		}
		return len(a.tilesetOrder)
	}
	slices.SortStableFunc(names, func(x, y string) int { return rank(x) - rank(y) })
	return names
}

// setTileset remembers a custom tileset image, or forgets it when data is nil, and reports whether the list was stored.
func (a *App) setTileset(name string, data []byte) bool {
	a.ensureTilesets()
	if data == nil {
		delete(a.tilesets, name)
	} else {
		a.tilesets[name] = data
	}
	assets.SetCustomImage(name, data)
	stored, err := json.Marshal(a.tilesets)
	return err == nil && a.writeTilesetStore(stored)
}
