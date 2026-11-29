//go:build !js

package app

import (
	"os"
	"path/filepath"
)

func (a *App) tileObjectsStorePath() string {
	if a.settingsPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(a.settingsPath), "tileobjects.json")
}

func (a *App) readTileObjectsStore() []byte {
	p := a.tileObjectsStorePath()
	if p == "" {
		return nil
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	return data
}

func (a *App) writeTileObjectsStore(data []byte) {
	p := a.tileObjectsStorePath()
	if p == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	_ = os.WriteFile(p, data, 0o644)
}

func (a *App) levelGenStorePath() string {
	if a.settingsPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(a.settingsPath), "levelgen.json")
}

func (a *App) readLevelGenStore() []byte {
	data, err := os.ReadFile(a.levelGenStorePath())
	if err != nil {
		return nil
	}
	return data
}

func (a *App) writeLevelGenStore(data []byte) {
	if p := a.levelGenStorePath(); p != "" {
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, data, 0o644)
	}
}

func (a *App) clearLevelGenStore() {
	if p := a.levelGenStorePath(); p != "" {
		_ = os.Remove(p)
	}
}

func (a *App) clearTileObjectsStore() {
	if p := a.tileObjectsStorePath(); p != "" {
		_ = os.Remove(p)
	}
}

func (a *App) readTilesetStore() []byte {
	p := a.tileObjectsStorePath()
	if p == "" {
		return nil
	}
	data, _ := os.ReadFile(filepath.Join(filepath.Dir(p), "tilesets.json"))
	return data
}

func (a *App) writeTilesetStore(data []byte) bool {
	p := a.tileObjectsStorePath()
	if p == "" {
		return false
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	return os.WriteFile(filepath.Join(filepath.Dir(p), "tilesets.json"), data, 0o644) == nil
}
