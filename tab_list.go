package main

import (
	"context"
	"fmt"
	"image/color"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/KamishiroIyamoto/mtproxy-checker-core/core"
)

type listTable struct {
	*widget.Table
	fixedWidth float32
	onCtrlC    func()
}

func (t *listTable) Resize(size fyne.Size) {
	t.Table.Resize(size)
	w := size.Width - t.fixedWidth
	if w < 100 {
		w = 100
	}
	t.SetColumnWidth(2, w)
}

func (t *listTable) FocusGained() {}
func (t *listTable) FocusLost()   {}

func (t *listTable) Tapped(e *fyne.PointEvent) {
	t.Table.Tapped(e)
	if c := fyne.CurrentApp().Driver().CanvasForObject(t); c != nil {
		c.Focus(t)
	}
}

func (t *listTable) TypedShortcut(s fyne.Shortcut) {
	if t.onCtrlC == nil {
		return
	}
	switch sc := s.(type) {
	case *fyne.ShortcutCopy:
		t.onCtrlC()
	case *desktop.CustomShortcut:
		if sc.KeyName == fyne.KeyC &&
			(sc.Modifier == fyne.KeyModifierControl || sc.Modifier == fyne.KeyModifierSuper) {
			t.onCtrlC()
		}
	}
}

type listTab struct {
	w        fyne.Window
	useURL   bool
	isActive func() bool

	urlEntry    *widget.Entry
	fileEntry   *widget.Entry
	lightweight *widget.Check

	checkBtn        *widget.Button
	copyBtn         *widget.Button
	saveBtn         *widget.Button
	copySelectedBtn *widget.Button
	clearBtn        *widget.Button

	spinnerLabel *canvas.Text
	timerLabel   *canvas.Text
	messageLabel *widget.Label
	statusLabel  *widget.Label
	table        *listTable
	statusView   fyne.CanvasObject
	centerStack  *fyne.Container

	cancel       context.CancelFunc
	running      bool
	results      []core.Result
	selectedRows map[int]bool
}

