package main

import (
	"context"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	_ "time/tzdata"

	"pricewatch/internal/core"
	"pricewatch/internal/notify"
)

var version = "dev"

func main() {
	a := app.NewWithID("com.pricewatch.android")
	w := a.NewWindow("Pricewatch")
	cfg := defaultConfig()

	status := widget.NewLabel("Ready")
	list := container.NewVBox()
	scroll := container.NewVScroll(list)

	refresh := func() {
		status.SetText("Fetching...")
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			items := core.Collect(ctx, cfg)
			fyne.Do(func() {
				list.RemoveAll()
				for _, it := range items {
					if it.Err != nil {
						continue
					}
					list.Add(widget.NewLabel(fmt.Sprintf("%s  %s", it.Label, notify.FmtNum(it.Live, 0))))
				}
				list.Refresh()
				status.SetText("Updated " + time.Now().Format("15:04:05"))
			})
		}()
	}

	btn := widget.NewButton("Refresh", refresh)
	w.SetContent(container.NewBorder(container.NewHBox(btn, status), nil, nil, nil, scroll))
	w.ShowAndRun()
}