//go:build !js

package app

import (
	"fmt"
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

const (
	mcpMaxTile   = 4095
	mcpGrassTile = 4031
	mcpMaxLayers = 8
)

var mcpLevelName = regexp.MustCompile(`(?i)\.(nw|graal|zelda)$`)

type mcpTarget struct {
	doc                 *Doc
	ed                  *level.Editor
	index, ox, oy, w, h int
	member              int
	warning             string
}

func (t *mcpTarget) name() string { return mcpDocName(t.doc) }

func (t *mcpTarget) label() string {
	if t.member >= 0 {
		return fmt.Sprintf("%s (in %s)", t.ed.Members[t.member].Name, t.name())
	}
	return t.name()
}

func (t *mcpTarget) holds(o levelfmt.Object) bool {
	return o.X >= float64(t.ox) && o.X < float64(t.ox+t.w) && o.Y >= float64(t.oy) && o.Y < float64(t.oy+t.h)
}

func (t *mcpTarget) tile(layer, x, y int) int { return t.ed.Level.GetTile(layer, t.ox+x, t.oy+y) }

func (a *App) mcpLevels() (docs []*Doc) {
	for _, d := range a.docs {
		if d.Level != nil {
			docs = append(docs, d)
		}
	}
	return docs
}

func mcpEntryPath(ed *level.Editor) string {
	if filepath.IsAbs(ed.Path) {
		return ed.Path
	}
	return ""
}

func mcpStem(name string) string { return strings.TrimSuffix(name, filepath.Ext(name)) }

func (a *App) mcpResolve(ref string) (*mcpTarget, error) {
	docs := a.mcpLevels()
	if len(docs) == 0 {
		return nil, mcp.Failf("No level is open. Create one with level_new or gmap_new, or open one with level_open.")
	}
	target := func(i, member int) *mcpTarget {
		t := &mcpTarget{doc: docs[i], ed: docs[i].Level, index: i, member: member, w: docs[i].Level.Level.Width, h: docs[i].Level.Level.Height}
		if member >= 0 {
			m := t.ed.Members[member]
			t.ox, t.oy, t.w, t.h = m.X*level.MemberSize, m.Y*level.MemberSize, level.MemberSize, level.MemberSize
		}
		return t
	}
	find := func(match func(d *Doc) bool) (*mcpTarget, bool) {
		if i := slices.IndexFunc(docs, match); i >= 0 {
			return target(i, -1), true
		}
		return nil, false
	}
	if ref == "" {
		if t, ok := find(func(d *Doc) bool { return a.active >= 0 && a.active < len(a.docs) && a.docs[a.active] == d }); ok {
			return t, nil
		}
		return target(len(docs)-1, -1), nil
	}
	if n, err := strconv.Atoi(ref); err == nil && n >= 0 && n < len(docs) {
		return target(n, -1), nil
	}
	if t, ok := find(func(d *Doc) bool { return strings.EqualFold(mcpDocName(d), ref) }); ok {
		return t, nil
	}
	if t, ok := find(func(d *Doc) bool {
		return mcpEntryPath(d.Level) != "" && strings.EqualFold(filepath.Clean(d.Level.Path), filepath.Clean(ref))
	}); ok {
		return t, nil
	}
	for i, d := range docs {
		if m := slices.IndexFunc(d.Level.Members, func(m level.GMapCell) bool {
			return strings.EqualFold(m.Name, ref) || strings.EqualFold(mcpStem(m.Name), ref)
		}); m >= 0 {
			return target(i, m), nil
		}
	}
	if t, ok := find(func(d *Doc) bool { return strings.EqualFold(mcpStem(mcpDocName(d)), ref) }); ok {
		return t, nil
	}
	var open []string
	for i, d := range docs {
		open = append(open, fmt.Sprintf("%d: %s", i, mcpDocName(d)))
	}
	return nil, mcp.Failf("No open level matches %q. Open levels: %s.", ref, strings.Join(open, ", "))
}

// mcpUse resolves a level, shows its tab and notes a tileset that cannot be found.
func (a *App) mcpUse(ref string) (*mcpTarget, error) {
	t, err := a.mcpResolve(ref)
	if err != nil {
		return nil, err
	}
	i := slices.Index(a.docs, t.doc)
	if a.active != i {
		if a.playMode && a.playingLevel != t.ed {
			running := ""
			if a.playingLevel != nil {
				running = a.playingLevel.Name
			}
			return nil, mcp.Failf("Play mode is running in %s. Stop it with play_stop before working on %s.", running, t.name())
		}
		a.active = i
		a.mcpClearSelection()
	}
	if _, err := assets.Image("images/" + t.ed.TilesetName); err != nil && t.ed.TilesetName != "" {
		t.warning = fmt.Sprintf("Tileset image %q was not found in the app or the workspace folder, so the level is drawn with another tileset. Set the workspace with workspace_set_directory or pick a tileset with level_set_tileset.", t.ed.TilesetName)
	}
	return t, nil
}

func (a *App) mcpClearSelection() {
	a.selectedObject, a.selectedObjects = -1, nil
	a.selection.Active = false
}

// mcpCommit finishes an edit: the level is marked unsaved and redrawn.
func (a *App) mcpCommit(t *mcpTarget, objects bool) {
	t.ed.Dirty = true
	t.ed.Touch()
	a.syncDocTitles()
	if objects {
		a.mcpClearSelection()
	}
}

func (a *App) mcpDescribeLevel(t *mcpTarget) map[string]any {
	lv := t.ed.Level
	counts := map[string]int{}
	for _, o := range lv.Objects {
		if t.member < 0 || t.holds(o) {
			counts[string(o.Type)]++
		}
	}
	var layers []map[string]any
	for layer := range lv.Layers {
		n := 0
		for y := range t.h {
			for x := range t.w {
				if t.tile(layer, x, y) >= 0 {
					n++
				}
			}
		}
		layers = append(layers, map[string]any{"layer": layer, "visible": layer >= len(t.ed.Visible) || t.ed.Visible[layer], "tiles": n})
	}
	name, kind := t.name(), "level"
	if t.member >= 0 {
		name, kind = t.ed.Members[t.member].Name, "gmap member"
	} else if t.ed.GMap != nil {
		kind = "gmap"
	}
	tileset := t.ed.TilesetName
	if tileset == "" {
		tileset = "pics1.png"
	}
	info := map[string]any{"name": name, "kind": kind, "index": t.index, "path": mcpSlash(mcpEntryPath(t.ed)), "unsaved": t.ed.Dirty, "active": a.active >= 0 && a.active < len(a.docs) && a.docs[a.active] == t.doc, "width": t.w, "height": t.h, "layers": layers, "tileset": tileset, "tileset_type": lv.TilesetType, "objects": counts}
	switch {
	case t.member >= 0:
		info["gmap"] = map[string]any{"name": t.name(), "offset_x": t.ox, "offset_y": t.oy}
	case t.ed.GMap != nil:
		grid := t.ed.GMap.Grid()
		columns := 0
		for _, row := range grid {
			columns = max(columns, len(row))
		}
		missing := []string{}
		for _, m := range t.ed.Members {
			if m.Level == nil {
				missing = append(missing, m.Name)
			}
		}
		info["gmap"] = map[string]any{"columns": columns, "rows": len(grid), "members": grid, "missing_members": missing, "terrain": t.ed.GMap.HasTerrain}
	default:
		format := lv.SourceFormat
		if format == "" {
			format = "nw"
		}
		info["format"] = format
	}
	return info
}

func (a *App) mcpUniqueLevelName(name string) error {
	for _, d := range a.mcpLevels() {
		if strings.EqualFold(mcpDocName(d), name) {
			return mcp.Failf("A level named %q is already open. Close it first, or choose another name.", name)
		}
	}
	return nil
}

func (a *App) mcpAddLevel(ed *level.Editor) (*mcpTarget, error) {
	ed.CenterView(1100, 700)
	a.addLevelTab(ed)
	a.mcpClearSelection()
	a.syncDocTitles()
	docs := a.mcpLevels()
	return a.mcpUse(strconv.Itoa(slices.Index(docs, a.docs[a.active])))
}

func mcpBundledLevels() []string {
	names := []string{}
	for _, f := range assets.ListFiles("levels") {
		if mcpLevelName.MatchString(f) {
			names = append(names, filepath.Base(f))
		}
	}
	return names
}

func (a *App) mcpOpenBundled(wanted string) (any, error) {
	names := mcpBundledLevels()
	i := slices.IndexFunc(names, func(n string) bool { return strings.EqualFold(n, wanted) })
	if i < 0 {
		i = slices.IndexFunc(names, func(n string) bool { return strings.EqualFold(mcpStem(n), wanted) })
	}
	if i < 0 {
		return nil, mcp.Failf("No example level %q ships with the app. Example levels: %s.", wanted, strings.Join(names, ", "))
	}
	name := names[i]
	for n, d := range a.mcpLevels() {
		if mcpDocName(d) == name && mcpEntryPath(d.Level) == "" && !d.Level.Dirty {
			t, err := a.mcpUse(strconv.Itoa(n))
			if err != nil {
				return nil, err
			}
			return map[string]any{"opened": a.mcpDescribeLevel(t), "already_open": true}, nil
		}
	}
	if err := a.mcpUniqueLevelName(name); err != nil {
		return nil, err
	}
	ed, err := level.OpenBundled(name)
	if err != nil {
		return nil, mcp.Failf("%s could not be read: %v", name, err)
	}
	t, err := a.mcpAddLevel(ed)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"opened": a.mcpDescribeLevel(t), "note": "This is a copy of an example that ships with the app: it has no file yet. Save it with level_save and a path to keep changes."}
	if t.warning != "" {
		result["warning"] = t.warning
	}
	return result, nil
}

