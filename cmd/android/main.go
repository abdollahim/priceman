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

	var refresh func()
	refresh = func() {
		cfg := selectedConfig(p, base)
		status.SetText("Fetching...")
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			items := core.Collect(ctx, cfg)
			fyne.Do(func() {
				render(list, cfg, items)
				status.SetText("Updated " + time.Now().Format("15:04:05"))
			})
		}()
	}

	var mainView fyne.CanvasObject
	btn := widget.NewButton("Refresh", refresh)
	settingsBtn := widget.NewButton("Settings", func() {
		w.SetContent(settingsScreen(a, base, func(changed bool) {
			w.SetContent(mainView)
			if changed {
				refresh()
			}
		}))
	})

	top := container.NewBorder(nil, nil, container.NewHBox(btn, settingsBtn), nil, status)
	mainView = container.NewBorder(top, nil, nil, nil, scroll)
	w.SetContent(mainView)
	w.ShowAndRun()
}

// render rebuilds the list: one section per source, in config order.
// Items with errors are shown as unavailable instead of being hidden.
func render(list *fyne.Container, cfg core.Config, items []core.Item) {
	byGroup := map[string][]core.Item{}
	for _, it := range items {
		byGroup[it.Group] = append(byGroup[it.Group], it)
	}

	list.RemoveAll()
	for _, src := range cfg.Sources {
		rows := byGroup[src.Name]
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