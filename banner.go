package main

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

var pendingUpdate *updateInfo

func newUpdateBanner(w fyne.Window) fyne.CanvasObject {
	label := widget.NewLabel("")
	label.Hide()

	downloadBtn := widget.NewButton("Download", func() {
		go downloadUpdate(w)
	})
	downloadBtn.Hide()

	pageBtn := widget.NewButton("Release page", func() {
		openURL(releasesPage)
	})
	pageBtn.Hide()

	var laterBtn *widget.Button
	laterBtn = widget.NewButton("Later", func() {
		label.Hide()
		downloadBtn.Hide()
		pageBtn.Hide()
		laterBtn.Hide()
	})
	laterBtn.Hide()

	bar := container.NewHBox(label, downloadBtn, pageBtn, laterBtn)
	bar.Hide()

	ch := startUpdateCheck(version)
	go func() {
		info := <-ch
		if info == nil {
			return
		}
		pendingUpdate = info
		fyne.Do(func() {
			if info.Asset == nil || info.Method == methodIPA {
				label.SetText(fmt.Sprintf("Version %s is available (you have %s). Open the release page to update.", info.Version, version))
				label.Show()
				pageBtn.Show()
				laterBtn.Show()
			} else {
				label.SetText(fmt.Sprintf("Version %s is available (you have %s).", info.Version, version))
				label.Show()
				downloadBtn.Show()
				pageBtn.Show()
				laterBtn.Show()
			}
			bar.Show()
			bar.Refresh()
		})
	}()

	return bar
}

func downloadUpdate(w fyne.Window) {
	info := pendingUpdate
	if info == nil || info.Asset == nil {
		return
	}

	if info.Method == methodAPK {
		openURL(info.Asset.BrowserDownloadURL)
		return
	}

	switch info.Method {
	case methodAppImage, methodArchive:
		runSelfUpdate(w, info)
	default:
		runDownloadAndInstruct(w, info)
	}
}

func runSelfUpdate(w fyne.Window, info *updateInfo) {
	dl := dialog.NewCustom("Updating", "Hide",
		widget.NewProgressBarInfinite(), w)
	dl.Show()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()

		err := performSelfUpdate(ctx, info)
		fyne.Do(func() {
			dl.Hide()
			if err != nil {
				dialog.ShowError(fmt.Errorf("update failed: %w", err), w)
				return
			}
			dialog.ShowInformation("Updated",
				fmt.Sprintf("Successfully updated to %s. Restart the application to use the new version.", info.Version), w)
		})
	}()
}

func runDownloadAndInstruct(w fyne.Window, info *updateInfo) {
	dl := dialog.NewCustom("Downloading", "Hide",
		widget.NewProgressBarInfinite(), w)
	dl.Show()

	go func() {
		path, err := downloadAsset(info.Asset.BrowserDownloadURL, info.Asset.Name)
		fyne.Do(func() {
			dl.Hide()
			if err != nil {
				dialog.ShowError(fmt.Errorf("download failed: %w", err), w)
				return
			}
			dialog.ShowInformation("Update downloaded", installInstructions(info.Method, path), w)
		})
	}()
}

func openURL(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}
