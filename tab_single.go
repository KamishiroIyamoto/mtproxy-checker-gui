package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/KamishiroIyamoto/mtproxy-checker-core/core"
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func newSingleTab() fyne.CanvasObject {
	proxyEntry := widget.NewEntry()
	proxyEntry.SetPlaceHolder("https://t.me/proxy?server=…  |  tg://proxy?…  |  mtproxy://…")

	lightweight := widget.NewCheck("Lightweight check (faster, less strict)", nil)

	spinnerLabel := canvas.NewText("", theme.Color(theme.ColorNameForeground))
	spinnerLabel.TextSize = 28
	spinnerLabel.Alignment = fyne.TextAlignCenter

	timerLabel := canvas.NewText("", theme.Color(theme.ColorNameForeground))
	timerLabel.TextSize = 28
	timerLabel.Alignment = fyne.TextAlignCenter

	resultLabel := widget.NewLabel("")
	resultLabel.SizeName = theme.SizeNameHeadingText
	resultLabel.TextStyle = fyne.TextStyle{Bold: true}
	resultLabel.Wrapping = fyne.TextWrapWord
	resultLabel.Alignment = fyne.TextAlignCenter

	var checkBtn *widget.Button
	var cancel context.CancelFunc
	var running bool

	checkBtn = widget.NewButton("Check", func() {
		if running {
			if cancel != nil {
				cancel()
			}
			return
		}

		raw := proxyEntry.Text
		if raw == "" {
			resultLabel.SetText("Please enter a proxy URL.")
			return
		}
		p, err := core.Parse(raw)
		if err != nil {
			resultLabel.SetText(fmt.Sprintf("Invalid URL: %v", err))
			return
		}

		ctx, cancelFn := context.WithCancel(context.Background())
		cancel = cancelFn
		running = true

		checkBtn.SetText("Stop")
		checkBtn.Importance = widget.DangerImportance
		checkBtn.Refresh()
		resultLabel.SetText("")

		start := time.Now()
		stopSpinner := make(chan struct{})
		var spinnerWG sync.WaitGroup
		spinnerWG.Add(1)
		go func() {
			defer spinnerWG.Done()
			ticker := time.NewTicker(100 * time.Millisecond)
			defer ticker.Stop()
			i := 0
			for {
				select {
				case <-stopSpinner:
					fyne.Do(func() {
						spinnerLabel.Text = ""
						spinnerLabel.Refresh()
						timerLabel.Text = ""
						timerLabel.Refresh()
					})
					return
				case <-ticker.C:
					frame := spinnerFrames[i%len(spinnerFrames)]
					i++
					elapsed := time.Since(start).Round(100 * time.Millisecond)
					fyne.Do(func() {
						spinnerLabel.Text = frame
						spinnerLabel.Refresh()
						timerLabel.Text = "  " + elapsed.String()
						timerLabel.Refresh()
					})
				}
			}
		}()

		go func() {
			opts := core.DefaultOptions()
			opts.Lightweight = lightweight.Checked

			latency, ok := core.CheckOne(ctx, p, opts)
			elapsed := time.Since(start)
			wasCancelled := ctx.Err() != nil

			close(stopSpinner)
			spinnerWG.Wait()

			running = false
			cancel = nil

			fyne.Do(func() {
				checkBtn.SetText("Check")
				checkBtn.Importance = widget.HighImportance
				checkBtn.Refresh()

				if wasCancelled {
					resultLabel.SetText(fmt.Sprintf("⏹ Stopped after %s",
						elapsed.Round(100*time.Millisecond)))
					return
				}
				if !ok {
					resultLabel.SetText(fmt.Sprintf("❌ Not working (took %s)",
						elapsed.Round(100*time.Millisecond)))
					return
				}
				if lightweight.Checked {
					resultLabel.SetText(fmt.Sprintf("✅ Working - handshake %s (total %s)",
						latency.Round(time.Millisecond), elapsed.Round(100*time.Millisecond)))
				} else {
					resultLabel.SetText(fmt.Sprintf("✅ Working - median ping %s (total %s)",
						latency.Round(time.Millisecond), elapsed.Round(100*time.Millisecond)))
				}
			})
		}()
	})
	checkBtn.Importance = widget.HighImportance

	return container.NewVBox(
		widget.NewLabelWithStyle("Single proxy check", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		proxyEntry,
		lightweight,
		container.NewGridWithColumns(1, checkBtn),
		container.NewCenter(container.NewHBox(spinnerLabel, timerLabel)),
		resultLabel,
	)
}
