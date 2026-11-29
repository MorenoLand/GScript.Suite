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

const mcpPlayStep = 0.05

var mcpDirections = []string{"up", "left", "down", "right"}

// mcpBody is the centre in pixels of the box the player collides with.
func (a *App) mcpBody() (float64, float64) { return a.playX, a.playY + 7 }

func mcpRound2(v float64) float64 { return math.Round(v*100) / 100 }

func mcpTypeName(kind int) string { return mcpDefault(level.TileTypeNames[kind], "normal") }

func (a *App) mcpPlaying() bool { return a.playMode && a.playingLevel != nil }

func (a *App) mcpPlayState() map[string]any {
	ed := a.playingLevel
	cx, cy := a.mcpBody()
	name := ed.Name
	for _, d := range a.docs {
		if d.Level == ed {
			name = mcpDocName(d)
		}
	}
	state := map[string]any{"playing": true, "level": name, "body": map[string]any{"x": mcpRound2(cx/16 - 1), "y": mcpRound2(cy/16 - 1), "width": 2, "height": 2}, "position": map[string]any{"x": mcpRound2((a.playX - 24) / 16), "y": mcpRound2((a.playY - 25) / 16)}, "facing": mcpDirections[a.playDir&3], "animation": strings.TrimSuffix(a.playGani, ".gani"), "standing_on": mcpTypeName(ed.TileTypeAt(cx, cy))}
	if a.playSignOpen {
		state["sign"] = map[string]any{"showing": a.playSignLines[a.playSignPage:min(a.playSignPage+3, len(a.playSignLines))], "page": a.playSignPage/3 + 1, "pages": (len(a.playSignLines) + 2) / 3, "text": strings.Join(a.playSignLines, "\n"), "note": `The player cannot walk while this is open: play_move with action "next" turns the page or closes it.`}
	}
	if a.playCarrying != "" {
		state["carrying"] = a.playCarrying
	}
	if a.playHidden {
		state["hidden_under"] = a.playHiddenType
	}
	if a.playNoclip {
		state["noclip"] = true
	}
	if a.player.Nick != "" && a.playNickTimer > 0 {
		state["nick"] = a.player.Nick
	}
	if a.playChatMsg != "" && a.playChatTimer > 0 {
		state["chat"] = a.playChatMsg
	}
	if !ed.CanStandAt(cx, cy) {
		if a.playNoclip {
			state["inside_wall"] = "The body overlaps a blocking tile, which noclip allows. Walk to free ground before turning noclip off."
		} else {
			state["stuck"] = "The body overlaps a blocking tile, so the player cannot move. Start where a 2x2 block of tiles is free (level_get_walkability)."
		}
	}
	for _, m := range ed.Members {
		if int(math.Floor(cx/16/level.MemberSize)) == m.X && int(math.Floor(cy/16/level.MemberSize)) == m.Y {
			state["member"] = map[string]any{"name": m.Name, "body": map[string]any{"x": mcpRound2(cx/16 - 1 - float64(m.X*level.MemberSize)), "y": mcpRound2(cy/16 - 1 - float64(m.Y*level.MemberSize))}}
		}
	}
	return state
}

func (a *App) mcpObstacles(direction string) []map[string]any {
	cx, cy := a.mcpBody()
	step := map[string][2]float64{"up": {0, -1}, "down": {0, 1}, "left": {-1, 0}, "right": {1, 0}}[direction]
	found := []map[string]any{}
	var seen [][2]int
	for _, side := range []float64{-0.9, 0, 0.9} {
		x, y := cx+step[0]*19.2+step[1]*side*16, cy+step[1]*19.2+step[0]*side*16
		tile := [2]int{int(math.Floor(x / 16)), int(math.Floor(y / 16))}
		if kind := a.playingLevel.TileTypeAt(x, y); (kind == 22 || kind == 20) && !slices.Contains(seen, tile) {
			seen = append(seen, tile)
			found = append(found, map[string]any{"tile": tile, "type": mcpTypeName(kind)})
		}
	}
	return found
}

