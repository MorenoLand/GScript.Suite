//go:build !js

package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/mcp"
)

var mcpTilesetName = regexp.MustCompile(`^[\w.\-]+$`)

type mcpFoundTileObject struct {
	group, name string
	object      *level.TileObject
}

func (a *App) mcpTileObject(name, group string) (mcpFoundTileObject, error) {
	a.ensureTileObjects()
	for _, g := range a.tileGroups {
		if group != "" && !strings.EqualFold(g, group) {
			continue
		}
		for _, n := range a.tileNames[g] {
			if o := a.tileObjs[g][n]; o != nil && strings.EqualFold(n, name) {
				return mcpFoundTileObject{g, n, o}, nil
			}
		}
	}
	where := ""
	if group != "" {
		where = fmt.Sprintf(" in group %q", group)
	}
	return mcpFoundTileObject{}, mcp.Failf("No tile object named %q%s. Call level_list_tile_objects for the names.", name, where)
}

func mcpLibraryName(value, what string) (string, error) {
	name := strings.TrimSpace(value)
	if name == "" {
		return "", mcp.Failf("%s must not be empty.", what)
	}
	if strings.ContainsAny(name, "<>&\"'\\\r\n") {
		return "", mcp.Failf(`%s %q cannot be used: leave out < > & quotes and backslashes.`, what, name)
	}
	return name, nil
}

func mcpTileRows(value any, what string) ([][]int, error) {
	rows, _ := value.([]any)
	var out [][]int
	for _, row := range rows {
		cells, _ := row.([]any)
		if len(cells) == 0 {
			out = nil
			break
		}
		line := make([]int, len(cells))
		for i, cell := range cells {
			n, ok := cell.(float64)
			if !ok || n != math.Trunc(n) || n < -1 || n > mcpMaxTile {
				return nil, mcp.Failf("%s must hold tile indices from 0 to %d, or -1 for a tile left as it is.", what, mcpMaxTile)
			}
			line[i] = int(n)
		}
		out = append(out, line)
	}
	switch {
	case len(out) == 0:
		return nil, mcp.Failf("%s must be rows of tile indices, at least one row with at least one tile.", what)
	case len(out) > level.MemberSize || len(out[0]) > level.MemberSize:
		return nil, mcp.Failf("%s is %dx%d; a tile object is at most %dx%d.", what, len(out[0]), len(out), level.MemberSize, level.MemberSize)
	case slices.ContainsFunc(out, func(row []int) bool { return len(row) != len(out[0]) }):
		return nil, mcp.Failf("%s has rows of different lengths; every row must have %d tiles like the first.", what, len(out[0]))
	}
	return out, nil
}

func (a *App) mcpPutTileObject(group, name string, tiles [][]int) {
	a.ensureTileGroup(group)
	a.ensureTileObjectName(group, name)
	a.tileObjs[group][name] = &level.TileObject{Width: len(tiles[0]), Height: len(tiles), Tiles: tiles}
}

func (a *App) mcpDropTileGroup(group string) {
	delete(a.tileObjs, group)
	delete(a.tileNames, group)
	a.tileGroups = slices.DeleteFunc(a.tileGroups, func(g string) bool { return g == group })
}

func (a *App) mcpUserTileObjects() (map[string]level.TileObjectGroup, int) {
	data, count := map[string]level.TileObjectGroup{}, 0
	for g, objects := range a.tileObjs {
		for n, o := range objects {
			if a.tileBuiltin[g+"/"+n] || o == nil {
				continue
			}
			if data[g] == nil {
				data[g] = level.TileObjectGroup{}
			}
			data[g][n], count = o, count+1
		}
	}
	return data, count
}

func (a *App) mcpTilesetUsers(name string) []string {
	users := []string{}
	for _, d := range a.mcpLevels() {
		used := d.Level.TilesetName
		if used == "" {
			used = "pics1.png"
		}
		if strings.EqualFold(used, name) {
			users = append(users, mcpDocName(d))
		}
	}
	return users
}

