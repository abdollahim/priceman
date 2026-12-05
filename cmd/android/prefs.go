package main

import (
	"fyne.io/fyne/v2"

	"pricewatch/internal/core"
)

// Preference keys. Only keys built from IDs in defaultConfig() are ever read,
// so unknown or edited keys in the app's preferences have no effect (allow-list).
const (
	prefSource = "src."
	prefItem   = "item."
)

// selectedConfig returns the base config with the user's choices applied.
// Disabled sources and items are removed, so Collect only fetches what is selected.
func selectedConfig(p fyne.Preferences, base core.Config) core.Config {
	out := base
	out.Sources = nil
	for _, src := range base.Sources {
		if !p.BoolWithFallback(prefSource+src.Name, true) {
			continue
		}
		s := src
		s.Items = nil
		for _, it := range src.Items {
			it.Enabled = p.BoolWithFallback(prefItem+it.ID, it.Enabled)
			if it.Enabled {
				s.Items = append(s.Items, it)
			}
		}
		if len(s.Items) > 0 {
			out.Sources = append(out.Sources, s)
		}
	}
	return out
}

// resetSelection removes every stored choice, so defaults from code apply again.
func resetSelection(p fyne.Preferences, base core.Config) {
	for _, src := range base.Sources {
		p.RemoveValue(prefSource + src.Name)
		for _, it := range src.Items {
			p.RemoveValue(prefItem + it.ID)
			p.RemoveValue(prefRefresh)
		}
	}
}