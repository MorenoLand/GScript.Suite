//go:build js

package app

import "syscall/js"

const tileObjectsStoreKey = "levelEditorTileObjects"

func (a *App) readTileObjectsStore() []byte {
	v := js.Global().Get("localStorage").Call("getItem", tileObjectsStoreKey)
	if v.IsNull() || v.IsUndefined() {
		return nil
	}
	return []byte(v.String())
}

func (a *App) writeTileObjectsStore(data []byte) {
	js.Global().Get("localStorage").Call("setItem", tileObjectsStoreKey, string(data))
}

const levelGenStoreKey = "gsuite.levelgen.session"

func (a *App) readLevelGenStore() []byte {
	v := js.Global().Get("localStorage").Call("getItem", levelGenStoreKey)
	if v.IsNull() || v.IsUndefined() {
		return nil
	}
	return []byte(v.String())
}

func (a *App) writeLevelGenStore(data []byte) {
	defer func() { _ = recover() }()
	js.Global().Get("localStorage").Call("setItem", levelGenStoreKey, string(data))
}

func (a *App) clearLevelGenStore() {
	js.Global().Get("localStorage").Call("removeItem", levelGenStoreKey)
}

func (a *App) clearTileObjectsStore() {
	js.Global().Get("localStorage").Call("removeItem", tileObjectsStoreKey)
}

const tilesetStoreKey = "levelEditor_tilesetCache"

func (a *App) readTilesetStore() []byte {
	v := js.Global().Get("localStorage").Call("getItem", tilesetStoreKey)
	if v.IsNull() || v.IsUndefined() {
		return nil
	}
	return []byte(v.String())
}

func (a *App) writeTilesetStore(data []byte) (stored bool) {
	defer func() { _ = recover() }()
	js.Global().Get("localStorage").Call("setItem", tilesetStoreKey, string(data))
	return true
}
