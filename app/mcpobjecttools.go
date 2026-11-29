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
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/mcp"
)

var (
	mcpLinkNumber  = regexp.MustCompile(`^-?\d+(\.\d+)?$`)
	mcpNPCComments = regexp.MustCompile(`//#COMMENTS (.*)`)
	mcpHasTiledef  = regexp.MustCompile(`(?i)addtiledef`)
)

var mcpObjectFields = map[levelfmt.ObjectType][]string{levelfmt.ObjNPC: {"image", "script"}, levelfmt.ObjLink: {"width", "height", "target_level", "target_x", "target_y", "target_layer"}, levelfmt.ObjSign: {"text"}, levelfmt.ObjChest: {"item", "sign_index"}, levelfmt.ObjBaddy: {"baddy_type", "verses"}}

type mcpNPC struct{ name, path, image, description, code string }

func (a *App) mcpObjectIDs(lv *levelfmt.Level) {
	seen := map[string]bool{}
	for i := range lv.Objects {
		if id := lv.Objects[i].ID; id == "" || seen[id] {
			a.mcp.nextID++
			lv.Objects[i].ID = fmt.Sprintf("obj_%d", a.mcp.nextID)
		}
		seen[lv.Objects[i].ID] = true
	}
}

func mcpDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func mcpDescribeObject(t *mcpTarget, o levelfmt.Object, script bool) map[string]any {
	out := map[string]any{"id": o.ID, "type": o.Type, "x": o.X - float64(t.ox), "y": o.Y - float64(t.oy)}
	switch o.Type {
	case levelfmt.ObjNPC:
		out["image"] = o.Image
		if script {
			out["script"] = o.Code
			break
		}
		lines, preview := 0, ""
		if o.Code != "" {
			lines = strings.Count(o.Code, "\n") + 1
		}
		for _, line := range strings.Split(o.Code, "\n") {
			if strings.TrimSpace(line) != "" {
				preview = line
				break
			}
		}
		out["script_lines"], out["script_preview"] = lines, preview
	case levelfmt.ObjLink:
		out["width"], out["height"], out["target_level"], out["target_x"], out["target_y"] = max(1, o.Width), max(1, o.Height), o.NextLevel, mcpDefault(o.NextX, "0"), mcpDefault(o.NextY, "0")
		if o.NextLayer != 0 {
			out["target_layer"] = o.NextLayer
		}
	case levelfmt.ObjSign:
		out["text"] = o.Text
	case levelfmt.ObjChest:
		out["item"], out["sign_index"] = mcpDefault(o.ItemName, "greenrupee"), o.SignIndex
	case levelfmt.ObjBaddy:
		out["baddy_type"], out["verses"] = o.BaddyType, o.Verses
	}
	if o.LayerIndex != 0 {
		out["layer"] = o.LayerIndex
	}
	return out
}

func (a *App) mcpFindObject(t *mcpTarget, id string) (int, error) {
	a.mcpObjectIDs(t.ed.Level)
	i := slices.IndexFunc(t.ed.Level.Objects, func(o levelfmt.Object) bool { return o.ID == id })
	if i < 0 {
		return 0, mcp.Failf("No object with id %q in %s. Call level_list_objects for the ids.", id, t.name())
	}
	if o := t.ed.Level.Objects[i]; t.member >= 0 && !t.holds(o) {
		home := ""
		for _, m := range t.ed.Members {
			if int(o.X)/64 == m.X && int(o.Y)/64 == m.Y {
				home = "; it is in " + m.Name
			}
		}
		return 0, mcp.Failf("Object %q is not in %s%s. Pass that level, or the gmap, as level.", id, t.label(), home)
	}
	return i, nil
}

func mcpCheckPosition(t *mcpTarget, x, y float64) error {
	if x < 0 || y < 0 || x >= float64(t.w) || y >= float64(t.h) {
		return mcp.Failf("Position %v,%v is outside %s, which is %dx%d tiles.", x, y, t.label(), t.w, t.h)
	}
	return nil
}

func mcpLegacy(t *mcpTarget) bool {
	return t.ed.Level.SourceFormat == "graal" || t.ed.Level.SourceFormat == "zelda"
}

