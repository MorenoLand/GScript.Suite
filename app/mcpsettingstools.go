//go:build !js

package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/mcp"
)

var mcpBundledFolders = map[string]string{"images": "images", "particle_images": "images/particleemu", "ganis": "ganis", "levels": "levels", "sounds": "sounds", "npcs": "objects"}

var mcpGaniActions = map[string]string{
	"save": "Save", "open": "Open", "undo": "Undo", "redo": "Redo", "play": "Play / Pause", "zoomIn": "Zoom In", "zoomOut": "Zoom Out", "deselect": "Deselect / Close", "deletePiece": "Delete Piece",
	"selectAll": "Select All Sprites", "cycleSprite": "Cycle Sprite (Shift = add)", "layerUp": "Layer Up", "layerDown": "Layer Down", "prevFrame": "Previous Frame", "nextFrame": "Next Frame",
	"togglePanels": "Toggle Panels", "resetEditor": "Reset Editor", "infoDialog": "About / Info", "settingsDialog": "Settings",
}

var mcpFontStyles = []string{"normal", "italic", "bold", "bold italic"}

// mcpGaniBinding converts a stored gani shortcut to the form the tools use.
func mcpGaniBinding(binding string) string {
	mods, name := splitBinding(binding)
	prefix := strings.ToLower(strings.TrimSuffix(binding, name))
	if mods == 0 {
		prefix = ""
	}
	return prefix + mcpDefault(map[string]string{"Space": " ", "Esc": "Escape", "Del": "Delete"}[name], name)
}

func mcpStoredBinding(binding string) string {
	mods, name := splitBinding(binding)
	prefix := ""
	if mods != 0 {
		parts := strings.Split(strings.TrimSuffix(binding, "+"+name), "+")
		for i, p := range parts {
			parts[i] = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
		}
		prefix = strings.Join(parts, "+") + "+"
	}
	switch {
	case name == " " || strings.EqualFold(name, "space"):
		name = "Space"
	case strings.EqualFold(name, "escape"):
		name = "Esc"
	case strings.EqualFold(name, "delete"):
		name = "Del"
	}
	return prefix + name
}

func (a *App) mcpEditorSettings() map[string]any {
	return map[string]any{
		"nickFontSize": a.nickFontSize, "chatFontSize": a.chatFontSize, "uiFont": a.uiFont, "uiFontSize": a.uiFontSize, "uiFontStyle": mcpFontStyles[a.uiFontStyle%len(mcpFontStyles)],
		"uiScale": float64(a.uiScale) / 100, "voidColor": fmt.Sprintf("#%02x%02x%02x", a.voidColor.R, a.voidColor.G, a.voidColor.B), "playFlowers": a.playFlowers, "objectPickup": a.objectPickup,
	}
}

func (a *App) mcpPlayerSettings() map[string]any {
	p := a.player
	colors := make([]any, len(p.Colors))
	for i, name := range p.Colors {
		if n := slices.Index(playerColorNames, name); n > 0 {
			colors[i] = n - 1
		}
	}
	ganis := map[string]string{}
	for i, name := range playerGaniNames {
		ganis[name] = p.Ganis[i]
	}
	return map[string]any{"HEAD": p.Head, "BODY": p.Body, "SHIELD": p.Shield, "SWORD": p.Sword, "ATTR1": p.Hat, "nick": p.Nick, "colors": colors, "ganis": ganis}
}

func (a *App) mcpLevelKeybinds() map[string]string {
	out := map[string]string{}
	for _, d := range levelKeyDefs {
		if d.action != "" {
			out[d.action] = a.levelBinding(d.action)
		}
	}
	return out
}

func (a *App) mcpGaniKeybinds() map[string]string {
	out := map[string]string{}
	for action, label := range mcpGaniActions {
		if i := slices.IndexFunc(a.keybinds, func(k keybindRow) bool { return k.action == label }); i >= 0 {
			out[action] = mcpGaniBinding(a.keybinds[i].key)
		}
	}
	return out
}

type mcpSetting struct {
	get   func() any
	set   func(any)
	check func(any) string
}

func mcpFlag(v *bool) mcpSetting {
	return mcpSetting{func() any { return *v }, func(n any) { *v = n.(bool) }, func(n any) string {
		if _, ok := n.(bool); !ok {
			return "must be a boolean"
		}
		return ""
	}}
}

