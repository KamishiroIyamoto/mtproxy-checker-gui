package main

import (
	"fmt"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func buildMainMenu(a fyne.App, w fyne.Window) *fyne.MainMenu {
	sysItem := fyne.NewMenuItem("System", nil)
	lightItem := fyne.NewMenuItem("Light", nil)
	darkItem := fyne.NewMenuItem("Dark", nil)

	updateChecks := func() {
		mode := themeMode(a.Preferences().StringWithFallback(themePrefKey, string(themeSystem)))
		sysItem.Checked = mode == themeSystem
		lightItem.Checked = mode == themeLight
		darkItem.Checked = mode == themeDark
	}
	updateChecks()

	sysItem.Action = func() { applyThemeMode(a, themeSystem); updateChecks() }
	lightItem.Action = func() { applyThemeMode(a, themeLight); updateChecks() }
	darkItem.Action = func() { applyThemeMode(a, themeDark); updateChecks() }

	viewMenu := fyne.NewMenu("View", sysItem, lightItem, darkItem)

	aboutItem := fyne.NewMenuItem("About MTProxy Checker", func() { showAbout(w) })
	aboutMenu := fyne.NewMenu("About", aboutItem)

	return fyne.NewMainMenu(viewMenu, aboutMenu)
}

func showAbout(w fyne.Window) {
	title := widget.NewLabelWithStyle("MTProxy Checker", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	title.SizeName = theme.SizeNameHeadingText

	verLabel := widget.NewLabel(fmt.Sprintf("Version %s", version))
	verLabel.Alignment = fyne.TextAlignCenter

	desc := widget.NewLabel("A Go application that checks which MTProto proxies in a list actually work.")
	desc.Wrapping = fyne.TextWrapWord
	desc.Alignment = fyne.TextAlignCenter

	var linkWidget fyne.CanvasObject
	if u, err := url.Parse("https://github.com/KamishiroIyamoto/mtproxy-checker-gui"); err == nil {
		linkWidget = container.NewCenter(widget.NewHyperlink("GitHub Repository", u))
	} else {
		linkWidget = container.NewCenter(widget.NewLabel("https://github.com/KamishiroIyamoto/mtproxy-checker-gui"))
	}

	content := container.NewVBox(
		title,
		verLabel,
		widget.NewSeparator(),
		desc,
		linkWidget,
	)

	d := dialog.NewCustom("About", "Close", content, w)
	d.Resize(fyne.NewSize(420, 220))
	d.Show()
}