func (a *App) mcpAddObject(t *mcpTarget, o levelfmt.Object) (map[string]any, error) {
	if err := mcpCheckPosition(t, o.X, o.Y); err != nil {
		return nil, err
	}
	if (o.LayerIndex != 0 || o.NextLayer != 0) && mcpLegacy(t) {
		return nil, mcp.Failf("%s is a .%s level, which cannot store an object's layer. Leave layer at 0, or use a .nw level.", t.label(), t.ed.Level.SourceFormat)
	}
	if t.ed.Level.SourceFormat == "zelda" && (o.Type == levelfmt.ObjNPC || o.Type == levelfmt.ObjChest) {
		return nil, mcp.Failf(".zelda levels cannot hold NPCs or chests. Use a .nw level.")
	}
	a.mcpObjectIDs(t.ed.Level)
	t.ed.Snapshot()
	o.X, o.Y = o.X+float64(t.ox), o.Y+float64(t.oy)
	t.ed.Level.AddObject(o)
	a.mcpObjectIDs(t.ed.Level)
	a.mcpCommit(t, true)
	return mcpDescribeObject(t, t.ed.Level.Objects[len(t.ed.Level.Objects)-1], false), nil
}

func mcpCheckLink(args mcp.Args) error {
	if target := args.Str("target_level"); args.Has("target_level") {
		if strings.TrimSpace(target) == "" {
			return mcp.Failf("target_level is empty.")
		}
		if strings.HasSuffix(strings.ToLower(target), ".gmap") {
			return mcp.Failf("A link targets a level, not a gmap: name the member level of %s to arrive in, with coordinates inside that level (0-63).", target)
		}
	}
	for _, field := range [][2]string{{"target_x", "playerx"}, {"target_y", "playery"}} {
		value := strings.TrimSpace(args.Str(field[0]))
		if !args.Has(field[0]) || strings.EqualFold(value, field[1]) {
			continue
		}
		if !mcpLinkNumber.MatchString(value) {
			return mcp.Failf("%s must be a number or %q, got %q.", field[0], field[1], value)
		}
		if n, _ := strconv.ParseFloat(value, 64); n < -1 || n > 63 {
			return mcp.Failf("%s is %s, outside a level (0-63). A target inside a gmap is given in the member level's own coordinates.", field[0], value)
		}
	}
	return nil
}

func mcpCheckChest(item string) error {
	if !slices.Contains(chestItems, item) {
		return mcp.Failf("Unknown chest item %q. Items: %s.", item, strings.Join(chestItems, ", "))
	}
	return nil
}

func mcpScript(code string) string {
	return strings.TrimRight(strings.ReplaceAll(code, "\r\n", "\n"), "\n")
}

func mcpVerses(args mcp.Args) ([3]string, error) {
	var out [3]string
	verses := args.Strings("verses")
	if len(verses) > 3 {
		return out, mcp.Failf("A baddy has three verses (attacking, hurt, hurting the player); got %d.", len(verses))
	}
	copy(out[:], verses)
	return out, nil
}

func mcpParseNPC(file, text string) (mcpNPC, bool) {
	if !strings.HasPrefix(text, "NPC") {
		return mcpNPC{}, false
	}
	image, code := parseNPCFile(text)
	npc := mcpNPC{name: mcpStem(filepath.Base(file)), image: image, code: code}
	if m := mcpNPCComments.FindStringSubmatch(code); m != nil {
		npc.description = strings.TrimSpace(m[1])
	}
	return npc, true
}

func mcpNPCLibrary() []mcpNPC {
	var list []mcpNPC
	for _, file := range assets.ListFiles("objects") {
		if data, err := assets.Read(file); err == nil && strings.EqualFold(filepath.Ext(file), ".npc") {
			if npc, ok := mcpParseNPC(file, string(data)); ok {
				list = append(list, npc)
			}
		}
	}
	if !slices.ContainsFunc(list, func(n mcpNPC) bool { return strings.EqualFold(n.name, "character") }) {
		list = append(list, mcpNPC{name: "Character", description: "A character that looks like a player (showcharacter), named Bob: change the nick, head, body and colours in its script", code: characterScript})
	}
	return list
}

func mcpNPCFolder(folder string) ([]mcpNPC, error) {
	folder, err := mcpAbsolute(folder, "folder")
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, mcp.Failf("Could not read %s: %v", folder, err)
	}
	var list []mcpNPC
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".npc") {
			continue
		}
		path := filepath.Join(folder, entry.Name())
		if data, err := os.ReadFile(path); err == nil {
			if npc, ok := mcpParseNPC(path, string(data)); ok {
				npc.path = mcpSlash(path)
				list = append(list, npc)
			}
		}
	}
	return list, nil
}