func mcpDescribeTiledef(d level.Tiledef) map[string]any {
	kind := "tileset"
	if d.Overlay {
		kind = "overlay"
	}
	return map[string]any{"image": d.Image, "prefix": d.Prefix, "kind": kind, "x": d.X, "y": d.Y, "visible": d.Visible}
}

func mcpManagedTiledefs(ed *level.Editor) []map[string]any {
	out := []map[string]any{}
	for i, d := range ed.Tiledefs {
		info := mcpDescribeTiledef(d)
		info["index"] = i
		out = append(out, info)
	}
	return out
}

func mcpBuildTiledef(from mcp.Args, base level.Tiledef) level.Tiledef {
	if from.Has("image") {
		base.Image = strings.TrimSpace(from.Str("image"))
	}
	if from.Has("prefix") {
		base.Prefix = from.Str("prefix")
	}
	if from.Has("kind") {
		base.Overlay = from.Str("kind") == "overlay"
	}
	base.X, base.Y, base.Visible = from.IntOr("x", base.X), from.IntOr("y", base.Y), from.BoolOr("visible", base.Visible)
	return base
}

func (a *App) mcpApplyTiledefs(t *mcpTarget) map[string]any {
	before := t.ed.TilesetName
	applied, missing := t.ed.ApplyTiledefs()
	if t.ed.TilesetName != before {
		a.mcpCommit(t, false)
	} else {
		t.ed.Touch()
	}
	result := map[string]any{"tiledefs_applied": applied}
	if len(missing) > 0 {
		result["tiledef_warning"] = fmt.Sprintf("The image of a tile definition did not load (%s): check that it exists in the workspace folder (workspace_find_files).", strings.Join(missing, ", "))
	}
	return result
}

