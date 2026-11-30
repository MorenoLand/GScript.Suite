//go:build !js

package app

import (
	"fmt"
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
	"github.com/MorenoLand/GScript.Suite2/script"
)

const mcpMaxProblems = 60

var mcpNumber = regexp.MustCompile(`^-?\d+(\.\d+)?$`)
var mcpPlayerAxis = regexp.MustCompile(`(?i)^player[xy]$`)

type mcpProblem struct {
	Severity string  `json:"severity"`
	Kind     string  `json:"kind"`
	Level    string  `json:"level"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Problem  string  `json:"problem"`
	Fix      string  `json:"fix"`
}

// mcpWalk holds the collision types of a level and the connected places a 2x2 player can stand.
type mcpWalk struct {
	width, height int
	types, region []int
}

func (w *mcpWalk) blocked(x, y int) bool {
	return x < 0 || y < 0 || x >= w.width || y >= w.height || w.types[y*w.width+x] == 22 || w.types[y*w.width+x] == 20
}

func (w *mcpWalk) at(x, y int) int {
	if x < 0 || y < 0 || x >= w.width || y >= w.height {
		return 0
	}
	return w.region[y*w.width+x]
}

func mcpWalkRegions(ed *level.Editor) *mcpWalk {
	width, height := ed.Level.Width, ed.Level.Height
	w := &mcpWalk{width, height, make([]int, width*height), make([]int, width*height)}
	for y := range height {
		for x := range width {
			w.types[y*width+x] = ed.TileTypeAt(float64(x*16+8), float64(y*16+8))
		}
	}
	free := func(x, y int) bool {
		return !w.blocked(x, y) && !w.blocked(x+1, y) && !w.blocked(x, y+1) && !w.blocked(x+1, y+1)
	}
	count := 0
	for start := range width * height {
		if w.region[start] != 0 || !free(start%width, start/width) {
			continue
		}
		count++
		w.region[start] = count
		for queue := []int{start}; len(queue) > 0; {
			at := queue[len(queue)-1]
			queue = queue[:len(queue)-1]
			x, y := at%width, at/width
			for _, n := range [][2]int{{x + 1, y}, {x - 1, y}, {x, y + 1}, {x, y - 1}} {
				if free(n[0], n[1]) && w.region[n[1]*width+n[0]] == 0 {
					w.region[n[1]*width+n[0]] = count
					queue = append(queue, n[1]*width+n[0])
				}
			}
		}
	}
	return w
}

// touching returns the regions from which a player reaches a rectangle of tiles.
func (w *mcpWalk) touching(x, y float64, width, height int) map[int]bool {
	found := map[int]bool{}
	for by := int(math.Floor(y)) - 1; by <= int(math.Ceil(y+float64(height)))-1; by++ {
		for bx := int(math.Floor(x)) - 1; bx <= int(math.Ceil(x+float64(width)))-1; bx++ {
			if id := w.at(bx, by); id != 0 {
				found[id] = true
			}
		}
	}
	return found
}

func mcpLevelStem(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, ext := range []string{".nw", ".graal", ".zelda"} {
		if s, ok := strings.CutSuffix(name, ext); ok {
			return s
		}
	}
	return name
}

// mcpOpenTarget finds the open level a link names, either a tab or a member of an open gmap.
func (a *App) mcpOpenTarget(name string) (d *Doc, ox, oy int, member string) {
	base := mcpLevelStem(name)
	docs := a.mcpLevels()
	for _, d := range docs {
		if d.Level.GMap == nil && mcpLevelStem(mcpDocName(d)) == base {
			return d, 0, 0, ""
		}
	}
	for _, d := range docs {
		for _, m := range d.Level.Members {
			if mcpLevelStem(m.Name) == base {
				return d, m.X * level.MemberSize, m.Y * level.MemberSize, m.Name
			}
		}
	}
	return nil, 0, 0, ""
}

func mcpFileKnown(ed *level.Editor, name string) bool {
	if path := mcpEntryPath(ed); path != "" {
		if _, err := os.Stat(filepath.Join(filepath.Dir(path), name)); err == nil {
			return true
		}
	}
	_, ok := assets.FindWorkspaceFile(name)
	return ok
}

func (a *App) mcpCheckLevel(t *mcpTarget) map[string]any {
	ed := t.ed
	lvl, size := ed.Level, level.MemberSize
	width, height, gmap, name := lvl.Width, lvl.Height, ed.GMap != nil, mcpDocName(t.doc)
	problems := []mcpProblem{}
	where := func(x, y float64) (string, float64, float64) {
		if !gmap {
			return name, x, y
		}
		cx := max(0, min(int(math.Floor(x/float64(size))), width/size-1))
		cy := max(0, min(int(math.Floor(y/float64(size))), height/size-1))
		in := name
		if i := slices.IndexFunc(ed.Members, func(m level.GMapCell) bool { return m.X == cx && m.Y == cy }); i >= 0 {
			in = ed.Members[i].Name
		}
		return in, x - float64(cx*size), y - float64(cy*size)
	}
	report := func(severity, kind string, x, y float64, problem, fix string) {
		in, lx, ly := where(x, y)
		problems = append(problems, mcpProblem{severity, kind, in, lx, ly, problem, fix})
	}
	limit := 4096
	if ed.Tileset != nil {
		limit = ed.TileColumns() * (ed.Tileset.Bounds().Dy() / 16)
	}
	unset, outside, firstUnset, firstOutside, outsideTile := 0, 0, -1, -1, 0
	for index, layer := range lvl.Layers {
		for i, tile := range layer.Tiles {
			switch {
			case tile < 0 && index == 0:
				if unset++; firstUnset < 0 {
					firstUnset = i
				}
			case tile >= limit:
				if outside++; firstOutside < 0 {
					firstOutside, outsideTile = i, tile
				}
			}
		}
	}
	if unset > 0 {
		report("warning", "tiles", float64(firstUnset%width), float64(firstUnset/width), fmt.Sprintf("%d tiles on layer 0 were never set; they are drawn and saved as tile 0.", unset), "Fill them with level_fill_rect (grass is tile 4031) or paint what belongs there.")
	}
	if outside > 0 {
		report("error", "tiles", float64(firstOutside%width), float64(firstOutside/width), fmt.Sprintf("%d tiles use an index that is not in the tileset image %s (first: %d); they draw as nothing.", outside, ed.TilesetName, outsideTile), "Repaint them with tiles that exist (level_view_tileset shows the tileset).")
	}
	for _, m := range ed.Members {
		if m.Level == nil {
			report("error", "gmap", float64(m.X*size), float64(m.Y*size), fmt.Sprintf("Member level %s is not loaded: its file was not found, so this part of the map is empty and will not be saved.", m.Name), "Put the level file next to the .gmap and reopen it, or rebuild the gmap with gmap_from_levels.")
		}
	}
	a.mcpObjectIDs(lvl)
	walk := mcpWalkRegions(ed)
	signs, links := 0, 0
	for _, o := range lvl.Objects {
		if o.Type == levelfmt.ObjSign {
			signs++
		}
	}
	seen := map[levelfmt.Object]string{}
	for _, o := range lvl.Objects {
		key := o
		key.ID, key.Home, key.HomeX, key.HomeY = "", 0, 0, 0
		if first, ok := seen[key]; ok {
			report("warning", "duplicate", o.X, o.Y, fmt.Sprintf("Two identical %s objects are on this tile.", o.Type), fmt.Sprintf("Delete one with level_delete_objects (ids %s and %s).", first, o.ID))
		}
		seen[key] = o.ID
		if o.X < 0 || o.Y < 0 || o.X >= float64(width) || o.Y >= float64(height) {
			report("error", string(o.Type), o.X, o.Y, fmt.Sprintf("This %s is outside the level.", o.Type), "Move it inside with level_update_object or delete it.")
		}
		switch o.Type {
		case levelfmt.ObjNPC:
			if o.Image != "" && !assets.ImageExists("images/"+o.Image) && !mcpFileKnown(ed, o.Image) {
				report("error", "npc", o.X, o.Y, fmt.Sprintf("NPC image %q is not bundled with GSuite and not in the workspace folder, so the NPC will be invisible.", o.Image), "Use an image that exists (app_list_bundled_files, workspace_find_files) or copy the file into the world folder (fs_copy_file) and rescan with workspace_set_directory.")
			}
			if o.Image == "" && strings.TrimSpace(o.Code) == "" {
				report("warning", "npc", o.X, o.Y, "This NPC has no image and no script, so it does nothing.", "Give it a script or image with level_update_object, or delete it.")
			}
			errors := slices.DeleteFunc(lintScript(o.Code), func(p lintProblem) bool { return p.Warning })
			if n := len(errors); n > 0 {
				report("error", "script", o.X, o.Y, fmt.Sprintf("The NPC's script has %d syntax error%s: line %d: %s.", n, mcpPlural(n), errors[0].Line, errors[0].Message), fmt.Sprintf("Fix the script (level_get_object id %s, then level_update_object) and run script_check on it.", o.ID))
			}
		case levelfmt.ObjChest:
			if signs > 0 && o.SignIndex >= signs {
				report("warning", "chest", o.X, o.Y, fmt.Sprintf("This chest shows sign %d, but the level has only %d sign%s (numbered from 0).", o.SignIndex, signs, mcpPlural(signs)), "Set sign_index to an existing sign with level_update_object.")
			}
		case levelfmt.ObjSign:
			if strings.TrimSpace(o.Text) == "" {
				report("warning", "sign", o.X, o.Y, "This sign has no text.", "Give it text with level_update_object or delete it.")
			}
		case levelfmt.ObjLink:
			links++
			a.mcpCheckLevelLink(t.doc, walk, o, where, report)
		}
	}
	order := map[string]int{"error": 0, "warning": 1, "info": 2}
	slices.SortStableFunc(problems, func(x, y mcpProblem) int { return order[x.Severity] - order[y.Severity] })
	errors, warnings := 0, 0
	for _, p := range problems {
		switch p.Severity {
		case "error":
			errors++
		case "warning":
			warnings++
		}
	}
	kind := "level"
	if gmap {
		kind = "gmap"
	}
	result := map[string]any{"level": name, "kind": kind, "checked": map[string]any{"tiles": width * height * len(lvl.Layers), "objects": len(lvl.Objects), "links": links},
		"errors": errors, "warnings": warnings, "saved": !ed.Dirty && mcpEntryPath(ed) != "", "problems": problems[:min(len(problems), mcpMaxProblems)]}
	if len(problems) > mcpMaxProblems {
		result["more_problems"] = len(problems) - mcpMaxProblems
	}
	switch {
	case errors == 0 && warnings == 0:
		result["verdict"] = "No problems found. Check how it looks with level_screenshot, and walk the important routes in play mode."
	case errors == 0:
		result["verdict"] = fmt.Sprintf("No errors, %d warning%s. Read each warning and fix it unless it is what you intend.", warnings, mcpPlural(warnings))
	default:
		result["verdict"] = fmt.Sprintf("%d error%s and %d warning%s. Fix the errors, then run level_check again.", errors, mcpPlural(errors), warnings, mcpPlural(warnings))
	}
	return result
}

func mcpPlural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func (a *App) mcpCheckLevelLink(doc *Doc, walk *mcpWalk, o levelfmt.Object, where func(x, y float64) (string, float64, float64), report func(severity, kind string, x, y float64, problem, fix string)) {
	ed, size := doc.Level, level.MemberSize
	gmap := ed.GMap != nil
	w, h, target := max(o.Width, 1), max(o.Height, 1), strings.TrimSpace(o.NextLevel)
	fail := func(severity, problem, fix string) { report(severity, "link", o.X, o.Y, problem, fix) }
	if o.X+float64(w) > float64(ed.Level.Width) || o.Y+float64(h) > float64(ed.Level.Height) {
		fail("error", "This link reaches past the edge of the level.", "Shrink or move it with level_update_object.")
	}
	if gmap && (int(math.Floor(o.X/float64(size))) != int(math.Floor((o.X+float64(w-1))/float64(size))) || int(math.Floor(o.Y/float64(size))) != int(math.Floor((o.Y+float64(h-1))/float64(size)))) {
		fail("warning", "This link lies across the border between two member levels; it is saved into the level its top-left tile is in and reaches outside that level there.", "Keep a link inside one 64x64 level.")
	}
	if len(walk.touching(o.X, o.Y, w, h)) == 0 {
		fail("error", fmt.Sprintf("This link to %s can never be touched: there is no free 2x2 space for the player on or beside it (it lies inside blocking tiles).", mcpDefault(target, "(nothing)")), "Move it onto walkable ground, e.g. the row in front of the door (level_get_walkability shows where that is).")
	}
	if target == "" {
		fail("error", "This link has no target level.", "Set target_level with level_update_object or delete the link.")
		return
	}
	isMap := strings.HasSuffix(strings.ToLower(target), ".gmap")
	if isMap {
		fail("error", fmt.Sprintf("This link targets the gmap file %q. The game warps to levels, not gmaps.", target), "Target the member level the player should arrive in, with coordinates inside that level (0-63).")
	}
	if strings.ContainsAny(target, " \t") {
		fail("warning", fmt.Sprintf("The target level name %q contains a space, which link lines in level files cannot carry reliably.", target), "Rename the level file without spaces.")
	}
	destination, ox, oy, member := a.mcpOpenTarget(target)
	var next [2]float64
	placed := true
	for i, value := range []string{o.NextX, o.NextY} {
		axis, trimmed := []string{"target_x", "target_y"}[i], strings.TrimSpace(value)
		number := mcpNumber.MatchString(trimmed)
		next[i], _ = strconv.ParseFloat(trimmed, 64)
		inside := number && next[i] >= -1 && next[i] <= float64(size-1)
		placed = placed && inside
		switch {
		case mcpPlayerAxis.MatchString(trimmed):
		case !number:
			fail("error", fmt.Sprintf("%s is %q, which is not a number, \"playerx\" or \"playery\".", axis, value), fmt.Sprintf("Set %s with level_update_object.", axis))
		case !inside:
			hint := ""
			if gmap || member != "" {
				hint = " Targets into a gmap are given inside the member level, not in world coordinates."
			}
			fail("error", fmt.Sprintf("%s is %s, outside a level (0-63).%s", axis, value, hint), fmt.Sprintf("Set %s to a position inside %s.", axis, target))
		}
	}
	if destination == nil {
		if !isMap && !mcpFileKnown(ed, target) {
			fail("error", fmt.Sprintf("The target level %q does not exist: it is not open, not next to this level's file and not in the workspace folder.", target), "Create and save that level, or correct target_level.")
		} else {
			fail("info", fmt.Sprintf("The target level %q is not open, so the arrival point could not be checked.", target), "Open it with level_open and run level_check again.")
		}
		return
	}
	if !placed {
		return
	}
	dst, dwalk := destination.Level, walk
	if destination != doc {
		dwalk = mcpWalkRegions(dst)
	}
	ax, ay := float64(ox)+next[0]+0.5, float64(oy)+next[1]+1
	blocked := false
	for ty := int(math.Floor(ay)); ty <= int(math.Ceil(ay+2))-1; ty++ {
		for tx := int(math.Floor(ax)); tx <= int(math.Ceil(ax+2))-1; tx++ {
			blocked = blocked || dwalk.blocked(tx, ty)
		}
	}
	arrive := mcpDefault(member, mcpDocName(destination))
	if blocked {
		fail("error", fmt.Sprintf("The player arrives in %s inside something solid: position %s,%s puts its 2x2 body on tiles %g,%g, which are blocked.", arrive, o.NextX, o.NextY, ax-float64(ox), ay-float64(oy)), fmt.Sprintf("Pick a free 2x2 block next to the door there (level_get_walkability on %s); for a block whose top-left tile is (c, r) the target is (c - 0.5, r - 1).", arrive))
		return
	}
	here := []string{mcpLevelStem(strings.TrimSuffix(mcpDocName(doc), ".gmap"))}
	for _, m := range ed.Members {
		here = append(here, mcpLevelStem(m.Name))
	}
	var exits []levelfmt.Object
	for _, other := range dst.Level.Objects {
		inLevel := member == "" || other.X >= float64(ox) && other.X < float64(ox+size) && other.Y >= float64(oy) && other.Y < float64(oy+size)
		if other.Type == levelfmt.ObjLink && inLevel && (destination != doc || other != o) {
			exits = append(exits, other)
		}
	}
	if i := slices.IndexFunc(exits, func(e levelfmt.Object) bool {
		return ax < e.X+float64(max(e.Width, 1))+0.01 && ax+2 > e.X-0.01 && ay < e.Y+float64(max(e.Height, 1))+0.01 && ay+2 > e.Y-0.01
	}); i >= 0 {
		fail("warning", fmt.Sprintf("The player arrives in %s touching the link at %g,%g there, and may be warped straight on.", arrive, exits[i].X-float64(ox), exits[i].Y-float64(oy)), "Move the target a tile or two away from that link, further into the level.")
	}
	if destination == doc {
		return
	}
	back := slices.DeleteFunc(exits, func(e levelfmt.Object) bool { return !slices.Contains(here, mcpLevelStem(e.NextLevel)) })
	if len(back) == 0 {
		from, _, _ := where(o.X, o.Y)
		fail("warning", fmt.Sprintf("Nothing in %s leads back here: a player who takes this link cannot return.", arrive), fmt.Sprintf("Add a link in %s that targets %s.", arrive, from))
		return
	}
	region := 0
	for _, round := range []func(float64) float64{func(v float64) float64 { return math.Floor(v + 0.5) }, math.Floor, math.Ceil} {
		if region == 0 {
			region = dwalk.at(int(round(ax)), int(round(ay)))
		}
	}
	if !slices.ContainsFunc(back, func(e levelfmt.Object) bool {
		return dwalk.touching(e.X, e.Y, max(e.Width, 1), max(e.Height, 1))[region]
	}) {
		fail("error", fmt.Sprintf("After arriving in %s the player cannot walk to the link that leads back: walls or furniture are in the way.", arrive), fmt.Sprintf("Clear a path at least 2 tiles wide between the arrival point and that link (level_get_walkability on %s), or move one of them.", arrive))
	}
}

func (a *App) registerCheckTools(r *mcp.Registry) {
	r.Tool("level_check", func(args mcp.Args) (any, error) {
		t, err := a.mcpResolve(args.Str("level"))
		if err != nil {
			return nil, err
		}
		return a.mcpCheckLevel(t), nil
	})
	r.Tool("script_check", func(args mcp.Args) (any, error) {
		problems := []map[string]any{}
		for _, p := range lintScript(args.Str("code")) {
			severity := "error"
			if p.Warning {
				severity = "warning"
			}
			problems = append(problems, map[string]any{"line": p.Line, "column": p.Column, "severity": severity, "message": p.Message})
		}
		return map[string]any{"problems": problems}, nil
	})
	r.Tool("script_format", func(args mcp.Args) (any, error) {
		code := args.Str("code")
		if args.Bool("strip_comments") {
			code = script.StripComments(code)
		}
		if args.Bool("strip_blank_lines") {
			code = script.StripBlankLines(code)
		}
		if args.BoolOr("beautify", true) {
			code = script.Beautify(code, mcpDefault(args.Str("indent"), "2"))
		}
		return code, nil
	})
}