func newListTab(w fyne.Window, isActive func() bool) fyne.CanvasObject {
	t := &listTab{
		w:            w,
		useURL:       true,
		isActive:     isActive,
		selectedRows: map[int]bool{},
	}

	t.lightweight = widget.NewCheck("Lightweight check (faster, less strict)", nil)

	t.spinnerLabel = canvas.NewText("", themedColor{theme.ColorNameForeground})
	t.spinnerLabel.TextSize = 32
	t.spinnerLabel.Alignment = fyne.TextAlignCenter

	t.timerLabel = canvas.NewText("", themedColor{theme.ColorNameForeground})
	t.timerLabel.TextSize = 32
	t.timerLabel.Alignment = fyne.TextAlignCenter

	t.messageLabel = newStatusLabel()

	t.statusView = container.NewCenter(container.NewVBox(
		container.NewHBox(t.spinnerLabel, t.timerLabel),
		t.messageLabel,
	))

	t.statusLabel = widget.NewLabel(" ")
	t.statusLabel.Truncation = fyne.TextTruncateEllipsis

	t.urlEntry = widget.NewEntry()
	t.urlEntry.SetText(core.DefaultListURL)
	urlBox := container.NewVBox(t.urlEntry)

	t.fileEntry = widget.NewEntry()
	t.fileEntry.SetPlaceHolder("Path to a file with proxies (one per line)")
	browseBtn := widget.NewButton("Browse…", func() {
		fd := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
			if err != nil || rc == nil {
				return
			}
			defer func() { _ = rc.Close() }()
			t.fileEntry.SetText(rc.URI().Path())
		}, w)
		fd.SetFilter(storage.NewExtensionFileFilter([]string{".txt"}))
		fd.Show()
	})
	fileBox := container.NewBorder(nil, nil, nil, browseBtn, t.fileEntry)
	fileBox.Hide()

	modeRadio := widget.NewRadioGroup([]string{"URL", "File"}, func(s string) {
		if s == "URL" {
			t.useURL = true
			urlBox.Show()
			fileBox.Hide()
		} else {
			t.useURL = false
			urlBox.Hide()
			fileBox.Show()
		}
	})
	modeRadio.Horizontal = true
	modeRadio.SetSelected("URL")

	t.checkBtn = widget.NewButton("Check", func() {
		if t.running {
			if t.cancel != nil {
				t.cancel()
			}
			return
		}
		t.startCheck()
	})
	t.checkBtn.Importance = widget.HighImportance

	t.copyBtn = widget.NewButton("Copy all", t.copyAll)
	t.copyBtn.Importance = widget.HighImportance
	t.copyBtn.Disable()

	t.saveBtn = widget.NewButton("Save…", t.save)
	t.saveBtn.Disable()

	t.copySelectedBtn = widget.NewButton("Copy selected", t.copySelected)
	t.copySelectedBtn.Disable()

	t.clearBtn = widget.NewButton("Clear", t.clearSelection)
	t.clearBtn.Disable()

	t.table = &listTable{
		Table: widget.NewTable(
			func() (int, int) { return len(t.results) + 1, 3 },
			func() fyne.CanvasObject {
				rect := canvas.NewRectangle(color.Transparent)
				lbl := widget.NewLabel("")
				lbl.Truncation = fyne.TextTruncateEllipsis
				return container.NewStack(rect, lbl)
			},
			t.updateCell,
		),
		fixedWidth: 180,
		onCtrlC: func() {
			if t.isActive != nil && !t.isActive() {
				return
			}
			t.copySelected()
		},
	}
	t.table.SetColumnWidth(0, 50)
	t.table.SetColumnWidth(1, 100)
	t.table.SetColumnWidth(2, 800)

	t.table.OnSelected = func(id widget.TableCellID) {
		if id.Row < 1 || id.Row-1 >= len(t.results) {
			if len(t.selectedRows) > 0 {
				t.selectedRows = map[int]bool{}
				t.table.Refresh()
				t.updateCopyBtn()
			}
			t.table.UnselectAll()
			return
		}
		idx := id.Row - 1
		if t.selectedRows[idx] {
			delete(t.selectedRows, idx)
		} else {
			t.selectedRows[idx] = true
		}
		t.table.Refresh()
		t.updateCopyBtn()
		t.table.UnselectAll()
	}
	t.table.OnUnselected = func(id widget.TableCellID) {}

	t.table.Hide()
	t.centerStack = container.NewStack(t.table, t.statusView)

	var sourceRow fyne.CanvasObject
	if fyne.CurrentDevice().IsMobile() {
		sourceRow = container.NewVBox(
			container.NewHBox(widget.NewLabel("Source:"), modeRadio),
			t.lightweight,
		)
	} else {
		sourceRow = container.NewBorder(
			nil, nil,
			container.NewHBox(widget.NewLabel("Source:"), modeRadio),
			t.lightweight,
			nil,
		)
	}

	var buttonsRow fyne.CanvasObject
	if fyne.CurrentDevice().IsMobile() {
		buttonsRow = container.NewVBox(
			container.NewGridWithColumns(2, t.checkBtn, t.copyBtn),
			container.NewGridWithColumns(3, t.saveBtn, t.copySelectedBtn, t.clearBtn),
		)
	} else {
		buttonsRow = container.NewHBox(
			t.checkBtn, t.copyBtn, t.saveBtn, t.copySelectedBtn, t.clearBtn,
		)
	}

	topItems := []fyne.CanvasObject{
		sourceRow,
		urlBox,
		fileBox,
		buttonsRow,
		widget.NewSeparator(),
	}

	return container.NewBorder(
		container.NewVBox(topItems...),
		t.statusLabel,
		nil, nil,
		t.centerStack,
	)
}

func (t *listTab) setStatus(msg string) {
	if msg == "" {
		msg = " "
	}
	t.statusLabel.SetText(msg)
}

func (t *listTab) updateCell(id widget.TableCellID, obj fyne.CanvasObject) {
	c := obj.(*fyne.Container)
	rect := c.Objects[0].(*canvas.Rectangle)
	lbl := c.Objects[1].(*widget.Label)

	if id.Row == 0 {
		lbl.TextStyle = fyne.TextStyle{Bold: true}
		rect.FillColor = color.Transparent
		switch id.Col {
		case 0:
			lbl.SetText("#")
		case 1:
			lbl.SetText("Latency")
		case 2:
			lbl.SetText("Proxy")
		}
		rect.Refresh()
		lbl.Refresh()
		return
	}
	lbl.TextStyle = fyne.TextStyle{}
	if id.Row-1 >= len(t.results) {
		lbl.SetText("")
		rect.FillColor = color.Transparent
		rect.Refresh()
		lbl.Refresh()
		return
	}

	if t.selectedRows[id.Row-1] {
		rect.FillColor = color.NRGBA{R: 0x21, G: 0x96, B: 0xF3, A: 0xFF}
	} else {
		rect.FillColor = color.Transparent
	}

	r := t.results[id.Row-1]
	switch id.Col {
	case 0:
		lbl.SetText(strconv.Itoa(id.Row))
	case 1:
		lbl.SetText(r.Latency.Round(time.Millisecond).String())
	case 2:
		lbl.SetText(r.Proxy.Raw)
	}
	rect.Refresh()
	lbl.Refresh()
}

