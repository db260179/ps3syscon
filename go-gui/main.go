// Command ps3syscon-gui is a Fyne desktop GUI for PS3 syscon serial
// consoles, ported from the Python Tk GUI (python-gui/v3).
//
// Build (X11):
//
//	go build -tags x11 -o ps3syscon-gui .
//
// The x11 tag selects the X11 GLFW backend; drop it on systems that
// have the wayland development packages installed.
package main

import (
	"strconv"
	"strings"

	fyneapp "fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

func main() {
	fyneApp := fyneapp.NewWithID("db260179.ps3syscon")
	applyTheme(fyneApp, loadSettings().Theme)

	a := newApp(fyneApp.NewWindow("PS3 Syscon"))
	a.win.Resize(parseGeometry(a.settings.Geometry))
	a.win.SetOnClosed(func() {
		a.saveSettings()
		if a.sc != nil {
			a.sc.Close()
		}
	})
	a.refresh()
	a.updateState()
	a.win.ShowAndRun()
}

// parseGeometry reads a "WxH" size saved by a previous run, defaulting
// to the Python GUI's 1120x660.
func parseGeometry(s string) fyne.Size {
	parts := strings.Split(strings.TrimSpace(s), "x")
	if len(parts) != 2 {
		return fyne.NewSize(1120, 660)
	}
	w, err1 := strconv.Atoi(parts[0])
	h, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || w < 400 || h < 300 {
		return fyne.NewSize(1120, 660)
	}
	return fyne.NewSize(float32(w), float32(h))
}

// applyTheme sets the app theme from a persisted preference ("dark" or "light").
// SetTheme triggers Fyne's settings-change listeners, which re-render the UI.
func applyTheme(a fyne.App, pref string) {
	if pref == "light" {
		a.Settings().SetTheme(theme.LightTheme())
	} else {
		a.Settings().SetTheme(theme.DarkTheme())
	}
}
