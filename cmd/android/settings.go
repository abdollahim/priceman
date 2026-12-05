package main

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"pricewatch/internal/core"
)

// settingsScreen lists every source and item with a checkbox.
// onBack is called with changed=true when any choice was modified.
func settingsScreen(a fyne.App, base core.Config, onBack func(changed bool)) fyne.CanvasObject {
	p := a.Preferences()
	changed := false
	rows := container.NewVBox()

	var build func()
	build = func() {
		rows.RemoveAll()
		for _, src := range base.Sources {
			srcName := src.Name
			sc := widget.NewCheck(src.Title, nil)
			sc.SetChecked(p.BoolWithFallback(prefSource+srcName, true))
			sc.OnChanged = func(on bool) {
				p.SetBool(prefSource+srcName, on)
				changed = true
			}
			rows.Add(sc)

			for _, it := range src.Items {
				id := it.ID
				ic := widget.NewCheck(it.Label, nil)
				ic.SetChecked(p.BoolWithFallback(prefItem+id, it.Enabled))
				ic.OnChanged = func(on bool) {
					p.SetBool(prefItem+id, on)
					changed = true
				}
				rows.Add(container.NewBorder(nil, nil, widget.NewLabel("    "), nil, ic))
			}
			rows.Add(widget.NewSeparator())
		}
	}
	build()

	back := widget.NewButton("Back", func() { onBack(changed) })
	top := container.NewBorder(nil, nil, back, nil, widget.NewLabelWithStyle("Settings", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}))

	reset := widget.NewButton("Reset to defaults", func() {
		resetSelection(p, base)
		changed = true
		build()
	})
	intervalLabel := widget.NewLabel("Refresh interval on open (minutes)")
	interval := widget.NewSelect([]string{"10", "30", "60"}, func(s string) {
		if n, err := strconv.Atoi(s); err == nil {
			p.SetInt(prefRefresh, n)
		}
	})
	interval.SetSelected(strconv.Itoa(refreshMinutes(p)))
	bottom := container.NewVBox(intervalLabel, interval, reset, widget.NewSeparator(), widget.NewLabel(aboutText()))

	return container.NewBorder(top, bottom, nil, nil, container.NewVScroll(rows))
}

// aboutText is shown at the bottom of settings: version, commit and build time.
func aboutText() string {
	return fmt.Sprintf("Pricewatch %s\nCommit: %s\nBuilt: %s", buildVersion, buildCommit, buildDate)
}