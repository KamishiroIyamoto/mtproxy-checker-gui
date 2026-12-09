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

	spinnerLabel := canvas.NewText("", themedColor{theme.ColorNameForeground})
	spinnerLabel.TextSize = 32
	spinnerLabel.Alignment = fyne.TextAlignCenter

	timerLabel := canvas.NewText("", themedColor{theme.ColorNameForeground})
	timerLabel.TextSize = 32
	timerLabel.Alignment = fyne.TextAlignCenter

	resultLabel := newStatusLabel()

	spinnerView := container.NewCenter(container.NewHBox(spinnerLabel, timerLabel))
	resultView := container.NewCenter(resultLabel)
	statusStack := container.NewStack(spinnerView, resultView)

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

		lw := lightweight.Checked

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
			opts.Lightweight = lw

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
					resultLabel.SetText(msgStopped(elapsed))
					return
				}
				if !ok {
					resultLabel.SetText(msgNotWorking(elapsed))
					return
				}
				resultLabel.SetText(msgWorking(lw, latency, elapsed))
			})
		}()
	})
	checkBtn.Importance = widget.HighImportance

	top := container.NewVBox(
		widget.NewLabelWithStyle("Single proxy check", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		proxyEntry,
		lightweight,
		container.NewGridWithColumns(1, checkBtn),
		widget.NewSeparator(),
	)

	return container.NewBorder(top, nil, nil, nil, statusStack)
}