func (a *App) mcpOpened(t *mcpTarget) map[string]any {
	result := map[string]any{"opened": a.mcpDescribeLevel(t)}
	if t.warning != "" {
		result["warning"] = t.warning
	}
	return result
}

func (a *App) mcpWriteLevel(d *Doc, target string) ([]string, error) {
	ed, ext := d.Level, strings.ToLower(strings.TrimPrefix(filepath.Ext(target), "."))
	switch {
	case ed.GMap != nil && ext != "gmap":
		return nil, mcp.Failf("%s is a gmap; save it to a path ending in .gmap. Its member levels are written next to it.", mcpDocName(d))
	case ed.GMap == nil && ext != "nw" && ext != "graal" && ext != "zelda":
		return nil, mcp.Failf("Save a level to a path ending in .nw, .graal or .zelda; got %q.", target)
	}
	path, name, format := ed.Path, ed.Name, ed.Level.SourceFormat
	if ed.GMap == nil {
		ed.Level.SourceFormat = ext
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return nil, mcp.Failf("Could not save %s: %v", name, err)
	}
	if _, err := ed.SaveAs(target); err != nil {
		ed.Path, ed.Name, ed.Level.SourceFormat = path, name, format
		return nil, mcp.Failf("Could not save %s: %v", name, err)
	}
	written := []string{filepath.Base(target)}
	for _, m := range ed.Members {
		if m.Level != nil {
			written = append(written, m.File())
		}
	}
	a.syncDocTitles()
	return written, nil
}

