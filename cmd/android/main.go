package main

import (
	"context"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	_ "time/tzdata"

	"pricewatch/internal/core"
	"pricewatch/internal/notify"
)

func main() {
	a := app.NewWithID("com.pricewatch.android")
	w := a.NewWindow("Pricewatch")
	w.Resize(fyne.NewSize(400, 760))
	base := defaultConfig()
	p := a.Preferences()

	status := widget.NewLabel("Ready")
	list := container.NewVBox()
	scroll := container.NewVScroll(list)

	// All of these are read and written only on the UI thread (inside fyne.Do).
	var (
		lastFetch time.Time
		fetching  bool
	)

	var refresh func(force bool)
	btn := widget.NewButton("Refresh", func() { refresh(false) })

	// updateUI sets the status line and the Refresh button state.
	updateUI := func() {
		if fetching {
			status.SetText("Fetching...")
			btn.SetText("Updating...")
			btn.Disable()
			return
		}
		if lastFetch.IsZero() {
			status.SetText("Not updated yet")
		} else {
			status.SetText("Updated " + lastFetch.Format("15:04:05") + " (" + agoText(lastFetch) + ")")
		}
		if !lastFetch.IsZero() {
			if wait := minManualGap - time.Since(lastFetch); wait > 0 {
				btn.SetText("Refresh (" + mmss(wait) + ")")
				btn.Disable()
				return
			}
		}
		btn.SetText("Refresh")
		btn.Enable()
	}

	// refresh fetches the selected items. A manual refresh (force=false) is refused
	// within minManualGap of the last fetch; forced refreshes skip that check.
	refresh = func(force bool) {
		if fetching {
			return
		}
		if !force && !lastFetch.IsZero() && time.Since(lastFetch) < minManualGap {
			return
		}
		cfg := selectedConfig(p, base)
		fetching = true
		updateUI()
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			items := core.Collect(ctx, cfg)
			fyne.Do(func() {
				fetching = false
				lastFetch = time.Now()
				saveSnapshot(p, lastFetch, items)
				render(list, cfg, items)
				updateUI()
			})
		}()
	}

	// Startup: show the stored snapshot straight away. Fetch only if there is no
	// snapshot, or it is older than the chosen refresh interval.
	if at, items, ok := loadSnapshot(p, base); ok {
		lastFetch = at
		render(list, selectedConfig(p, base), items)
		if time.Since(at) >= time.Duration(refreshMinutes(p))*time.Minute {
			refresh(true)
		}
	} else {
		refresh(true)
	}
	updateUI()

	// Keep the age text and the countdown current.
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for range t.C {
			fyne.Do(updateUI)
		}
	}()

	var mainView fyne.CanvasObject
	settingsBtn := widget.NewButton("Settings", func() {
		w.SetContent(settingsScreen(a, base, func(changed bool) {
			w.SetContent(mainView)
			if changed {
				refresh(true) // a selection change is a single fetch, not a manual refresh
			}
		}))
	})

	top := container.NewBorder(nil, nil, container.NewHBox(btn, settingsBtn), nil, status)
	mainView = container.NewBorder(top, nil, nil, nil, scroll)
	w.SetContent(mainView)
	w.ShowAndRun()
}

// render rebuilds the list in config order, showing only the items that are
// selected in cfg. Items with errors are shown as unavailable.
func render(list *fyne.Container, cfg core.Config, items []core.Item) {
	byID := map[string]core.Item{}
	for _, it := range items {
		byID[it.Group+"|"+it.ID] = it
	}

	list.RemoveAll()
	for _, src := range cfg.Sources {
		var rows []core.Item
		for _, ci := range src.Items {
			if it, ok := byID[src.Name+"|"+ci.ID]; ok {
				rows = append(rows, it)
			}
		}
		if len(rows) == 0 {
			continue
		}
		list.Add(widget.NewLabelWithStyle(src.Title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
		for _, it := range rows {
			list.Add(itemRow(it))
		}
		list.Add(widget.NewSeparator())
	}
	list.Refresh()
}

// itemRow: name on the left, value on the right. The value wraps instead of
// running off the screen, so nothing needs horizontal scrolling.
func itemRow(it core.Item) fyne.CanvasObject {
	name := widget.NewLabel(it.Label)
	name.Wrapping = fyne.TextWrapWord

	var text string
	style := fyne.TextStyle{}
	if it.Err != nil {
		text, style.Italic = "unavailable", true
	} else if it.Kind == "crypto" {
		text = fmtUSD(it.USD) + " / " + notify.FmtNum(it.Rial, 0) + " rial"
	} else {
		text = notify.FmtNum(it.Live, 0)
	}
	value := widget.NewLabelWithStyle(text, fyne.TextAlignTrailing, style)
	value.Wrapping = fyne.TextWrapWord

	return container.NewBorder(nil, nil, nil, nil, container.NewGridWithColumns(2, name, value))
}

// fmtUSD shows two decimals for prices of 1 or more, and up to eight decimals below that.
func fmtUSD(f float64) string {
	if f >= 1 {
		return notify.FmtNum(f, 2)
	}
	s := strconv.FormatFloat(f, 'f', 8, 64)
	return strings.TrimRight(strings.TrimRight(s, "0"), ".")
}