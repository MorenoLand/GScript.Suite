package app

import gioapp "gioui.org/app"

// syncTitle names the window, or the browser tab, after the active document.
func (a *App) syncTitle() {
	a.syncDocTitles()
	title := "GSuite"
	if a.active >= 0 && a.active < len(a.docs) && a.docs[a.active].Title != "" {
		title = a.docs[a.active].Title
	}
	if title != a.shownTitle && a.win != nil {
		a.win.Option(gioapp.Title(title))
	}
	a.shownTitle = title
}