func (a *App) registerTileLibraryTools(r *mcp.Registry) {
	r.Tool("level_list_tile_objects", func(args mcp.Args) (any, error) {
		a.ensureTileObjects()
		group, groups := args.Str("group"), map[string]any{}
		for _, g := range a.tileGroups {
			if group != "" && !strings.EqualFold(g, group) {
				continue
			}
			list := []any{}
			for _, n := range a.tileNames[g] {
				o := a.tileObjs[g][n]
				switch {
				case o == nil:
				case args.Bool("include_tiles"):
					info := map[string]any{"name": n, "width": o.Width, "height": o.Height, "tiles": o.Tiles}
					if a.tileBuiltin[g+"/"+n] {
						info["built_in"] = true
					}
					list = append(list, info)
				default:
					list = append(list, fmt.Sprintf("%s (%dx%d)", n, o.Width, o.Height))
				}
			}
			if len(list) > 0 || group != "" {
				groups[g] = list
			}
		}
		if group != "" && len(groups) == 0 {
			return nil, mcp.Failf("No tile object group %q. Groups: %s.", group, strings.Join(a.tileGroups, ", "))
		}
		return groups, nil
	})
	r.Tool("level_place_tile_object", func(args mcp.Args) (any, error) {
		t, err := a.mcpUse(args.Str("level"))
		if err != nil {
			return nil, err
		}
		list := args.Objects("placements")
		if args.Has("name") {
			if !args.Has("x") || !args.Has("y") {
				return nil, mcp.Failf("Give x and y with name.")
			}
			list = append([]mcp.Args{args}, list...)
		}
		if len(list) == 0 {
			return nil, mcp.Failf("Give name, x and y, or a placements array.")
		}
		type stamp struct {
			x, y, w, h, covered int
			found               mcpFoundTileObject
			overlaps            []string
		}
		var stamps []*stamp
		for _, item := range list {
			found, err := a.mcpTileObject(item.Str("name"), args.Str("group"))
			if err != nil {
				return nil, err
			}
			s := &stamp{x: item.Int("x"), y: item.Int("y"), h: len(found.object.Tiles), found: found}
			for _, row := range found.object.Tiles {
				s.w = max(s.w, len(row))
			}
			if err := mcpCheckRegion(t, s.x, s.y, s.w, s.h); err != nil {
				return nil, err
			}
			stamps = append(stamps, s)
		}
		layer := args.Int("layer")
		if err := mcpLayer(t, layer); err != nil {
			return nil, err
		}
		ground, taken := mcpCommonTile(t, layer), map[[2]int]string{}
		t.ed.Snapshot()
		for _, s := range stamps {
			for row, line := range s.found.object.Tiles {
				for column, tile := range line {
					if tile < 0 {
						continue
					}
					at := [2]int{s.x + column, s.y + row}
					if other, ok := taken[at]; ok {
						if !slices.Contains(s.overlaps, other) {
							s.overlaps = append(s.overlaps, other)
						}
					} else if t.tile(layer, at[0], at[1]) != ground {
						s.covered++
					}
					taken[at] = fmt.Sprintf("%s at %d,%d", s.found.name, s.x, s.y)
					t.ed.Level.SetTile(layer, t.ox+at[0], t.oy+at[1], tile)
				}
			}
		}
		a.mcpCommit(t, false)
		placed, damaged := []map[string]any{}, false
		for _, s := range stamps {
			out := map[string]any{"name": s.found.name, "x": s.x, "y": s.y, "width": s.w, "height": s.h}
			if len(s.overlaps) > 0 {
				out["overlaps"], damaged = s.overlaps, true
			}
			if s.covered > 0 {
				out["replaced_tiles"], damaged = s.covered, true
			}
			placed = append(placed, out)
		}
		result := map[string]any{"level": t.label(), "layer": layer, "placed": placed}
		if damaged {
			result["warning"] = "`overlaps` lists stamps of this call that share tiles; `replaced_tiles` counts tiles that were not plain ground before (water, cliffs, paths or something placed earlier). Look at a level_screenshot of the area and undo with level_undo if a stamp cut into something."
		}
		return result, nil
	})
	r.Tool("level_create_tile_object", func(args mcp.Args) (any, error) {
		a.ensureTileObjects()
		name, err := mcpLibraryName(args.Str("name"), "name")
		if err != nil {
			return nil, err
		}
		group := args.Str("group")
		if !args.Has("group") {
			group = "Default"
		}
		if group, err = mcpLibraryName(group, "group"); err != nil {
			return nil, err
		}
		if a.tileBuiltin[group+"/"+name] {
			return nil, mcp.Failf("%q in group %q is a built-in tile object and cannot be replaced. Choose another name or group.", name, group)
		}
		rect := []bool{args.Has("x"), args.Has("y"), args.Has("width"), args.Has("height")}
		var tiles [][]int
		if args.Has("tiles") {
			if slices.Contains(rect, true) {
				return nil, mcp.Failf("Give tiles, or a rectangle of a level (x, y, width, height), not both.")
			}
			if tiles, err = mcpTileRows(args["tiles"], "tiles"); err != nil {
				return nil, err
			}
		} else {
			if slices.Contains(rect, false) {
				return nil, mcp.Failf("Give the rectangle to save (x, y, width, height), or tiles.")
			}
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
			tiles = mcpRows(t, layer, x, y, w, h)
		}
		a.mcpPutTileObject(group, name, tiles)
		a.saveTileObjects()
		return map[string]any{"saved": name, "group": group, "width": len(tiles[0]), "height": len(tiles)}, nil
	})
	r.Tool("level_delete_tile_object", func(args mcp.Args) (any, error) {
		a.ensureTileObjects()
		name, group := args.Str("name"), args.Str("group")
		if !args.Has("group") {
			group = "Default"
		}
		objects := a.tileObjs[group]
		if args.Bool("whole_group") {
			switch {
			case name != "":
				return nil, mcp.Failf("Give name to delete one tile object, or whole_group to delete the group, not both.")
			case objects == nil:
				return nil, mcp.Failf("There is no tile object group %q. Groups: %s.", group, strings.Join(a.tileGroups, ", "))
			case group == "Default":
				return nil, mcp.Failf(`The group "Default" always exists; delete its tile objects one by one.`)
			}
			removed := slices.Sorted(maps.Keys(objects))
			builtIn := slices.DeleteFunc(slices.Clone(removed), func(n string) bool { return !a.tileBuiltin[group+"/"+n] })
			if len(builtIn) > 0 {
				more := ""
				if len(builtIn) > 4 {
					more = ", ..."
				}
				return nil, mcp.Failf("%q holds built-in tile objects (%s%s) and cannot be deleted.", group, strings.Join(builtIn[:min(4, len(builtIn))], ", "), more)
			}
			a.mcpDropTileGroup(group)
			a.normalizeTileSelection()
			a.saveTileObjects()
			return map[string]any{"deleted_group": group, "objects_removed": removed}, nil
		}
		if name == "" {
			return nil, mcp.Failf("Give the name of the tile object to delete, or whole_group: true.")
		}
		if objects == nil || objects[name] == nil {
			return nil, mcp.Failf("There is no tile object %q in group %q. level_list_tile_objects shows what exists.", name, group)
		}
		if a.tileBuiltin[group+"/"+name] {
			return nil, mcp.Failf("%q in group %q is a built-in tile object and cannot be deleted.", name, group)
		}
		delete(objects, name)
		a.tileNames[group] = slices.DeleteFunc(a.tileNames[group], func(n string) bool { return n == name })
		result := map[string]any{"deleted": name, "group": group}
		if len(objects) == 0 && group != "Default" {
			a.mcpDropTileGroup(group)
			result["group_removed"] = true
		}
		a.normalizeTileSelection()
		a.saveTileObjects()
		return result, nil
	})
	r.Tool("level_export_tile_objects", func(args mcp.Args) (any, error) {
		a.ensureTileObjects()
		data, count := a.mcpUserTileObjects()
		target := args.Str("path")
		if target == "" {
			return map[string]any{"groups": len(data), "objects": count, "library": data}, nil
		}
		target, err := mcpAbsolute(target, "path")
		if err != nil {
			return nil, err
		}
		if !strings.EqualFold(filepath.Ext(target), ".json") {
			return nil, mcp.Failf("path must end in .json, got %q.", filepath.Base(target))
		}
		text, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return nil, err
		}
		if err := mcpWriteFile(target, text); err != nil {
			return nil, err
		}
		return map[string]any{"saved": mcpSlash(target), "groups": len(data), "objects": count}, nil
	})
	r.Tool("level_import_tile_objects", func(args mcp.Args) (any, error) {
		a.ensureTileObjects()
		target := args.Str("path")
		if (target != "") == args.Has("library") {
			return nil, mcp.Failf("Give path or library, one of them.")
		}
		var library any = args["library"]
		if target != "" {
			target, err := mcpAbsolute(target, "path")
			if err != nil {
				return nil, err
			}
			data, err := os.ReadFile(target)
			if err != nil {
				return nil, mcp.Failf("No such file: %s", target)
			}
			if err := json.Unmarshal(data, &library); err != nil {
				return nil, mcp.Failf("%s is not valid JSON: %v", filepath.Base(target), err)
			}
		}
		groups, ok := library.(map[string]any)
		if !ok {
			return nil, mcp.Failf("A tile object library is an object of groups, each an object of named tile objects.")
		}
		type entry struct {
			group, name string
			tiles       [][]int
		}
		var incoming []entry
		var skipped, used []string
		for _, group := range slices.Sorted(maps.Keys(groups)) {
			objects, ok := groups[group].(map[string]any)
			if !ok {
				return nil, mcp.Failf("Group %q must be an object of named tile objects.", group)
			}
			if _, err := mcpLibraryName(group, "A group name"); err != nil {
				return nil, err
			}
			for _, name := range slices.Sorted(maps.Keys(objects)) {
				if _, err := mcpLibraryName(name, fmt.Sprintf("A tile object name in group %q", group)); err != nil {
					return nil, err
				}
				if a.tileBuiltin[group+"/"+name] {
					skipped = append(skipped, group+"/"+name)
					continue
				}
				object, _ := objects[name].(map[string]any)
				tiles, err := mcpTileRows(object["tiles"], fmt.Sprintf("%q in group %q: tiles", name, group))
				if err != nil {
					return nil, err
				}
				incoming = append(incoming, entry{group, name, tiles})
			}
		}
		if len(incoming) == 0 {
			if len(skipped) > 0 {
				return nil, mcp.Failf("Nothing to import: %s are built-in tile objects.", strings.Join(skipped, ", "))
			}
			return nil, mcp.Failf("Nothing to import: the library is empty.")
		}
		for _, e := range incoming {
			a.mcpPutTileObject(e.group, e.name, e.tiles)
			if !slices.Contains(used, e.group) {
				used = append(used, e.group)
			}
		}
		a.normalizeTileSelection()
		a.saveTileObjects()
		result := map[string]any{"imported": len(incoming), "groups": used}
		if len(skipped) > 0 {
			result["skipped_built_in"] = skipped
		}
		return result, nil
	})
	r.Tool("level_set_tileset", func(args mcp.Args) (any, error) {
		t, err := a.mcpUse(args.Str("level"))
		if err != nil {
			return nil, err
		}
		a.ensureTilesets()
		name := args.Str("tileset")
		if t.ed.SetTileset(name) != nil {
			return nil, mcp.Failf("Tileset image %q was not found among the bundled tilesets or in the workspace folder.", name)
		}
		if args.Has("tileset_type") {
			t.ed.Level.TilesetType, t.ed.TilesetType = args.Int("tileset_type"), args.Int("tileset_type")
		}
		a.mcpCommit(t, false)
		size := t.ed.Tileset.Bounds().Size()
		return map[string]any{"level": t.name(), "tileset": name, "tileset_type": t.ed.Level.TilesetType, "image_size": fmt.Sprintf("%dx%d", size.X, size.Y)}, nil
	})
	r.Tool("level_list_tilesets", func(mcp.Args) (any, error) {
		list := []map[string]any{}
		for _, name := range a.tilesetNames() {
			kind := "custom"
			if slices.Contains(bundledTilesets, name) {
				kind = "bundled"
			}
			list = append(list, map[string]any{"name": name, "kind": kind, "used_by": a.mcpTilesetUsers(name)})
		}
		return map[string]any{"tilesets": list}, nil
	})
	r.Tool("level_add_tileset", func(args mcp.Args) (any, error) {
		target, err := mcpAbsolute(args.Str("path"), "path")
		if err != nil {
			return nil, err
		}
		name, ext := filepath.Base(target), strings.ToLower(filepath.Ext(target))
		switch {
		case ext != ".png" && ext != ".gif":
			return nil, mcp.Failf("A tileset is a .png or .gif image, got %q.", name)
		case !mcpTilesetName.MatchString(name):
			return nil, mcp.Failf("%q cannot be used as a tileset name: use letters, digits, dots, dashes and underscores, without spaces. Rename the file.", name)
		case slices.Contains(bundledTilesets, strings.ToLower(name)):
			return nil, mcp.Failf("%q is the name of a tileset that ships with the app. Rename the file.", name)
		}
		data, err := os.ReadFile(target)
		if err != nil {
			return nil, mcp.Failf("No such file: %s", target)
		}
		var t *mcpTarget
		if args.Bool("use") {
			if t, err = a.mcpUse(args.Str("level")); err != nil {
				return nil, err
			}
		}
		config, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, mcp.Failf("%s could not be read as an image.", name)
		}
		var remembered any = true
		if !a.setTileset(name, data) {
			remembered = "only until the app closes: the image could not be stored. Keep the file in the workspace folder instead."
		}
		result := map[string]any{"name": name, "image_size": fmt.Sprintf("%dx%d", config.Width, config.Height), "remembered": remembered}
		if t != nil {
			if err := t.ed.SetTileset(name); err != nil {
				return nil, mcp.Failf("%s could not be used: %v", name, err)
			}
			a.mcpCommit(t, false)
			result["used_by"] = t.name()
		}
		return result, nil
	})
	r.Tool("level_remove_tileset", func(args mcp.Args) (any, error) {
		names, wanted := a.tilesetNames(), args.Str("name")
		i := slices.IndexFunc(names, func(n string) bool { return strings.EqualFold(n, wanted) })
		if i < 0 {
			return nil, mcp.Failf("There is no tileset %q in the list. level_list_tilesets shows them.", wanted)
		}
		name := names[i]
		if slices.Contains(bundledTilesets, name) {
			return nil, mcp.Failf("%s ships with the app and cannot be removed.", name)
		}
		if users := a.mcpTilesetUsers(name); len(users) > 0 {
			who := "those levels"
			if len(users) == 1 {
				who = "that level"
			}
			return nil, mcp.Failf("%s is used by %s. Give %s another tileset first (level_set_tileset).", name, strings.Join(users, ", "), who)
		}
		result := map[string]any{"removed": name}
		if !a.setTileset(name, nil) {
			result["note"] = "It is gone from the list, but the change could not be stored and it may be back when the app is started again."
		}
		return result, nil
	})
	r.Tool("level_get_tiledefs", func(args mcp.Args) (any, error) {
		t, err := a.mcpResolve(args.Str("level"))
		if err != nil {
			return nil, err
		}
		a.mcpObjectIDs(t.ed.Level)
		scripts := []map[string]any{}
		for _, d := range t.ed.ScriptTiledefs() {
			info := mcpDescribeTiledef(d.Tiledef)
			delete(info, "visible")
			if !d.Overlay {
				delete(info, "x")
				delete(info, "y")
			}
			info["npc"], info["applies"] = t.ed.Level.Objects[d.Object].ID, d.Applies
			scripts = append(scripts, info)
		}
		return map[string]any{"level": t.label(), "tileset": t.ed.TilesetName, "managed": mcpManagedTiledefs(t.ed), "from_scripts": scripts}, nil
	})
	r.Tool("level_set_tiledefs", func(args mcp.Args) (any, error) {
		t, err := a.mcpUse(args.Str("level"))
		if err != nil {
			return nil, err
		}
		list, index := slices.Clone(t.ed.Tiledefs), args.IntOr("index", -1)
		switch action := args.Str("action"); action {
		case "add":
			if strings.TrimSpace(args.Str("image")) == "" {
				return nil, mcp.Failf("Give the image of the definition to add.")
			}
			list = append(list, mcpBuildTiledef(args, level.Tiledef{Visible: true}))
		case "update", "delete":
			if index < 0 || index >= len(list) {
				if len(list) == 0 {
					return nil, mcp.Failf("%s has no managed tile definitions.", t.label())
				}
				return nil, mcp.Failf("Give index from 0 to %d (level_get_tiledefs lists them).", len(list)-1)
			}
			if action == "delete" {
				list = slices.Delete(list, index, index+1)
			} else if list[index] = mcpBuildTiledef(args, list[index]); list[index].Image == "" {
				return nil, mcp.Failf("The image must not be empty.")
			}
		case "replace":
			if !args.Has("tiledefs") {
				return nil, mcp.Failf("Give tiledefs: the new list.")
			}
			list = nil
			for _, item := range args.Objects("tiledefs") {
				d := mcpBuildTiledef(item, level.Tiledef{Visible: true})
				if d.Image == "" {
					return nil, mcp.Failf("Every definition needs an image.")
				}
				list = append(list, d)
			}
		default:
			list = nil
		}
		a.ensureTilesets()
		t.ed.Tiledefs = list
		applied := a.mcpApplyTiledefs(t)
		result := map[string]any{"level": t.label(), "tileset": t.ed.TilesetName, "managed": mcpManagedTiledefs(t.ed), "kept_in": "the editor only; the list is not written to the level file"}
		if warning, ok := applied["tiledef_warning"]; ok {
			result["warning"] = warning
		}
		return result, nil
	})
}