func mcpNPCTemplate(name string) (mcpNPC, error) {
	if filepath.IsAbs(name) {
		data, err := os.ReadFile(name)
		if err != nil {
			return mcpNPC{}, mcp.Failf("No such .npc file: %s", name)
		}
		if npc, ok := mcpParseNPC(name, string(data)); ok {
			return npc, nil
		}
		return mcpNPC{}, mcp.Failf("%s is not a .npc file: it does not start with NPC001.", filepath.Base(name))
	}
	var names []string
	for _, npc := range mcpNPCLibrary() {
		if strings.EqualFold(npc.name, name) {
			return npc, nil
		}
		names = append(names, npc.name)
	}
	return mcpNPC{}, mcp.Failf("No NPC template %q. Templates: %s.", name, strings.Join(names, ", "))
}

func (a *App) registerObjectTools(r *mcp.Registry) {
	r.Tool("level_list_objects", func(args mcp.Args) (any, error) {
		t, err := a.mcpResolve(args.Str("level"))
		if err != nil {
			return nil, err
		}
		a.mcpObjectIDs(t.ed.Level)
		objects := []map[string]any{}
		for _, o := range t.ed.Level.Objects {
			if t.holds(o) && (!args.Has("type") || string(o.Type) == args.Str("type")) {
				objects = append(objects, mcpDescribeObject(t, o, args.Bool("include_scripts")))
			}
		}
		return map[string]any{"level": t.label(), "count": len(objects), "objects": objects}, nil
	})
	r.Tool("level_get_object", func(args mcp.Args) (any, error) {
		t, err := a.mcpResolve(args.Str("level"))
		if err != nil {
			return nil, err
		}
		i, err := a.mcpFindObject(t, args.Str("id"))
		if err != nil {
			return nil, err
		}
		return mcpDescribeObject(t, t.ed.Level.Objects[i], true), nil
	})
	add := func(name string, build func(mcp.Args) (levelfmt.Object, error)) {
		r.Tool(name, func(args mcp.Args) (any, error) {
			t, err := a.mcpUse(args.Str("level"))
			if err != nil {
				return nil, err
			}
			o, err := build(args)
			if err != nil {
				return nil, err
			}
			o.X, o.Y, o.LayerIndex = args.Num("x"), args.Num("y"), args.Int("layer")
			if o.Type == levelfmt.ObjLink {
				if err := mcpCheckRegion(t, int(o.X), int(o.Y), o.Width, o.Height); err != nil {
					return nil, err
				}
			}
			added, err := a.mcpAddObject(t, o)
			if err != nil {
				return nil, err
			}
			if o.Type == levelfmt.ObjNPC && mcpHasTiledef.MatchString(o.Code) {
				for k, v := range a.mcpApplyTiledefs(t) {
					added[k] = v
				}
			}
			return added, nil
		})
	}
	add("level_add_npc", func(args mcp.Args) (levelfmt.Object, error) {
		var base mcpNPC
		var err error
		if template := args.Str("template"); template != "" {
			if base, err = mcpNPCTemplate(template); err != nil {
				return levelfmt.Object{}, err
			}
		}
		o := levelfmt.Object{Type: levelfmt.ObjNPC, Image: base.image, Code: base.code}
		if args.Has("image") {
			o.Image = args.Str("image")
		}
		if args.Has("script") {
			o.Code = args.Str("script")
		}
		o.Code = mcpScript(o.Code)
		return o, nil
	})
	add("level_add_link", func(args mcp.Args) (levelfmt.Object, error) {
		text := func(key string) string { return mcpDefault(args.Str(key), "30") }
		return levelfmt.Object{Type: levelfmt.ObjLink, NextLevel: args.Str("target_level"), Width: args.IntOr("width", 2), Height: args.IntOr("height", 1), NextX: text("target_x"), NextY: text("target_y"), NextLayer: args.Int("target_layer")}, mcpCheckLink(args)
	})
	add("level_add_sign", func(args mcp.Args) (levelfmt.Object, error) {
		if strings.TrimSpace(args.Str("text")) == "" {
			return levelfmt.Object{}, mcp.Failf("The sign text is empty.")
		}
		return levelfmt.Object{Type: levelfmt.ObjSign, Text: strings.ReplaceAll(args.Str("text"), "\r\n", "\n")}, nil
	})
	add("level_add_chest", func(args mcp.Args) (levelfmt.Object, error) {
		item := mcpDefault(args.Str("item"), "greenrupee")
		return levelfmt.Object{Type: levelfmt.ObjChest, ItemName: item, SignIndex: args.Int("sign_index")}, mcpCheckChest(item)
	})
	add("level_add_baddy", func(args mcp.Args) (levelfmt.Object, error) {
		verses, err := mcpVerses(args)
		return levelfmt.Object{Type: levelfmt.ObjBaddy, BaddyType: args.Int("baddy_type"), Verses: verses}, err
	})
	r.Tool("level_update_object", func(args mcp.Args) (any, error) {
		t, err := a.mcpUse(args.Str("level"))
		if err != nil {
			return nil, err
		}
		i, err := a.mcpFindObject(t, args.Str("id"))
		if err != nil {
			return nil, err
		}
		o := t.ed.Level.Objects[i]
		allowed := append(slices.Clone(mcpObjectFields[o.Type]), "layer")
		if (args.Int("layer") != 0 || args.Int("target_layer") != 0) && mcpLegacy(t) {
			return nil, mcp.Failf("%s is a .%s level, which cannot store an object's layer.", t.label(), t.ed.Level.SourceFormat)
		}
		var given, wrong []string
		for key := range args {
			if key != "level" && key != "id" && key != "x" && key != "y" {
				if given = append(given, key); !slices.Contains(allowed, key) {
					wrong = append(wrong, key)
				}
			}
		}
		if len(wrong) > 0 {
			slices.Sort(wrong)
			return nil, mcp.Failf("A %s has no %s. Its fields are: x, y, %s.", o.Type, strings.Join(wrong, ", "), strings.Join(allowed, ", "))
		}
		if args.Has("item") {
			if err := mcpCheckChest(args.Str("item")); err != nil {
				return nil, err
			}
		}
		if len(given) == 0 && !args.Has("x") && !args.Has("y") {
			return nil, mcp.Failf("Nothing to change: give x, y or one of this %s's fields (%s).", o.Type, strings.Join(allowed, ", "))
		}
		if o.Type == levelfmt.ObjLink {
			if err := mcpCheckLink(args); err != nil {
				return nil, err
			}
		}
		if args.Has("text") && strings.TrimSpace(args.Str("text")) == "" {
			return nil, mcp.Failf("The sign text is empty; delete the sign with level_delete_objects instead.")
		}
		verses, err := mcpVerses(args)
		if err != nil {
			return nil, err
		}
		x, y := args.NumOr("x", o.X-float64(t.ox)), args.NumOr("y", o.Y-float64(t.oy))
		if err := mcpCheckPosition(t, x, y); err != nil {
			return nil, err
		}
		t.ed.Snapshot()
		before := o.Code
		o.X, o.Y = float64(t.ox)+x, float64(t.oy)+y
		for key, field := range map[string]*string{"image": &o.Image, "target_level": &o.NextLevel, "target_x": &o.NextX, "target_y": &o.NextY, "item": &o.ItemName} {
			if args.Has(key) {
				*field = args.Str(key)
			}
		}
		if args.Has("script") {
			o.Code = mcpScript(args.Str("script"))
		}
		if args.Has("text") {
			o.Text = strings.ReplaceAll(args.Str("text"), "\r\n", "\n")
		}
		if args.Has("verses") {
			o.Verses = verses
		}
		o.Width, o.Height, o.SignIndex, o.BaddyType, o.LayerIndex, o.NextLayer = args.IntOr("width", o.Width), args.IntOr("height", o.Height), args.IntOr("sign_index", o.SignIndex), args.IntOr("baddy_type", o.BaddyType), args.IntOr("layer", o.LayerIndex), args.IntOr("target_layer", o.NextLayer)
		t.ed.Level.Objects[i] = o
		a.mcpCommit(t, true)
		described := mcpDescribeObject(t, o, false)
		if o.Type == levelfmt.ObjNPC && (mcpHasTiledef.MatchString(o.Code) || mcpHasTiledef.MatchString(before)) {
			for k, v := range a.mcpApplyTiledefs(t) {
				described[k] = v
			}
		}
		return described, nil
	})
	r.Tool("level_delete_objects", func(args mcp.Args) (any, error) {
		t, err := a.mcpUse(args.Str("level"))
		if err != nil {
			return nil, err
		}
		region := args.Has("x") || args.Has("y") || args.Has("width") || args.Has("height")
		if !args.Has("ids") && !args.Has("type") && !region {
			return nil, mcp.Failf("Give ids, a type, or a region (x, y, width, height). To delete everything in a level, pass the region covering it.")
		}
		x, y, w, h := args.Int("x"), args.Int("y"), args.Int("width"), args.Int("height")
		if region {
			if !args.Has("x") || !args.Has("y") || !args.Has("width") || !args.Has("height") {
				return nil, mcp.Failf("A region needs x, y, width and height.")
			}
			if err := mcpCheckRegion(t, x, y, w, h); err != nil {
				return nil, err
			}
		}
		ids := args.Strings("ids")
		a.mcpObjectIDs(t.ed.Level)
		for _, id := range ids {
			if _, err := a.mcpFindObject(t, id); err != nil {
				return nil, err
			}
		}
		doomed := func(o levelfmt.Object) bool {
			return t.holds(o) && (!args.Has("ids") || slices.Contains(ids, o.ID)) && (!args.Has("type") || string(o.Type) == args.Str("type")) && (!region || o.X >= float64(t.ox+x) && o.X < float64(t.ox+x+w) && o.Y >= float64(t.oy+y) && o.Y < float64(t.oy+y+h))
		}
		types, count, tiledefs := map[string]int{}, 0, false
		for _, o := range t.ed.Level.Objects {
			if doomed(o) {
				types[string(o.Type)]++
				count++
				tiledefs = tiledefs || o.Type == levelfmt.ObjNPC && mcpHasTiledef.MatchString(o.Code)
			}
		}
		if count == 0 {
			return map[string]any{"level": t.label(), "deleted": 0}, nil
		}
		t.ed.Snapshot()
		t.ed.Level.Objects = slices.DeleteFunc(slices.Clone(t.ed.Level.Objects), doomed)
		a.mcpCommit(t, true)
		result := map[string]any{"level": t.label(), "deleted": count, "types": types}
		if tiledefs {
			for k, v := range a.mcpApplyTiledefs(t) {
				result[k] = v
			}
		}
		return result, nil
	})
	r.Tool("npc_library_list", func(args mcp.Args) (any, error) {
		list := mcpNPCLibrary()
		if folder := args.Str("folder"); folder != "" {
			var err error
			if list, err = mcpNPCFolder(folder); err != nil {
				return nil, err
			}
		}
		out := []map[string]any{}
		for _, npc := range list {
			item := map[string]any{"name": npc.name, "image": npc.image, "description": npc.description}
			if npc.path != "" {
				item["path"] = npc.path
			}
			if args.BoolOr("include_scripts", true) {
				item["script"] = npc.code
			}
			out = append(out, item)
		}
		return out, nil
	})
	r.Tool("level_export_npc", func(args mcp.Args) (any, error) {
		t, err := a.mcpResolve(args.Str("level"))
		if err != nil {
			return nil, err
		}
		i, err := a.mcpFindObject(t, args.Str("id"))
		if err != nil {
			return nil, err
		}
		o := t.ed.Level.Objects[i]
		if o.Type != levelfmt.ObjNPC {
			return nil, mcp.Failf("Object %s is a %s, not an NPC.", o.ID, o.Type)
		}
		target, err := mcpAbsolute(args.Str("path"), "path")
		if err != nil {
			return nil, err
		}
		if !strings.EqualFold(filepath.Ext(target), ".npc") {
			return nil, mcp.Failf("path must end in .npc, got %q.", filepath.Base(target))
		}
		text, lines := "NPC001\n", 0
		if o.Image != "" {
			text += "IMAGE " + o.Image + "\n"
		}
		text += "SCRIPTINGLANGUAGE GScript\n\nSERVERCODE\n"
		if o.Code != "" {
			text, lines = text+o.Code+"\n", strings.Count(o.Code, "\n")+1
		}
		if err := mcpWriteFile(target, []byte(text+"SERVERCODEEND\n")); err != nil {
			return nil, err
		}
		return map[string]any{"saved": mcpSlash(target), "image": o.Image, "script_lines": lines}, nil
	})
}
