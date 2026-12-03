package main

import (
	"context"
	"flag"
	"fmt"
	"image/color"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"pricewatch/internal/core"
)

// groupColor is the accent color per group, used for the section background.
var groupColor = map[string]color.Color{
	"currency": color.NRGBA{R: 0x2F, G: 0x6F, B: 0xED, A: 0xFF},
	"gold":     color.NRGBA{R: 0xC9, G: 0xA2, B: 0x27, A: 0xFF},
	"coin":     color.NRGBA{R: 0xB8, G: 0x86, B: 0x0B, A: 0xFF},
	"crypto":   color.NRGBA{R: 0x7B, G: 0x5C, B: 0xD6, A: 0xFF},
}

// lastValues remembers the previous value per item, for change notifications.
var lastValues = map[string]float64{}

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.BoolVar(showVersion, "v", false, "print version and exit (short)")
	flag.Parse()
	if *showVersion {
		fmt.Printf("pricewatch %s (commit %s, built %s)\n", version, commit, date)
		return
	}

	cfg, err := core.LoadConfig("config.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	core.SetDebug(cfg.Debug)
	logFile, err := core.SetupLogging(cfg.Log)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer logFile.Close()
	core.Info("desktop starting version %s, interval=%dm", version, cfg.IntervalMinutes)

	titles := map[string]string{}
	for _, s := range cfg.Sources {
		titles[s.Name] = s.Title
	}

	a := app.NewWithID("com.pricewatch.desktop")
	w := a.NewWindow("Pricewatch " + version + " (" + commit + ", " + date + ")")
	w.Resize(fyne.NewSize(960, 720))

	status := widget.NewLabel("Loading...")
	cards := container.NewVBox()
	scroll := container.NewVScroll(container.NewPadded(cards))

	var busy atomic.Bool
	var refreshBtn *widget.Button

	refresh := func() {
		if !busy.CompareAndSwap(false, true) {
			return
		}
		fyne.Do(func() {
			refreshBtn.Disable()
			refreshBtn.SetText("Updating...")
			status.SetText("Fetching data...")
		})
		defer func() {
			fyne.Do(func() {
				refreshBtn.SetText("Refresh")
				refreshBtn.Enable()
			})
			busy.Store(false)
		}()

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()

		start := time.Now()
		items := core.Collect(ctx, cfg)
		notifyChanges(a, cfg, items)
		finished := time.Now()
		info := core.RunInfo{
			StartedAt: start,
			Finished:  finished,
			NextRun:   core.NextRun(finished, cfg.IntervalMinutes),
		}
		core.Info("cycle done in %v, next run at %s",
			info.Duration().Round(time.Millisecond), info.NextRun.Format("15:04:05"))

		fyne.Do(func() {
			render(cards, items, titles)
			status.SetText(fmt.Sprintf("Updated: %s | Next: %s",
				info.Finished.Format("15:04:05"),
				info.NextRun.Format("15:04:05")))
		})
	}

	refreshBtn = widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), func() {
		go refresh()
	})

	top := container.NewBorder(nil, nil, refreshBtn, nil, status)
	w.SetContent(container.NewBorder(top, nil, nil, nil, scroll))

	// Closing the window hides it; the app keeps running in the tray.
	w.SetCloseIntercept(func() {
		w.Hide()
	})

	if desk, ok := a.(desktop.App); ok {
		menu := fyne.NewMenu("Pricewatch",
			fyne.NewMenuItem("Show", func() {
				w.Show()
				w.RequestFocus()
			}),
			fyne.NewMenuItem("Refresh", func() { go refresh() }),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Quit", func() { a.Quit() }),
		)
		desk.SetSystemTrayMenu(menu)
		desk.SetSystemTrayIcon(resourceIconPng)
	}

	go func() {
		refresh()
		t := time.NewTicker(time.Duration(cfg.IntervalMinutes) * time.Minute)
		defer t.Stop()
		for range t.C {
			refresh()
		}
	}()

	w.ShowAndRun()
}

// render rebuilds all sections from raw items. Runs on the UI thread.
func render(cards *fyne.Container, items []core.Item, titles map[string]string) {
	cards.RemoveAll()

	var order []string
	groups := map[string][]core.Item{}
	for _, it := range items {
		if _, ok := groups[it.Group]; !ok {
			order = append(order, it.Group)
		}
		groups[it.Group] = append(groups[it.Group], it)
	}

	for _, g := range order {
		list := groups[g]
		title := titles[g]
		if title == "" {
			title = g
		}
		c, ok := groupColor[g]
		if !ok {
			c = color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 0xFF}
		}
		if list[0].Kind == "crypto" {
			cards.Add(cryptoSection(title, list, c))
		} else {
			cards.Add(rangeSection(title, list, c))
		}
	}
	cards.Refresh()
}

