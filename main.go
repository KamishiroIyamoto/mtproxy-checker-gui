package main

import (
	_ "embed"
	_ "image/png"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
)

//go:embed assets/icon-256.png
var iconBytes []byte
var version = "dev"

func main() {
	a := app.NewWithID(appID)
	a.SetIcon(fyne.NewStaticResource("icon-256.png", iconBytes))
	applySavedTheme(a)

	w := a.NewWindow(appName)
	w.Resize(fyne.NewSize(900, 600))
	w.SetMainMenu(buildMainMenu(a, w))
	w.SetContent(container.NewBorder(nil, newUpdateBanner(w), nil, nil, buildUI(w)))
	w.ShowAndRun()
}