func (a *App) mcpSettle(steps int) {
	for range steps {
		if a.mcpPlaying() {
			a.updatePlay(a.playingLevel, mcpPlayStep)
		}
	}
}

// mcpWalk holds a direction until the distance is covered, the player stops moving, a sign opens or a link is taken.
func (a *App) mcpWalk(direction int, tiles float64) {
	start, ed := [2]float64{a.playX, a.playY}, a.playingLevel
	key := []*bool{&a.keyUp, &a.keyLeft, &a.keyDown, &a.keyRight}[direction]
	a.playSignLock = false
	still := 0
	for step := 0; step < int(math.Ceil(tiles*16/(192*mcpPlayStep)))*4+8 && a.playingLevel == ed && still < 4; step++ {
		x, y := a.playX, a.playY
		walked := math.Abs(x-start[0]) + math.Abs(y-start[1])
		if walked >= tiles*16-0.5 {
			break
		}
		moved := func() bool { return math.Abs(a.playX-x)+math.Abs(a.playY-y) >= 0.01 }
		dt := math.Min(mcpPlayStep, math.Max(0.005, (tiles*16-walked)/192))
		*key = true
		a.updatePlay(ed, dt)
		for !moved() && dt > 0.004 && a.playingLevel == ed && !a.playSignOpen {
			dt /= 2
			a.updatePlay(ed, dt)
		}
		if moved() {
			still = 0
		} else {
			still++
		}
		if a.playSignOpen {
			break
		}
	}
	*key = false
}

func (a *App) mcpPlayAction(action string) string {
	switch {
	case a.playSignOpen && action != "next":
		return `nothing: a sign is open. Close it with action "next" first`
	case action == "sword" && a.playCarrying != "":
		return fmt.Sprintf(`nothing: the player is carrying a %s, and the sword key would throw it. Use action "throw"`, a.playCarrying)
	case action == "sword":
		a.startPlayAttack()
		a.mcpSettle(5)
		return "swung the sword"
	case action == "grab":
		a.tryPlayGrab()
		a.mcpSettle(4)
		if a.playSignOpen {
			return "grabbed and is reading a sign"
		}
		return "grabbed"
	case action == "next":
		if !a.playSignOpen {
			return "no sign is open"
		}
		if a.advancePlaySign(); !a.playSignOpen {
			return "closed the sign"
		}
		return "turned the page"
	case action == "lift":
		switch {
		case a.playCarrying != "":
			return "already carrying a " + a.playCarrying
		case !a.objectPickup:
			return "picking things up is turned off in the level editor settings (app_update_settings, editor.objectPickup)"
		case a.tryLiftPlayObject():
			a.mcpSettle(5)
			return "lifted a " + a.playCarrying
		}
		return "nothing to lift: stand right in front of a bush, vase, stone or sign (a 2x2 tile object of the classic tileset) and face it"
	case action == "throw":
		if a.playCarrying == "" {
			return "nothing is being carried"
		}
		carried := a.playCarrying
		a.mcpSettle(5)
		a.throwPlayObject()
		return "threw the " + carried
	}
	ok := a.tryPlayHide()
	switch {
	case a.playHidden:
		return "hiding under the " + a.playHiddenType
	case ok:
		return "came out of hiding"
	}
	return "nothing to hide under: carry a bush or a stone first"
}