func mcpWhole(v *int, low, high int) mcpSetting {
	return mcpSetting{func() any { return *v }, func(n any) { *v = int(n.(float64)) }, func(n any) string {
		if f, ok := n.(float64); !ok || f != math.Trunc(f) || f < float64(low) || f > float64(high) {
			return fmt.Sprintf("must be a whole number from %d to %d", low, high)
		}
		return ""
	}}
}

func (a *App) mcpGaniSettings() map[string]mcpSetting {
	text := func(get func() string, set func(string), valid func(string) string) mcpSetting {
		return mcpSetting{func() any { return get() }, func(n any) { set(n.(string)) }, func(n any) string {
			if s, ok := n.(string); ok {
				return valid(s)
			}
			return "must be a string"
		}}
	}
	return map[string]mcpSetting{
		"font": text(func() string { return a.uiFont }, func(s string) { a.setUIFont(s, a.uiFontStyle, a.uiFontSize) }, func(string) string { return "" }),
		"font_size": {func() any { return a.uiFontSize }, func(n any) { a.setUIFont("", a.uiFontStyle, int(n.(float64))) }, func(n any) string {
			if f, ok := n.(float64); !ok || !slices.Contains([]float64{8, 10, 12, 14, 16, 18, 20}, f) {
				return "must be one of 8, 10, 12, 14, 16, 18, 20"
			}
			return ""
		}},
		"font_style": text(func() string { return mcpFontStyles[a.uiFontStyle%len(mcpFontStyles)] }, func(s string) { a.setUIFont("", slices.Index(mcpFontStyles, s), a.uiFontSize) }, func(s string) string {
			if !slices.Contains(mcpFontStyles, s) {
				return "must be one of " + strings.Join(mcpFontStyles, ", ")
			}
			return ""
		}),
		"ui_scale": {func() any { return float64(a.uiScale) / 100 }, func(n any) { a.uiScale = int(math.Round(n.(float64) * 100)) }, func(n any) string {
			if f, ok := n.(float64); !ok || f < 0.5 || f > 2 {
				return "must be from 0.5 to 2"
			}
			return ""
		}},
		"swap_keys": mcpFlag(&a.swapKeys), "pixel_rendering": mcpFlag(&a.pixelPerfect), "auto_save": mcpFlag(&a.autosave), "show_gani_guides": mcpFlag(&a.ganiGuides),
		"gif_animations": mcpFlag(&a.gifAnimations), "light_effects": mcpFlag(&a.lightEffects), "show_placeholders": mcpFlag(&a.showPlaceholders), "timeline_previews": mcpFlag(&a.timelinePreviews), "show_grid": mcpFlag(&a.showGrid),
		"selection_border_color": text(func() string {
			return fmt.Sprintf("#%02x%02x%02x", a.selBorderColor.R, a.selBorderColor.G, a.selBorderColor.B)
		}, func(s string) { a.selBorderColor, _ = parseHexColor(s) }, mcpColorProblem),
		"selection_border_thickness": mcpWhole(&a.selBorderWidth, 1, 10), "selection_border_opacity": mcpWhole(&a.selBorderOpacity, 0, 100),
	}
}

func mcpColorProblem(s string) string {
	if _, ok := parseHexColor(s); !ok || !strings.HasPrefix(s, "#") {
		return `must be a colour like "#00ff00"`
	}
	return ""
}

func mcpSortedKeys[V any](m map[string]V) string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return strings.Join(out, ", ")
}

// mcpCheckBindings validates shortcut changes and reports clashes they introduce.
func mcpCheckBindings(changes mcp.Args, current, defaults map[string]string, field string) (map[string]string, error) {
	next := map[string]string{}
	for k, v := range current {
		next[k] = v
	}
	for action, value := range changes {
		if _, ok := current[action]; !ok {
			return nil, mcp.Failf("Unknown key binding %s. Actions: %s.", action, mcpSortedKeys(current))
		}
		binding, ok := value.(string)
		if !ok {
			return nil, mcp.Failf(`%s.%s must be a key such as "F5", "ctrl+s" or " " (space); an empty string restores "%s".`, field, action, defaults[action])
		}
		next[action] = mcpDefault(binding, defaults[action])
	}
	var clashes []string
	for action := range changes {
		for other := range next {
			if other != action && strings.EqualFold(next[other], next[action]) && !strings.EqualFold(current[other], current[action]) {
				clashes = append(clashes, fmt.Sprintf("%s and %s (%s)", action, other, next[action]))
			}
		}
	}
	if len(clashes) > 0 {
		slices.Sort(clashes)
		return nil, mcp.Failf("That would give two actions the same key: %s. Change one of them in the same call.", strings.Join(clashes, "; "))
	}
	return next, nil
}