// notifyChanges sends one short Windows notification with the items whose
// value changed. Only plain ASCII and a single line, so it renders reliably.
func notifyChanges(a fyne.App, cfg core.Config, items []core.Item) {
	if !cfg.Notifications.DesktopOnChange {
		return
	}
	var parts []string
	for _, it := range items {
		if it.Err != nil {
			continue
		}
		v := it.Live
		if it.Kind == "crypto" {
			v = it.USD
		}
		prev, seen := lastValues[it.ID]
		lastValues[it.ID] = v
		if !seen || prev == v {
			continue
		}
		dir := "up"
		if v < prev {
			dir = "down"
		}
		parts = append(parts, fmt.Sprintf("%s %s %s", strings.ToUpper(it.ID), valueText(it, v), dir))
	}
	if len(parts) == 0 {
		return
	}

	const maxShown = 4
	msg := strings.Join(parts[:min(len(parts), maxShown)], " | ")
	if len(parts) > maxShown {
		msg += fmt.Sprintf(" | +%d more", len(parts)-maxShown)
	}
	msg += ". Open Pricewatch for details."

	a.SendNotification(fyne.NewNotification("Price update", msg))
}

// valueText formats a value for the notification.
func valueText(it core.Item, v float64) string {
	if it.Kind == "crypto" {
		return fmtUSD(v)
	}
	return fmtNum(v, 0)
}

// rangeSection: Name | Live | Low | High | Time, five equal columns.
func rangeSection(title string, items []core.Item, c color.Color) fyne.CanvasObject {
	rows := []fyne.CanvasObject{
		tableHeader("Name", "Live", "Low", "High", "Time"),
		widget.NewSeparator(),
	}
	for _, it := range items {
		rows = append(rows, rangeRow(it))
	}
	return sectionCard(title, rows)
}

// cryptoSection: two coins per line, each as Name | USD | Rial.
func cryptoSection(title string, items []core.Item, c color.Color) fyne.CanvasObject {
	rows := []fyne.CanvasObject{
		container.NewGridWithColumns(2, tableHeader("Name", "USD", "Rial"), tableHeader("Name", "USD", "Rial")),
		widget.NewSeparator(),
	}
	for i := 0; i < len(items); i += 2 {
		left := cryptoCell(items[i])
		var right fyne.CanvasObject = widget.NewLabel("")
		if i+1 < len(items) {
			right = cryptoCell(items[i+1])
		}
		rows = append(rows, container.NewGridWithColumns(2, left, right))
	}
	return sectionCard(title, rows)
}

func sectionCard(title string, rows []fyne.CanvasObject) fyne.CanvasObject {
	t := widget.NewLabelWithStyle(title, fyne.TextAlignTrailing, fyne.TextStyle{Bold: true})
	head := container.NewHBox(layout.NewSpacer(), t)
	content := container.NewVBox(append([]fyne.CanvasObject{head}, rows...)...)
	return widget.NewCard("", "", container.NewPadded(content))
}

func tableHeader(cols ...string) fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, len(cols))
	for i, c := range cols {
		objs[i] = widget.NewLabelWithStyle(c, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	}
	return container.NewGridWithColumns(len(cols), objs...)
}

func rangeRow(it core.Item) fyne.CanvasObject {
	if it.Err != nil {
		return container.NewBorder(nil, nil, nameCell(it), nil,
			widget.NewLabel("Error: "+shortErr(it.Err)))
	}
	return container.NewGridWithColumns(5,
		nameCell(it),
		widget.NewLabel(fmtNum(it.Live, 0)),
		widget.NewLabel(fmtNum(it.Low, 0)),
		widget.NewLabel(fmtNum(it.High, 0)),
		widget.NewLabel(latinDigits(it.Time)),
	)
}

func cryptoCell(it core.Item) fyne.CanvasObject {
	if it.Err != nil {
		return container.NewBorder(nil, nil, nameCell(it), nil,
			widget.NewLabel(shortErr(it.Err)))
	}
	return container.NewGridWithColumns(3,
		nameCell(it),
		widget.NewLabel(fmtUSD(it.USD)),
		widget.NewLabel(fmtNum(it.Rial, 0)),
	)
}

// nameCell shows the item's icon (see icons.go) and its label.
func nameCell(it core.Item) fyne.CanvasObject {
	return container.NewHBox(
		iconFor(it),
		widget.NewLabelWithStyle(it.Label, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
	)
}

func shortErr(err error) string {
	s := err.Error()
	if len(s) > 80 {
		s = s[:80] + "..."
	}
	return s
}

// latinDigits converts Persian and Arabic-Indic digits to ASCII.
func latinDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= '۰' && r <= '۹':
			b.WriteRune('0' + (r - '۰'))
		case r >= '٠' && r <= '٩':
			b.WriteRune('0' + (r - '٠'))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// fmtUSD shows two decimals for prices of 1 or more, and up to eight
// decimals for smaller prices, so 0.07 stays 0.07.
func fmtUSD(f float64) string {
	if f >= 1 {
		return fmtNum(f, 2)
	}
	s := strconv.FormatFloat(f, 'f', 8, 64)
	return strings.TrimRight(strings.TrimRight(s, "0"), ".")
}

// fmtNum adds thousands separators and trims trailing zeros.
func fmtNum(f float64, prec int) string {
	s := fmt.Sprintf("%.*f", prec, f)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	intPart, frac := s, ""
	if i := strings.Index(s, "."); i >= 0 {
		intPart, frac = s[:i], s[i:]
	}
	neg := strings.HasPrefix(intPart, "-")
	if neg {
		intPart = intPart[1:]
	}
	var b strings.Builder
	for i := 0; i < len(intPart); i++ {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(intPart[i])
	}
	out := b.String() + frac
	if neg {
		out = "-" + out
	}
	return out
}