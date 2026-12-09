package main

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func buildUI(w fyne.Window) fyne.CanvasObject {
	var tabs *container.AppTabs
	var listItem *container.TabItem

	listContent := newListTab(w, func() bool {
		return tabs != nil && tabs.Selected() == listItem
	})
	listItem = container.NewTabItem("Check list", listContent)
	singleItem := container.NewTabItem("Single proxy", newSingleTab())

	tabs = container.NewAppTabs(listItem, singleItem)
	tabs.SetTabLocation(container.TabLocationTop)
	return tabs
}

type themeMode string

const (
	themeSystem themeMode = "system"
	themeLight  themeMode = "light"
	themeDark   themeMode = "dark"
)

const themePrefKey = "themeMode"

type forcedVariantTheme struct {
	fyne.Theme
	variant fyne.ThemeVariant
}

func (t forcedVariantTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return t.Theme.Color(name, t.variant)
}

func applySavedTheme(a fyne.App) {
	mode := themeMode(a.Preferences().StringWithFallback(themePrefKey, string(themeSystem)))
	applyThemeMode(a, mode)
}

func applyThemeMode(a fyne.App, mode themeMode) {
	switch mode {
	case themeLight:
		a.Settings().SetTheme(forcedVariantTheme{
			Theme:   theme.DefaultTheme(),
			variant: theme.VariantLight,
		})
	case themeDark:
		a.Settings().SetTheme(forcedVariantTheme{
			Theme:   theme.DefaultTheme(),
			variant: theme.VariantDark,
		})
	default:
		mode = themeSystem
		a.Settings().SetTheme(theme.DefaultTheme())
	}
	a.Preferences().SetString(themePrefKey, string(mode))
}

func newStatusLabel() *widget.Label {
	l := widget.NewLabel("")
	l.SizeName = theme.SizeNameHeadingText
	l.TextStyle = fyne.TextStyle{Bold: true}
	l.Wrapping = fyne.TextWrapWord
	l.Alignment = fyne.TextAlignCenter
	return l
}

type themedColor struct {
	name fyne.ThemeColorName
}

func (c themedColor) RGBA() (uint32, uint32, uint32, uint32) {
	return theme.Color(c.name).RGBA()
}

func msgWorking(lightweight bool, latency, total time.Duration) string {
	if lightweight {
		return fmt.Sprintf("✅ Working - handshake %s (total %s)",
			latency.Round(time.Millisecond), total.Round(100*time.Millisecond))
	}
	return fmt.Sprintf("✅ Working - median ping %s (total %s)",
		latency.Round(time.Millisecond), total.Round(100*time.Millisecond))
}

func msgNotWorking(elapsed time.Duration) string {
	return fmt.Sprintf("❌ Not working (took %s)", elapsed.Round(100*time.Millisecond))
}

func msgStopped(elapsed time.Duration) string {
	return fmt.Sprintf("⏹ Stopped after %s", elapsed.Round(100*time.Millisecond))
}

func msgStoppedList(elapsed time.Duration, working int) string {
	return fmt.Sprintf("⏹ Stopped after %s - %d working proxies.",
		elapsed.Round(100*time.Millisecond), working)
}

func msgNoWorkingProxies(elapsed time.Duration) string {
	return fmt.Sprintf("❌ No working proxies (took %s)", elapsed.Round(100*time.Millisecond))
}

func msgFinishedList(elapsed time.Duration, working int, fastest time.Duration) string {
	return fmt.Sprintf("✅ %d working proxies, fastest %s (total %s)",
		working, fastest.Round(time.Millisecond), elapsed.Round(100*time.Millisecond))
}