func (a *App) mcpUpdateSettings(args mcp.Args) (any, error) {
	scheme := args.Str("color_scheme")
	if args.Has("color_scheme") && !slices.Contains(codeSchemeNames, scheme) {
		return nil, mcp.Failf("Unknown colour scheme %q. Schemes: %s.", scheme, strings.Join(codeSchemeNames, ", "))
	}
	editor, current := args.Obj("editor"), a.mcpEditorSettings()
	for key, value := range editor {
		old, ok := current[key]
		if !ok {
			return nil, mcp.Failf("Unknown editor setting %s. Settings: %s.", key, mcpSortedKeys(current))
		}
		valid := false
		switch old.(type) {
		case string:
			_, valid = value.(string)
		case bool:
			_, valid = value.(bool)
		default:
			_, valid = value.(float64)
		}
		if !valid {
			shown, _ := json.Marshal(old)
			return nil, mcp.Failf("%s has the wrong type (it is %s now).", key, shown)
		}
		if key == "voidColor" && mcpColorProblem(value.(string)) != "" {
			return nil, mcp.Failf("voidColor %s.", mcpColorProblem(value.(string)))
		}
		if key == "uiFontStyle" && !slices.Contains(mcpFontStyles, value.(string)) {
			return nil, mcp.Failf("uiFontStyle must be one of %s.", strings.Join(mcpFontStyles, ", "))
		}
	}
	player := a.player
	for key, value := range args.Obj("player") {
		text, isText := value.(string)
		switch field := map[string]*string{"HEAD": &player.Head, "BODY": &player.Body, "SHIELD": &player.Shield, "SWORD": &player.Sword, "ATTR1": &player.Hat, "nick": &player.Nick}[key]; {
		case field != nil && isText:
			*field = text
		case field != nil:
			return nil, mcp.Failf("%s must be a string.", key)
		case key == "colors":
			list, ok := value.([]any)
			if !ok || len(list) > len(player.Colors) {
				return nil, mcp.Failf("colors must be an array of up to %d colour numbers or null.", len(player.Colors))
			}
			for i, entry := range list {
				n, number := entry.(float64)
				switch {
				case entry == nil:
					player.Colors[i] = ""
				case number && n >= 0 && int(n) < len(playerColorNames)-1:
					player.Colors[i] = playerColorNames[int(n)+1]
				default:
					return nil, mcp.Failf("colors[%d] must be a colour number from 0 to %d, or null.", i, len(playerColorNames)-2)
				}
			}
		case key == "ganis":
			ganis, ok := value.(map[string]any)
			if !ok {
				return nil, mcp.Failf("ganis must be an object.")
			}
			for name, file := range ganis {
				i := slices.Index(playerGaniNames[:], name)
				s, isName := file.(string)
				if i < 0 || !isName {
					return nil, mcp.Failf("ganis takes file names for %s.", strings.Join(playerGaniNames[:], ", "))
				}
				player.Ganis[i] = s
			}
		default:
			return nil, mcp.Failf("Unknown player setting %s. Settings: %s.", key, mcpSortedKeys(a.mcpPlayerSettings()))
		}
	}
	levelDefaults := map[string]string{}
	for _, d := range levelKeyDefs {
		if d.action != "" {
			levelDefaults[d.action] = d.def
		}
	}
	levelKeys, err := mcpCheckBindings(args.Obj("keybinds"), a.mcpLevelKeybinds(), levelDefaults, "keybinds")
	if err != nil {
		return nil, err
	}
	ganiDefaults := map[string]string{}
	for action, label := range mcpGaniActions {
		if i := slices.IndexFunc(a.keybinds, func(k keybindRow) bool { return k.action == label }); i >= 0 {
			ganiDefaults[action] = mcpGaniBinding(a.keybinds[i].def)
		}
	}
	ganiKeys, err := mcpCheckBindings(args.Obj("gani_keybinds"), a.mcpGaniKeybinds(), ganiDefaults, "gani_keybinds")
	if err != nil {
		return nil, err
	}
	ganiSettings := a.mcpGaniSettings()
	for name, value := range args.Obj("gani_editor") {
		setting, ok := ganiSettings[name]
		if !ok {
			return nil, mcp.Failf("Unknown gani editor setting %s. Settings: %s.", name, mcpSortedKeys(ganiSettings))
		}
		if problem := setting.check(value); problem != "" {
			return nil, mcp.Failf("gani_editor.%s %s.", name, problem)
		}
	}
	for name, value := range args.Obj("gani_editor") {
		ganiSettings[name].set(value)
	}
	for action := range args.Obj("gani_keybinds") {
		for i := range a.keybinds {
			if a.keybinds[i].action == mcpGaniActions[action] {
				a.keybinds[i].key = mcpStoredBinding(ganiKeys[action])
			}
		}
	}
	if args.Has("color_scheme") {
		a.setCodeScheme(scheme)
	}
	for key, value := range editor {
		switch key {
		case "nickFontSize":
			a.nickFontSize = int(value.(float64))
		case "chatFontSize":
			a.chatFontSize = int(value.(float64))
		case "uiFont":
			a.setUIFont(value.(string), a.uiFontStyle, a.uiFontSize)
		case "uiFontSize":
			a.setUIFont("", a.uiFontStyle, int(value.(float64)))
		case "uiFontStyle":
			a.setUIFont("", slices.Index(mcpFontStyles, value.(string)), a.uiFontSize)
		case "uiScale":
			a.uiScale = clamp(int(math.Round(value.(float64)*100)), 50, 200)
		case "voidColor":
			a.voidColor, _ = parseHexColor(value.(string))
		case "playFlowers":
			a.playFlowers = value.(bool)
		case "objectPickup":
			a.objectPickup = value.(bool)
		}
	}
	a.player = player
	for action := range args.Obj("keybinds") {
		a.assignKeybind("level:"+action, levelKeys[action])
	}
	a.saveSettings()
	out := map[string]any{"color_scheme": a.codeScheme, "editor": a.mcpEditorSettings(), "player": a.mcpPlayerSettings()}
	if args.Has("keybinds") {
		out["keybinds"] = a.mcpLevelKeybinds()
	}
	if args.Has("gani_keybinds") {
		out["gani_keybinds"] = a.mcpGaniKeybinds()
	}
	if args.Has("gani_editor") {
		values := map[string]any{}
		for name, setting := range ganiSettings {
			values[name] = setting.get()
		}
		out["gani_editor"] = values
	}
	return out, nil
}

