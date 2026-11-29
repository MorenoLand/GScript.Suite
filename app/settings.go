package app

import (
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"

	gioapp "gioui.org/app"
	"gioui.org/unit"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

type settingsData struct {
	Theme            string            `json:"theme"`
	MovieAutoOff     bool              `json:"movieAutoOff"`
	ChatFontSize     int               `json:"chatFontSize"`
	NickFontSize     int               `json:"nickFontSize"`
	TileTranslucency int               `json:"tileTranslucency"`
	ZoomSpeed        int               `json:"zoomSpeed"`
	ShowGrid         bool              `json:"showGrid"`
	SnapGrid         bool              `json:"snapGrid"`
	Autosave         bool              `json:"autosave"`
	FadeLayers       bool              `json:"fadeLayers"`
	ShowMinimap      bool              `json:"showMinimap"`
	VoidColor        string            `json:"voidColor"`
	SelBorderColor   string            `json:"selBorderColor"`
	SelBorderWidth   int               `json:"selBorderWidth"`
	SelBorderOpacity int               `json:"selBorderOpacity"`
	SwapKeys         bool              `json:"swapKeys"`
	PixelPerfect     bool              `json:"pixelPerfect"`
	GaniGuides       bool              `json:"showGaniGuides"`
	GifAnimations    bool              `json:"gifAnimations"`
	LightEffects     bool              `json:"lightEffects"`
	ShowPlaceholders bool              `json:"showPlaceholders"`
	TimelinePreviews *bool             `json:"editorTimelinePreviews,omitempty"`
	Keybinds         map[string]string `json:"keybinds"`
	ScriptFolders    []string          `json:"gscriptReferenceFolders"`
	LevelKeys        map[string]string `json:"levelKeybinds"`
	UIFont           string            `json:"uiFont"`
	UIFontStyle      int               `json:"uiFontStyle"`
	UIFontSize       int               `json:"uiFontSize"`
	UIScale          int               `json:"uiScale"`
	PlayFlowers      bool              `json:"playFlowers"`
	ObjectPickup     bool              `json:"objectPickup"`
	Player           playerSettings    `json:"player"`
	CustomCSS        string            `json:"customCSS"`
	WorkingDir       string            `json:"workingDir"`
	SkipUpdate       string            `json:"skipUpdate"`
}

func (a *App) settingsFile() string {
	dir, err := gioapp.DataDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, "settings.json")
}

func (a *App) loadSettings() {
	if a.win == nil {
		return
	}
	path := a.settingsFile()
	if path == "" {
		return
	}
	a.settingsPath = path
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	s := a.settingsSnapshot()
	if json.Unmarshal(data, &s) != nil {
		return
	}
	a.setCodeScheme(s.Theme)
	if s.ChatFontSize > 0 {
		a.chatFontSize = s.ChatFontSize
	}
	if s.NickFontSize > 0 {
		a.nickFontSize = s.NickFontSize
	}
	a.tileTranslucency, a.movieAutoOff = s.TileTranslucency, s.MovieAutoOff
	if s.ZoomSpeed > 0 {
		a.zoomSpeed = s.ZoomSpeed
	}
	a.showGrid = false
	a.snapGrid = s.SnapGrid
	a.autosave = s.Autosave
	a.fadeLayers = s.FadeLayers
	a.showMinimap = s.ShowMinimap
	if col, ok := parseHexColor(s.VoidColor); ok {
		a.voidColor = col
	}
	if col, ok := parseHexColor(s.SelBorderColor); ok {
		a.selBorderColor = col
	}
	if s.SelBorderWidth > 0 {
		a.selBorderWidth = s.SelBorderWidth
	}
	if s.SelBorderOpacity > 0 {
		a.selBorderOpacity = s.SelBorderOpacity
	}
	a.swapKeys = s.SwapKeys
	a.pixelPerfect = s.PixelPerfect
	a.ganiGuides = s.GaniGuides
	a.gifAnimations = s.GifAnimations
	a.lightEffects = s.LightEffects
	a.showPlaceholders = s.ShowPlaceholders
	a.timelinePreviews = s.TimelinePreviews == nil || *s.TimelinePreviews
	a.scriptFolders = s.ScriptFolders
	a.levelKeys, a.playFlowers, a.objectPickup, a.player = s.LevelKeys, s.PlayFlowers, s.ObjectPickup, s.Player
	a.setUIFont(s.UIFont, s.UIFontStyle, s.UIFontSize)
	a.customCSS = s.CustomCSS
	a.skipUpdate = s.SkipUpdate
	if info, err := os.Stat(s.WorkingDir); s.WorkingDir != "" && err == nil && info.IsDir() {
		assets.SetWorkspace(s.WorkingDir)
	}
	a.setCodeScheme(a.codeScheme)
	if s.UIScale > 0 {
		a.uiScale = s.UIScale
	}
	for i := range a.keybinds {
		if k, ok := s.Keybinds[a.keybinds[i].action]; ok && k != "" {
			a.keybinds[i].key = k
		}
	}
}

