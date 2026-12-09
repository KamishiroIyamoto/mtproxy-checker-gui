package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

func buildUI(w fyne.Window) fyne.CanvasObject {
	var tabs *container.AppTabs
	var autoItem, fileItem *container.TabItem

	autoContent := newListTab(w, true, func() bool {
		return tabs != nil && tabs.Selected() == autoItem
	})
	fileContent := newListTab(w, false, func() bool {
		return tabs != nil && tabs.Selected() == fileItem
	})

	autoItem = container.NewTabItem("Auto list", autoContent)
	fileItem = container.NewTabItem("List from file", fileContent)
	singleItem := container.NewTabItem("Single proxy", newSingleTab())

	tabs = container.NewAppTabs(autoItem, fileItem, singleItem)
	tabs.SetTabLocation(container.TabLocationTop)
	return tabs
}