func (a *App) registerLevelTools(r *mcp.Registry) {
	a.registerLevelFileTools(r)
	a.registerTileTools(r)
	a.registerTileLibraryTools(r)
	a.registerObjectTools(r)
	a.registerLevelImageTools(r)
	a.registerWorldTools(r)
	a.registerPlayTools(r)
}

func (a *App) registerLevelFileTools(r *mcp.Registry) {
	r.Tool("level_new", func(args mcp.Args) (any, error) {
		name := args.Str("name")
		if !mcpLevelName.MatchString(name) {
			name += ".nw"
		}
		if strings.ContainsAny(name, " \t\r\n\\/") {
			return nil, mcp.Failf("%q is not usable as a level file name: links cannot name a level with spaces or slashes in it. Use something like %q.", name, strings.ToLower(strings.Join(strings.FieldsFunc(name, func(c rune) bool { return strings.ContainsRune(" \t\r\n\\/", c) }), "_")))
		}
		if err := a.mcpUniqueLevelName(name); err != nil {
			return nil, err
		}
		ed := level.New()
		ed.Name, ed.Level.SourceFormat = name, strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
		if fill := args.IntOr("fill_tile", mcpGrassTile); fill >= 0 {
			for i := range ed.Level.Layers[0].Tiles {
				ed.Level.Layers[0].Tiles[i] = fill
			}
		}
		if tileset := args.Str("tileset"); tileset != "" && ed.SetTileset(tileset) != nil {
			ed.TilesetName, ed.Level.TilesetName = tileset, tileset
		}
		ed.Dirty = true
		ed.Touch()
		t, err := a.mcpAddLevel(ed)
		if err != nil {
			return nil, err
		}
		result := map[string]any{"created": a.mcpDescribeLevel(t), "next": "Paint with level_fill_rect, level_set_tiles or level_place_tile_object, add objects with level_add_npc and friends, look at it with level_screenshot, then level_save."}
		if t.warning != "" {
			result["warning"] = t.warning
		}
		return result, nil
	})
	r.Tool("level_open", func(args mcp.Args) (any, error) {
		target, bundled := args.Str("path"), args.Str("bundled")
		switch {
		case target != "" && bundled != "":
			return nil, mcp.Failf("Give path or bundled, not both.")
		case bundled != "":
			return a.mcpOpenBundled(bundled)
		case target == "":
			return map[string]any{"bundled": mcpBundledLevels(), "note": "Open one with level_open and bundled, or a file of your own with path."}, nil
		}
		target, err := mcpAbsolute(target, "path")
		if err != nil {
			return nil, err
		}
		for n, d := range a.mcpLevels() {
			if mcpEntryPath(d.Level) != "" && strings.EqualFold(filepath.Clean(d.Level.Path), target) {
				t, err := a.mcpUse(strconv.Itoa(n))
				if err != nil {
					return nil, err
				}
				return map[string]any{"opened": a.mcpDescribeLevel(t), "already_open": true}, nil
			}
		}
		data, err := os.ReadFile(target)
		if err != nil {
			return nil, mcp.Failf("No such file: %s", target)
		}
		name, ext := filepath.Base(target), strings.ToLower(strings.TrimPrefix(filepath.Ext(target), "."))
		switch {
		case ext == "gmap" && !strings.HasPrefix(string(data), "GRMAP001"):
			return nil, mcp.Failf("%s is not a gmap: it does not start with GRMAP001.", name)
		case ext == "nw" && !strings.HasPrefix(string(data), "GLEVNW01"):
			return nil, mcp.Failf("%s is not a .nw level: it does not start with GLEVNW01.", name)
		case ext != "gmap" && ext != "nw" && ext != "graal" && ext != "zelda":
			return nil, mcp.Failf("The level editor opens .nw, .graal, .zelda and .gmap files, not .%s.", ext)
		}
		ed, err := level.Open(target)
		if err != nil {
			return nil, mcp.Failf("%s could not be read as a %s file: %v", name, ext, err)
		}
		t, err := a.mcpAddLevel(ed)
		if err != nil {
			return nil, err
		}
		return a.mcpOpened(t), nil
	})
	r.Tool("level_open_text", func(args mcp.Args) (any, error) {
		name, text := args.Str("name"), strings.ReplaceAll(args.Str("text"), "\r\n", "\n")
		if !strings.HasSuffix(strings.ToLower(name), ".nw") {
			name += ".nw"
		}
		if err := a.mcpUniqueLevelName(name); err != nil {
			return nil, err
		}
		if !strings.HasPrefix(text, "GLEVNW01") {
			return nil, mcp.Failf(`The text is not a .nw level: it must start with the line GLEVNW01. See the guide "level-format".`)
		}
		ed, err := level.LoadData([]byte(text), name)
		if err != nil {
			return nil, mcp.Failf("%s could not be read: %v", name, err)
		}
		ed.Path, ed.Dirty = "", true
		t, err := a.mcpAddLevel(ed)
		if err != nil {
			return nil, err
		}
		return a.mcpOpened(t), nil
	})
	r.Tool("level_get_info", func(args mcp.Args) (any, error) {
		t, err := a.mcpResolve(args.Str("level"))
		if err != nil {
			return nil, err
		}
		return a.mcpDescribeLevel(t), nil
	})
	r.Tool("level_get_text", func(args mcp.Args) (any, error) {
		t, err := a.mcpResolve(args.Str("level"))
		if err != nil {
			return nil, err
		}
		if t.ed.GMap == nil {
			return string(t.ed.Level.EncodeNW()), nil
		}
		if t.member < 0 {
			return string(t.ed.GMap.SaveText()), nil
		}
		if sub := t.ed.Member(t.member); sub != nil && (sub.SourceFormat == "nw" || sub.SourceFormat == "") {
			return string(sub.EncodeNW()), nil
		}
		return nil, mcp.Failf("%s is a binary or missing member of %s; it has no .nw text.", t.ed.Members[t.member].Name, t.name())
	})
	r.Tool("level_save", func(args mcp.Args) (any, error) {
		t, err := a.mcpResolve(args.Str("level"))
		if err != nil {
			return nil, err
		}
		target := args.Str("path")
		if target == "" {
			target = mcpEntryPath(t.ed)
		}
		if target == "" {
			return nil, mcp.Failf(`%s has never been saved. Pass an absolute path, e.g. "<folder>/%s". app_get_state lists the home, documents and workspace directories.`, t.name(), t.name())
		}
		if target, err = mcpAbsolute(target, "path"); err != nil {
			return nil, err
		}
		written, err := a.mcpWriteLevel(t.doc, target)
		if err != nil {
			return nil, err
		}
		return map[string]any{"saved": filepath.Base(target), "folder": mcpSlash(filepath.Dir(target)), "files": written}, nil
	})
	r.Tool("level_save_all", func(mcp.Args) (any, error) {
		saved, need := []string{}, []string{}
		for _, d := range a.mcpLevels() {
			switch target := mcpEntryPath(d.Level); {
			case !d.Level.Dirty:
			case target == "":
				need = append(need, mcpDocName(d))
			default:
				if _, err := a.mcpWriteLevel(d, target); err != nil {
					return nil, err
				}
				saved = append(saved, mcpDocName(d))
			}
		}
		return map[string]any{"saved": saved, "need_path": need}, nil
	})
	r.Tool("level_close", func(args mcp.Args) (any, error) {
		t, err := a.mcpResolve(args.Str("level"))
		if err != nil {
			return nil, err
		}
		if t.ed.Dirty && !args.Bool("discard_changes") {
			return nil, mcp.Failf("%s has unsaved changes. Save it with level_save, or pass discard_changes: true.", t.name())
		}
		if a.playMode && a.playingLevel == t.ed {
			return nil, mcp.Failf("Play mode is running in %s. Stop it with play_stop first.", t.name())
		}
		name := t.name()
		a.closeDoc(slices.Index(a.docs, t.doc))
		a.mcpClearSelection()
		open := []string{}
		for _, d := range a.mcpLevels() {
			open = append(open, mcpDocName(d))
		}
		return map[string]any{"closed": name, "open_levels": open}, nil
	})
	r.Tool("level_activate", func(args mcp.Args) (any, error) {
		t, err := a.mcpUse(args.Str("level"))
		if err != nil {
			return nil, err
		}
		result := map[string]any{"active": a.mcpDescribeLevel(t)}
		if t.warning != "" {
			result["warning"] = t.warning
		}
		return result, nil
	})
	r.Tool("level_undo", func(args mcp.Args) (any, error) {
		t, err := a.mcpUse(args.Str("level"))
		if err != nil {
			return nil, err
		}
		step, key := t.ed.Undo, "undone"
		if args.Bool("redo") {
			step, key = t.ed.Redo, "redone"
		}
		done := 0
		for done < args.IntOr("steps", 1) && step() {
			done++
		}
		if done > 0 {
			a.mcpCommit(t, true)
		}
		undo, redo := t.ed.History()
		return map[string]any{"level": t.name(), key: done, "undo_available": undo, "redo_available": redo}, nil
	})
}
