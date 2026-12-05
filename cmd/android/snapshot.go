package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"

	"fyne.io/fyne/v2"

	"pricewatch/internal/core"
)

const (
	prefSnapshot = "snapshot.v1"   // JSON: timestamp and numbers only
	prefRefresh  = "refresh.minutes" // allowed values in allowedRefresh
	minManualGap = 3 * time.Minute
)

var allowedRefresh = []int{10, 30, 60}

var errUnavailable = errors.New("unavailable")

type storedItem struct {
	ID    string  `json:"id"`
	Group string  `json:"group"`
	Live  float64 `json:"live,omitempty"`
	USD   float64 `json:"usd,omitempty"`
	Rial  float64 `json:"rial,omitempty"`
	Err   bool    `json:"err,omitempty"`
}

type storedSnapshot struct {
	At    int64        `json:"at"`
	Items []storedItem `json:"items"`
}

// refreshMinutes returns the stored interval, or 10 if the stored value is not allowed.
func refreshMinutes(p fyne.Preferences) int {
	n := p.IntWithFallback(prefRefresh, 10)
	for _, ok := range allowedRefresh {
		if n == ok {
			return n
		}
	}
	return 10
}

func saveSnapshot(p fyne.Preferences, at time.Time, items []core.Item) {
	s := storedSnapshot{At: at.Unix()}
	for _, it := range items {
		s.Items = append(s.Items, storedItem{
			ID: it.ID, Group: it.Group,
			Live: it.Live, USD: it.USD, Rial: it.Rial,
			Err: it.Err != nil,
		})
	}
	b, err := json.Marshal(s)
	if err != nil {
		return
	}
	p.SetString(prefSnapshot, string(b))
}

// loadSnapshot returns the stored snapshot if it is well formed. Labels and kinds
// come from defaultConfig(), so the stored data can only fill known items.
func loadSnapshot(p fyne.Preferences, base core.Config) (time.Time, []core.Item, bool) {
	raw := p.StringWithFallback(prefSnapshot, "")
	if raw == "" {
		return time.Time{}, nil, false
	}
	var s storedSnapshot
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return time.Time{}, nil, false
	}
	at := time.Unix(s.At, 0)
	if s.At <= 0 || at.After(time.Now().Add(time.Minute)) {
		return time.Time{}, nil, false // bad or future timestamp: treat as no snapshot
	}

	known := map[string]core.Item{}
	for _, src := range base.Sources {
		for _, ci := range src.Items {
			known[src.Name+"|"+ci.ID] = core.Item{
				ID: ci.ID, Group: src.Name, Label: ci.Label, Kind: src.Kind,
			}
		}
	}

	valid := func(f float64) bool {
		return f >= 0 && !math.IsNaN(f) && !math.IsInf(f, 0)
	}

	var items []core.Item
	for _, si := range s.Items {
		it, ok := known[si.Group+"|"+si.ID]
		if !ok {
			continue // unknown entry: ignored
		}
		if si.Err || !valid(si.Live) || !valid(si.USD) || !valid(si.Rial) {
			it.Err = errUnavailable
		} else {
			it.Live, it.USD, it.Rial = si.Live, si.USD, si.Rial
		}
		items = append(items, it)
	}
	if len(items) == 0 {
		return time.Time{}, nil, false
	}
	return at, items, true
}

// agoText describes how long ago a time was, in short form.
func agoText(at time.Time) string {
	d := time.Since(at)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return strconv.Itoa(int(d.Minutes())) + " min ago"
	default:
		return strconv.Itoa(int(d.Hours())) + " h ago"
	}
}

// mmss formats a duration as m:ss for the Refresh countdown.
func mmss(d time.Duration) string {
	s := int(d.Round(time.Second).Seconds())
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}