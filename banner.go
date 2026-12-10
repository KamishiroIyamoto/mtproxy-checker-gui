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
var pendingUpgrade upgradeCmd

type updateBanner struct {
	bar         *fyne.Container
	label       *widget.Label
	downloadBtn *widget.Button
	upgradeBtn  *widget.Button
	copyBtn     *widget.Button
	pageBtn     *widget.Button
	laterBtn    *widget.Button
}

func newUpdateBanner(w fyne.Window) fyne.CanvasObject {
	b := &updateBanner{}

	b.label = widget.NewLabel("")
	b.label.Hide()

	b.downloadBtn = widget.NewButton("Download", func() {
		go b.downloadUpdate(w)
	})
	b.downloadBtn.Hide()

	b.upgradeBtn = widget.NewButton("Upgrade", func() {
		b.runUpgrade(w)
	})
	b.upgradeBtn.Hide()

	b.copyBtn = widget.NewButton("Copy", func() {
		b.copyUpgradeCommand(w)
	})
	b.copyBtn.Hide()

	b.pageBtn = widget.NewButton("Release page", func() {
		openURL(releasesPage)
	})
	b.pageBtn.Hide()

	b.laterBtn = widget.NewButton("Later", func() {
		b.hide()
	})
	b.laterBtn.Hide()

	b.bar = container.NewHBox(b.label, b.downloadBtn, b.upgradeBtn, b.copyBtn, b.pageBtn, b.laterBtn)
	b.bar.Hide()

	ch := startUpdateCheck(version)
	go func() {
		info := <-ch
		if info == nil {
			return
		}
		pendingUpdate = info
		fyne.Do(func() {
			if info.Asset == nil || info.Method == methodIPA {
				b.label.SetText(fmt.Sprintf("Version %s is available (you have %s). Open the release page to update.", info.Version, version))
				b.label.Show()
				b.pageBtn.Show()
			} else {
				b.label.SetText(fmt.Sprintf("Version %s is available (you have %s).", info.Version, version))
				b.label.Show()
				b.downloadBtn.Show()
				b.pageBtn.Show()
			}
			b.laterBtn.Show()
			b.bar.Show()
			b.bar.Refresh()
		})
	}()

	return b.bar
}

func (b *updateBanner) hide() {
	b.label.Hide()
	b.downloadBtn.Hide()
	b.upgradeBtn.Hide()
	b.copyBtn.Hide()
	b.pageBtn.Hide()
	b.laterBtn.Hide()
	b.bar.Hide()
}

func (b *updateBanner) downloadUpdate(w fyne.Window) {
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
		b.runDownloadAndInstruct(w, info)
	}
}

func (b *updateBanner) runUpgrade(w fyne.Window) {
	if pendingUpgrade.Run == "" {
		dialog.ShowInformation("Upgrade",
			"No automatic upgrade command is available for this installation method.", w)
		return
	}
	if err := runUpgradeCommand(pendingUpgrade.Run, pendingUpgrade.Elevated); err != nil {
		dialog.ShowError(fmt.Errorf("could not start upgrade: %w", err), w)
		return
	}
	dialog.ShowInformation("Upgrade",
		"The upgrade was started in the background. You may be asked for your password.", w)
}

func (b *updateBanner) copyUpgradeCommand(w fyne.Window) {
	if pendingUpgrade.Copy == "" {
		return
	}
	fyne.CurrentApp().Clipboard().SetContent(pendingUpgrade.Copy)
	dialog.ShowInformation("Copied", "The upgrade command was copied to the clipboard.", w)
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

func (b *updateBanner) runDownloadAndInstruct(w fyne.Window, info *updateInfo) {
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
			pendingUpgrade = upgradeCommand(info.Method, path)
			b.label.SetText(fmt.Sprintf("Version %s downloaded to %s", info.Version, path))
			b.downloadBtn.Hide()
			if pendingUpgrade.Run != "" {
				b.upgradeBtn.Show()
			}
			if pendingUpgrade.Copy != "" {
				b.copyBtn.Show()
			}
			b.bar.Refresh()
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