func mcpFindImage(name string) (image.Image, error) {
	if filepath.IsAbs(name) {
		data, err := os.ReadFile(name)
		if err != nil {
			return nil, mcp.Failf("No such file: %s", name)
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, mcp.Failf("%s could not be read as an image.", name)
		}
		return img, nil
	}
	for _, folder := range []string{"images/", "images/particleemu/"} {
		if img, err := assets.Image(folder + name); err == nil {
			return img, nil
		}
	}
	return nil, mcp.Failf("No image named %q is bundled with GSuite or in the workspace folder. app_list_bundled_files and workspace_find_files list what there is.", name)
}

func (a *App) mcpViewImage(args mcp.Args) (any, error) {
	name := args.Str("image")
	img, err := mcpFindImage(name)
	if err != nil {
		return nil, err
	}
	size := img.Bounds().Size()
	x, y := args.Int("x"), args.Int("y")
	if x >= size.X || y >= size.Y {
		return nil, mcp.Failf("%s is %dx%d pixels; the region starts outside it.", name, size.X, size.Y)
	}
	width, height := min(args.IntOr("width", size.X-x), size.X-x), min(args.IntOr("height", size.Y-y), size.Y-y)
	scale := args.Int("scale")
	if scale == 0 {
		scale = max(1, min(8, 960/max(width, height)))
	}
	grid, step := args.IntOr("grid", 16), 16
	for _, count := range []int{1, 2, 4, 8} {
		if count*grid*scale >= 30 {
			step = count
			break
		}
	}
	crop := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(crop, crop.Bounds(), img, img.Bounds().Min.Add(image.Pt(x, y)), draw.Src)
	framed, err := a.mcpWithGrid(mcpResize(crop, float64(scale), false, color.NRGBA{R: 0x3a, G: 0x3a, B: 0x3a, A: 255}), image.Rect(x, y, x+width, y+height), float64(scale), grid*step, 0)
	if err != nil {
		return nil, err
	}
	return mcp.Parts(map[string]any{"image": name, "size": strconv.Itoa(size.X) + "x" + strconv.Itoa(size.Y), "showing": map[string]any{"x": x, "y": y, "width": width, "height": height}, "scale": scale, "grid_every_pixels": grid * step}, mcpPicture(framed)), nil
}