func (a *App) registerPlayTools(r *mcp.Registry) {
	r.Tool("play_start", func(args mcp.Args) (any, error) {
		if a.playMode {
			a.togglePlay()
		}
		t, err := a.mcpUse(args.Str("level"))
		if err != nil {
			return nil, err
		}
		x, y := args.NumOr("x", float64(t.w)/2), args.NumOr("y", float64(t.h)/2)
		if x+2 > float64(t.w) || y+2 > float64(t.h) {
			return nil, mcp.Failf("Start position %v,%v leaves no room for the player's 2x2 body inside %s.", x, y, t.label())
		}
		a.togglePlay()
		if !a.mcpPlaying() {
			return nil, mcp.Failf("Play mode could not be started in %s.", t.label())
		}
		a.playX, a.playY = (float64(t.ox)+x+1)*16, (float64(t.oy)+y+1)*16-7
		for i, o := range t.ed.Level.Objects {
			if o.Type == levelfmt.ObjLink && a.playX+13 > o.X*16 && a.playX-13 < (o.X+float64(max(1, o.Width)))*16 && a.playY+20 > o.Y*16 && a.playY-6 < (o.Y+float64(max(1, o.Height)))*16 {
				a.playLinkActive[i] = true
			}
		}
		return a.mcpPlayState(), nil
	})
	r.Tool("play_move", func(args mcp.Args) (any, error) {
		if !a.mcpPlaying() {
			return nil, mcp.Failf("Play mode is not running. Start it with play_start.")
		}
		before := a.mcpPlayState()
		direction, tiles, action := args.Str("direction"), args.NumOr("tiles", 1), args.Str("action")
		if args.Has("noclip") {
			a.playNoclip = args.Bool("noclip")
		}
		reading, note := a.playSignOpen, ""
		start, startLevel := [2]float64{a.playX, a.playY}, a.playingLevel
		if direction != "" && reading {
			note = `A sign is open, so the player did not walk. Turn its pages and close it with action "next" first.`
		} else if direction != "" {
			a.mcpWalk(slices.Index(mcpDirections, direction), tiles)
		}
		jumped := a.playingLevel != startLevel || direction != "" && (math.Abs(a.playX-start[0])+math.Abs(a.playY-start[1]))/16 > tiles+3
		acted := ""
		if action != "" && a.mcpPlaying() {
			acted = a.mcpPlayAction(action)
		}
		if args.Has("say") && a.mcpPlaying() {
			a.playChatText = args.Str("say")
			a.submitPlayChat()
		}
		a.keyLeft, a.keyRight, a.keyUp, a.keyDown = false, false, false, false
		if !a.mcpPlaying() {
			return map[string]any{"playing": false, "note": "Play mode ended."}, nil
		}
		after := a.mcpPlayState()
		if acted != "" {
			after["action"] = acted
		}
		if note != "" {
			after["note"] = note
		}
		if jumped {
			after["warped_from"] = before["level"]
			if member, ok := before["member"].(map[string]any); ok {
				after["warped_from"] = member["name"]
			}
			return after, nil
		}
		dx, dy := (a.playX-start[0])/16, (a.playY-start[1])/16
		after["moved"] = map[string]any{"x": mcpRound2(dx), "y": mcpRound2(dy)}
		if direction != "" && !reading && a.playSignOpen {
			after["note"] = "The player touched a sign (or an NPC that says something) and is reading it."
		} else if direction != "" && !reading && tiles > 0 && math.Abs(dx)+math.Abs(dy) < tiles-0.3 {
			blocked := a.mcpObstacles(direction)
			after["blocked"], after["blocked_by"] = true, blocked
			if len(blocked) == 0 && after["stuck"] == nil && after["note"] == nil {
				after["note"] = "No blocking tile is directly ahead; an NPC or the level edge may be stopping the player."
			}
		}
		return after, nil
	})
	r.Tool("play_get_state", func(mcp.Args) (any, error) {
		if !a.mcpPlaying() {
			return map[string]any{"playing": false}, nil
		}
		return a.mcpPlayState(), nil
	})
	r.Tool("play_stop", func(mcp.Args) (any, error) {
		if a.playMode {
			if i := slices.IndexFunc(a.docs, func(d *Doc) bool { return d.Level != nil && d.Level == a.playingLevel }); i >= 0 {
				a.active = i
			}
			a.togglePlay()
		}
		return map[string]any{"playing": false}, nil
	})
}