func (a *App) setUIFont(name string, style, size int) {
	if name != "" {
		a.uiFont = name
	}
	a.uiFontStyle, a.metrics.FontStyle, a.metrics.FontName = style, style, uiFontAlias(a.uiFont)
	if size >= 8 {
		a.uiFontSize, a.metrics.BodySize, a.metrics.SmallSize = size, unit.Sp(size), unit.Sp(max(8, size-1))
	}
}

func (a *App) saveSettings() {
	if a.win == nil {
		return
	}
	if a.settingsPath == "" {
		a.settingsPath = a.settingsFile()
	}
	if a.settingsPath == "" {
		return
	}
	data, err := json.MarshalIndent(a.settingsSnapshot(), "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(a.settingsPath), 0o755)
	_ = os.WriteFile(a.settingsPath, data, 0o644)
}

func (a *App) settingsSnapshot() settingsData {
	s := settingsData{
		Theme:            a.codeScheme,
		ChatFontSize:     a.chatFontSize,
		NickFontSize:     a.nickFontSize,
		TileTranslucency: a.tileTranslucency,
		MovieAutoOff:     a.movieAutoOff,
		ZoomSpeed:        a.zoomSpeed,
		ShowGrid:         a.showGrid,
		SnapGrid:         a.snapGrid,
		Autosave:         a.autosave,
		FadeLayers:       a.fadeLayers,
		ShowMinimap:      a.showMinimap,
		VoidColor:        fmt.Sprintf("#%02x%02x%02x", a.voidColor.R, a.voidColor.G, a.voidColor.B),
		SelBorderColor:   fmt.Sprintf("#%02x%02x%02x", a.selBorderColor.R, a.selBorderColor.G, a.selBorderColor.B),
		SelBorderWidth:   a.selBorderWidth,
		SelBorderOpacity: a.selBorderOpacity,
		SwapKeys:         a.swapKeys,
		PixelPerfect:     a.pixelPerfect,
		GaniGuides:       a.ganiGuides,
		GifAnimations:    a.gifAnimations,
		LightEffects:     a.lightEffects,
		ShowPlaceholders: a.showPlaceholders,
		TimelinePreviews: &a.timelinePreviews,
		ScriptFolders:    a.scriptFolders,
		Keybinds:         map[string]string{},
		LevelKeys:        a.levelKeys,
		UIFont:           a.uiFont,
		UIFontStyle:      a.uiFontStyle,
		UIFontSize:       a.uiFontSize,
		UIScale:          a.uiScale,
		PlayFlowers:      a.playFlowers,
		ObjectPickup:     a.objectPickup,
		Player:           a.player,
		CustomCSS:        a.customCSS,
		WorkingDir:       assets.Workspace(),
		SkipUpdate:       a.skipUpdate,
	}
	for _, kb := range a.keybinds {
		s.Keybinds[kb.action] = kb.key
	}
	return s
}

func (a *App) clearPersistentSettings() {
	if a.settingsPath != "" {
		_ = os.Remove(a.settingsPath)
	}
	a.clearTileObjectsStore()
	a.clearLevelGenStore()
}

func (a *App) applySettings() {
	a.setTheme(a.codeScheme)
	for _, d := range a.docs {
		if d.Level != nil {
			d.Level.ShowGrid = a.showGrid
			d.Level.Snap = a.snapGrid
			d.Level.Fade = a.fadeLayers
		}
	}
	a.saveSettings()
}

func parseHexColor(s string) (color.NRGBA, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return color.NRGBA{}, false
	}
	var r, g, b uint8
	if _, err := fmt.Sscanf(s, "%02x%02x%02x", &r, &g, &b); err != nil {
		return color.NRGBA{}, false
	}
	return color.NRGBA{R: r, G: g, B: b, A: 255}, true
}
