package ui

import (
	"context"
	"d2grail/internal/config"
	"d2grail/internal/grail"
	"d2grail/internal/tracker"
	"d2grail/internal/watch"
	"encoding/json"
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"strings"
	"time"
)

func NewWindow(a fyne.App, c config.Config, loadErr error) fyne.Window {
	w := a.NewWindow("D2 Grail · LoD 1.14d + PlugY")
	w.Resize(fyne.NewSize(920, 680))
	folder := widget.NewEntry()
	folder.SetText(c.SaveDir)
	mode := widget.NewSelect([]string{"hc", "sc"}, nil)
	mode.SetSelected(c.Mode)
	scope := widget.NewSelect([]string{"shared", "all"}, nil)
	scope.SetSelected(c.Scope)
	tracking := widget.NewSelect([]string{"ever-found", "owned"}, nil)
	tracking.SetSelected(c.Tracking)
	status := widget.NewLabel("Choose your save directory, then scan or watch.")
	status.Wrapping = fyne.TextWrapWord
	if loadErr != nil {
		status.SetText("Config error: " + loadErr.Error())
	}
	summary := widget.NewLabel("No successful scan yet")
	totalItems := widget.NewLabel("Total items (uniques + sets): not scanned")
	bar := widget.NewProgressBar()
	cat, _ := grail.Load("lod-1.14d")
	found := map[string]bool{}
	visible := cat.Entries
	query := widget.NewEntry()
	query.SetPlaceHolder("Search catalog")
	category := widget.NewSelect([]string{"all", "unique", "set", "runeword"}, nil)
	category.SetSelected("all")
	list := widget.NewList(func() int { return len(visible) }, func() fyne.CanvasObject { return widget.NewLabel("") }, func(i widget.ListItemID, o fyne.CanvasObject) {
		e := visible[i]
		mark := "[ ]"
		if found[e.ID] {
			mark = "[x]"
		}
		o.(*widget.Label).SetText(fmt.Sprintf("%s  %s  ·  %s", mark, e.Name, e.Category))
	})
	filter := func() {
		visible = nil
		for _, e := range cat.Entries {
			if (category.Selected == "all" || category.Selected == e.Category) && strings.Contains(strings.ToLower(e.Name), strings.ToLower(query.Text)) {
				visible = append(visible, e)
			}
		}
		list.Refresh()
	}
	query.OnChanged = func(string) { filter() }
	category.OnChanged = func(string) { filter() }
	var cancel context.CancelFunc
	var scanButton, watchButton, stopButton *widget.Button
	setBusy := func(b bool) {
		if b {
			folder.Disable()
			mode.Disable()
			scope.Disable()
			tracking.Disable()
			scanButton.Disable()
			watchButton.Disable()
			stopButton.Enable()
		} else {
			folder.Enable()
			mode.Enable()
			scope.Enable()
			tracking.Enable()
			scanButton.Enable()
			watchButton.Enable()
			stopButton.Disable()
		}
	}
	render := func(r tracker.Result, e error) {
		if e != nil {
			status.SetText("Scan failed — previous progress retained: " + e.Error())
			return
		}
		found = r.Found
		total := r.Progress["total_items"]
		parts := []string{}
		for _, k := range []string{"unique", "set", "runeword"} {
			p := r.Progress[k]
			parts = append(parts, fmt.Sprintf("%s %d/%d", k, p.Found, p.Total))
		}
		summary.SetText(strings.Join(parts, "   ·   "))
		totalItems.SetText(fmt.Sprintf("Total items (uniques + sets): %d/%d", total.Found, total.Total))
		if total.Total > 0 {
			bar.SetValue(float64(total.Found) / float64(total.Total))
		} else {
			bar.SetValue(0)
		}
		status.SetText(fmt.Sprintf("%d pages, %d top-level items · updated %s", r.Pages, len(r.Items), time.Now().Format("15:04:05")))
		filter()
	}
	start := func(watching bool) {
		cfg := c
		cfg.SaveDir = folder.Text
		cfg.Mode = mode.Selected
		cfg.Scope = scope.Selected
		cfg.Tracking = tracking.Selected
		if e := cfg.Validate(); e != nil {
			status.SetText(e.Error())
			return
		}
		if saved, e := json.Marshal(cfg); e == nil {
			a.Preferences().SetString("settings", string(saved))
		}
		ctx, stop := context.WithCancel(context.Background())
		cancel = stop
		setBusy(true)
		status.SetText("Reading save files…")
		go func() {
			scan := func() error { r, e := tracker.Scan(cfg); fyne.Do(func() { render(r, e) }); return e }
			if watching {
				e := watch.Run(ctx, cfg, scan)
				if e != nil {
					fyne.Do(func() { status.SetText(e.Error()) })
				}
			} else {
				scan()
			}
			fyne.Do(func() { setBusy(false) })
		}()
	}
	scanButton = widget.NewButton("Scan", func() { start(false) })
	watchButton = widget.NewButton("Watch saves", func() { start(true) })
	stopButton = widget.NewButton("Stop", func() {
		if cancel != nil {
			cancel()
		}
	})
	stopButton.Disable()
	w.SetOnClosed(func() {
		if cancel != nil {
			cancel()
		}
	})
	settings := widget.NewForm(widget.NewFormItem("Save directory", folder), widget.NewFormItem("Hardcore / Softcore", mode), widget.NewFormItem("Scope (all saves coming later)", scope), widget.NewFormItem("Tracking", tracking))
	top := container.NewVBox(widget.NewLabelWithStyle("HOLY GRAIL", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), settings, container.NewHBox(scanButton, watchButton, stopButton), status, summary, totalItems, bar, container.NewBorder(nil, nil, category, nil, query))
	w.SetContent(container.NewBorder(top, widget.NewLabel("Read-only saves · Tracking uniques, sets and runewords · History starts with your first scan"), nil, nil, list))
	return w
}