func (t *listTab) updateCopyBtn() {
	if len(t.selectedRows) > 0 {
		t.copySelectedBtn.Enable()
		t.clearBtn.Enable()
	} else {
		t.copySelectedBtn.Disable()
		t.clearBtn.Disable()
	}
}

func (t *listTab) clearSelection() {
	if len(t.selectedRows) == 0 {
		return
	}
	t.selectedRows = map[int]bool{}
	t.table.Refresh()
	t.updateCopyBtn()
	t.table.UnselectAll()
}

func (t *listTab) startCheck() {
	useURL := t.useURL
	var url, path string
	if useURL {
		url = t.urlEntry.Text
		if url == "" {
			t.setStatus("Please enter a URL.")
			return
		}
	} else {
		path = t.fileEntry.Text
		if path == "" {
			t.setStatus("Please choose a file.")
			return
		}
	}

	t.running = true
	t.selectedRows = map[int]bool{}
	t.checkBtn.SetText("Stop")
	t.checkBtn.Importance = widget.DangerImportance
	t.checkBtn.Refresh()
	t.copyBtn.Disable()
	t.saveBtn.Disable()
	t.copySelectedBtn.Disable()
	t.clearBtn.Disable()
	t.results = nil
	t.table.Refresh()
	t.table.Hide()
	t.setStatus("")
	t.messageLabel.SetText("")
	t.statusView.Show()

	ctx, cancel := context.WithCancel(context.Background())
	t.cancel = cancel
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
					t.spinnerLabel.Text = ""
					t.spinnerLabel.Refresh()
					t.timerLabel.Text = ""
					t.timerLabel.Refresh()
				})
				return
			case <-ticker.C:
				frame := spinnerFrames[i%len(spinnerFrames)]
				i++
				elapsed := time.Since(start).Round(100 * time.Millisecond)
				fyne.Do(func() {
					t.spinnerLabel.Text = frame
					t.spinnerLabel.Refresh()
					t.timerLabel.Text = "  " + elapsed.String()
					t.timerLabel.Refresh()
				})
			}
		}
	}()

	go func() {
		defer func() {
			close(stopSpinner)
			spinnerWG.Wait()
		}()

		var proxies []core.Proxy
		var source string

		if useURL {
			fyne.Do(func() { t.setStatus("Downloading proxy list…") })
			tmp, err := os.CreateTemp("", "mtproxy-list-*.txt")
			if err != nil {
				t.finishWithError(fmt.Errorf("can't create temp file: %w", err))
				return
			}
			tmpPath := tmp.Name()
			_ = tmp.Close()
			defer func() { _ = os.Remove(tmpPath) }()

			if err := core.DownloadProxyListFrom(ctx, url, tmpPath); err != nil {
				if ctx.Err() != nil {
					t.finishCancelled(time.Since(start))
					return
				}
				t.finishWithError(fmt.Errorf("download failed: %w", err))
				return
			}
			pp, _, err := core.ParseFile(tmpPath)
			if err != nil {
				t.finishWithError(fmt.Errorf("couldn't parse downloaded list: %w", err))
				return
			}
			proxies = pp
			source = url
		} else {
			pp, _, err := core.ParseFile(path)
			if err != nil {
				t.finishWithError(fmt.Errorf("couldn't read %s: %w", path, err))
				return
			}
			proxies = pp
			source = path
		}

		if len(proxies) == 0 {
			fyne.Do(func() {
				t.resetRunning()
				t.table.Hide()
				t.statusView.Hide()
				t.setStatus(fmt.Sprintf("No usable proxies in %s.", source))
			})
			return
		}

		fyne.Do(func() {
			t.setStatus(fmt.Sprintf("Checking %d proxies from %s…", len(proxies), source))
		})

		lw := t.lightweight.Checked
		opts := core.DefaultOptions()
		opts.Lightweight = lw
		resultsCh, st := core.Check(ctx, proxies, opts)

		progressDone := make(chan struct{})
		var progressWG sync.WaitGroup
		progressWG.Add(1)
		go func() {
			defer progressWG.Done()
			ticker := time.NewTicker(200 * time.Millisecond)
			defer ticker.Stop()
			for {
				select {
				case <-progressDone:
					return
				case <-ticker.C:
					tcp := st.TCPDone.Load()
					mt := st.MTDone.Load()
					alive := st.TCPAlive.Load()
					working := st.Working.Load()
					total := st.Total
					fyne.Do(func() {
						t.setStatus(fmt.Sprintf(
							"TCP: %d/%d (open %d) | MTProto: %d/%d | Working: %d",
							tcp, total, alive, mt, alive, working,
						))
					})
				}
			}
		}()

		var collected []core.Result
		for r := range resultsCh {
			collected = append(collected, r)
		}
		close(progressDone)
		progressWG.Wait()

		elapsed := time.Since(start)
		interrupted := ctx.Err() != nil
		sort.Slice(collected, func(i, j int) bool {
			return collected[i].Latency < collected[j].Latency
		})

		fyne.Do(func() {
			t.resetRunning()
			t.results = collected
			t.selectedRows = map[int]bool{}
			t.table.Refresh()

			hasResults := len(collected) > 0
			if hasResults {
				t.table.Show()
				t.statusView.Hide()
				t.copyBtn.Enable()
				t.saveBtn.Enable()
			} else {
				t.table.Hide()
				t.statusView.Show()
				t.copyBtn.Disable()
				t.saveBtn.Disable()
			}

			switch {
			case interrupted && hasResults:
				t.messageLabel.SetText("")
				t.setStatus(msgStoppedList(elapsed, len(collected)))
			case interrupted:
				t.setStatus("")
				t.messageLabel.SetText(msgStoppedList(elapsed, 0))
			case !hasResults:
				t.setStatus("")
				t.messageLabel.SetText(msgNoWorkingProxies(elapsed))
			default:
				t.messageLabel.SetText("")
				t.setStatus(msgFinishedList(elapsed, len(collected), collected[0].Latency))
			}
		})
	}()
}