func (a *App) registerSettingsTools(r *mcp.Registry) {
	r.Tool("app_get_custom_css", func(args mcp.Args) (any, error) {
		if !args.Bool("example") {
			return map[string]any{"source": "applied theme", "applied": a.customCSS != "", "characters": len(a.customCSS), "css": a.customCSS}, nil
		}
		data, err := assets.Read(exampleThemeFile)
		if err != nil {
			return nil, mcp.Failf("The example theme could not be read: %s", err.Error())
		}
		return map[string]any{"source": "example-theme.css", "characters": len(data), "css": string(data)}, nil
	})
	r.Tool("app_set_custom_css", func(args mcp.Args) (any, error) {
		css, example := args.Str("css"), args.Bool("example")
		switch {
		case example && css != "":
			return nil, mcp.Failf("Give css or example, not both.")
		case !example && !args.Has("css"):
			return nil, mcp.Failf("Give the css to apply (empty to remove the theme), or example: true.")
		case example:
			data, err := assets.Read(exampleThemeFile)
			if err != nil {
				return nil, mcp.Failf("The example theme could not be read: %s", err.Error())
			}
			css = string(data)
		}
		a.setCustomCSS(css)
		out := map[string]any{"applied": a.customCSS != "", "characters": len(a.customCSS)}
		if example {
			out["source"] = "example-theme.css"
		}
		return out, nil
	})
	r.Tool("app_list_bundled_files", func(args mcp.Args) (any, error) {
		kind, query := args.Str("kind"), strings.ToLower(args.Str("query"))
		files := []string{}
		for _, f := range assets.ListFiles(mcpBundledFolders[kind]) {
			if name := path.Base(f); name != "index.json" && strings.Contains(strings.ToLower(name), query) {
				files = append(files, name)
			}
		}
		return map[string]any{"kind": kind, "count": len(files), "files": files}, nil
	})
	r.Tool("app_view_image", a.mcpViewImage)
	r.Tool("app_get_settings", func(mcp.Args) (any, error) {
		gani := map[string]any{}
		for name, setting := range a.mcpGaniSettings() {
			gani[name] = setting.get()
		}
		status := a.mcpStatus()
		status.Token = ""
		return map[string]any{"color_scheme": mcpDefault(a.codeScheme, "Default"), "color_schemes": codeSchemeNames, "custom_css": map[string]any{"applied": a.customCSS != "", "characters": len(a.customCSS)}, "editor": a.mcpEditorSettings(),
			"keybinds": a.mcpLevelKeybinds(), "player": a.mcpPlayerSettings(), "gani_editor": gani, "gani_keybinds": a.mcpGaniKeybinds(), "mcp": status}, nil
	})
	r.Tool("app_update_settings", a.mcpUpdateSettings)
	r.Unlocked("app_check_for_update", func(mcp.Args) (any, error) {
		current := appVersion()
		var manifest struct {
			Version string `json:"version"`
		}
		data, err := fetchBytes(updateManifestURL)
		if err == nil {
			err = json.Unmarshal(data, &manifest)
		}
		if err != nil || manifest.Version == "" {
			why := "no version in the update manifest"
			if err != nil {
				why = err.Error()
			}
			return map[string]any{"current_version": current, "update_available": false, "could_not_check": why}, nil
		}
		available := mcpNewer(manifest.Version, current)
		latest := current
		if available {
			latest = manifest.Version
		}
		return map[string]any{"current_version": current, "update_available": available, "latest_version": latest}, nil
	})
}
