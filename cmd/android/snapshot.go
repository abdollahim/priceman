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
	prefSnapshot = "snapshot.v1"     // JSON: timestamp and numbers only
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
	Stale bool    `json:"stale,omitempty"` // last good value, kept because the latest fetch failed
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

func readStored(p fyne.Preferences) storedSnapshot {
	var s storedSnapshot
	raw := p.StringWithFallback(prefSnapshot, "")
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &s)
	}
	return s
}

// buildSnapshot merges a fresh fetch with the previous snapshot. If an item fails
// this time, its last good value is kept and marked stale, so a failed source
// never erases known prices.
func buildSnapshot(p fyne.Preferences, fresh []core.Item, now time.Time) storedSnapshot {
	old := map[string]storedItem{}
	for _, si := range readStored(p).Items {
		if !si.Err {
			old[si.Group+"|"+si.ID] = si
		}
	}

	out := storedSnapshot{At: now.Unix()}
	for _, it := range fresh {
		k := it.Group + "|" + it.ID
		if it.Err == nil {
			out.Items = append(out.Items, storedItem{
				ID: it.ID, Group: it.Group, Live: it.Live, USD: it.USD, Rial: it.Rial,
			})
			continue
		}
		if o, ok := old[k]; ok {
			o.Stale = true
			out.Items = append(out.Items, o)
		} else {
			out.Items = append(out.Items, storedItem{ID: it.ID, Group: it.Group, Err: true})
		}
	}
	return out
}

func saveSnapshot(p fyne.Preferences, s storedSnapshot) {
	b, err := json.Marshal(s)
	if err != nil {
		return
	}
	p.SetString(prefSnapshot, string(b))
}

// loadSnapshot returns the stored snapshot if it is well formed. Labels and kinds
// come from defaultConfig(), so stored data can only fill known items.
// The stale map marks items whose value is kept from an earlier fetch.
func loadSnapshot(p fyne.Preferences, base core.Config) (time.Time, []core.Item, map[string]bool, bool) {
	s := readStored(p)
	at := time.Unix(s.At, 0)
	if s.At <= 0 || len(s.Items) == 0 || at.After(time.Now().Add(time.Minute)) {
		return time.Time{}, nil, nil, false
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
	stale := map[string]bool{}
	for _, si := range s.Items {
		k := si.Group + "|" + si.ID
		it, ok := known[k]
		if !ok {
			continue // unknown entry: ignored
		}
		if si.Err || !valid(si.Live) || !valid(si.USD) || !valid(si.Rial) {
			it.Err = errUnavailable
		} else {
			it.Live, it.USD, it.Rial = si.Live, si.USD, si.Rial
		}
		if si.Stale {
			stale[k] = true
		}
		items = append(items, it)
	}
	if len(items) == 0 {
		return time.Time{}, nil, nil, false
	}
	return at, items, stale, true
}

// failedSources lists the titles of sources where at least one item failed.
func failedSources(cfg core.Config, items []core.Item) []string {
	failed := map[string]bool{}
	for _, it := range items {
		if it.Err != nil {
			failed[it.Group] = true
		}
	}
	var out []string
	for _, src := range cfg.Sources {
		if failed[src.Name] {
			out = append(out, src.Title)
		}
	}
	return out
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