func (t *listTab) resetRunning() {
	t.running = false
	t.cancel = nil
	t.checkBtn.SetText("Check")
	t.checkBtn.Importance = widget.HighImportance
	t.checkBtn.Refresh()
}

func (t *listTab) finishWithError(err error) {
	fyne.Do(func() {
		t.resetRunning()
		if len(t.results) > 0 {
			t.table.Show()
			t.statusView.Hide()
			t.setStatus(fmt.Sprintf("❌ %v", err))
		} else {
			t.table.Hide()
			t.statusView.Show()
			t.messageLabel.SetText(fmt.Sprintf("❌ %v", err))
			t.setStatus("")
		}
	})
}

func (t *listTab) finishCancelled(elapsed time.Duration) {
	fyne.Do(func() {
		t.resetRunning()
		t.table.Hide()
		t.statusView.Show()
		t.messageLabel.SetText(msgStopped(elapsed))
		t.setStatus("")
	})
}

func (t *listTab) copyAll() {
	if len(t.results) == 0 {
		return
	}
	var sb strings.Builder
	for _, r := range t.results {
		sb.WriteString(r.Proxy.Raw)
		sb.WriteString("\r\n")
	}
	fyne.CurrentApp().Clipboard().SetContent(sb.String())
	t.setStatus(fmt.Sprintf("Copied %d proxies to clipboard.", len(t.results)))
}

func (t *listTab) copySelected() {
	if len(t.selectedRows) == 0 {
		return
	}
	rows := make([]int, 0, len(t.selectedRows))
	for r := range t.selectedRows {
		rows = append(rows, r)
	}
	sort.Ints(rows)

	var sb strings.Builder
	for _, r := range rows {
		if r < 0 || r >= len(t.results) {
			continue
		}
		sb.WriteString(t.results[r].Proxy.Raw)
		sb.WriteString("\r\n")
	}
	fyne.CurrentApp().Clipboard().SetContent(sb.String())
	t.setStatus(fmt.Sprintf("Copied %d proxies to clipboard.", len(rows)))
}

func (t *listTab) save() {
	if len(t.results) == 0 {
		return
	}
	fd := dialog.NewFileSave(func(wc fyne.URIWriteCloser, err error) {
		if err != nil || wc == nil {
			return
		}
		defer func() { _ = wc.Close() }()
		for _, r := range t.results {
			if _, err := wc.Write([]byte(r.Proxy.Raw + "\n")); err != nil {
				t.setStatus(fmt.Sprintf("Save failed: %v", err))
				return
			}
		}
		t.setStatus(fmt.Sprintf("Saved %d proxies to %s", len(t.results), wc.URI().Path()))
	}, t.w)
	fd.SetFileName("working_proxies.txt")
	fd.Show()
}
