package main

import (
	"context"
	"net/http"
	"time"

	"priceman/internal/core"
	"priceman/internal/notify"
)

// fetchAll fetches prices, charts and cars in one cycle and stores the snapshot.
// Sources are fetched one at a time with a random pause between them, so tgju
// and digikalacars never see a burst of requests. If a single source fails,
// its previous data is kept so the snapshot stays complete.
func fetchAll(ctx context.Context, cfg core.Config) {
	prev := getSnapshot()
	client := &http.Client{Timeout: time.Duration(cfg.HTTP.TimeoutSeconds) * time.Second}
	pace := cfg.FetchPacing.Pacing()

	first := true
	waitBetween := func() bool {
		if first {
			first = false
			return ctx.Err() == nil
		}
		return pace.Wait(ctx) == nil
	}

	// 1. Prices, one source at a time.
	start := time.Now()
	var items []core.Item
	for _, src := range cfg.Sources {
		if !waitBetween() {
			return
		}
		single := cfg
		single.Sources = []core.SourceConfig{src}
		items = append(items, core.Collect(ctx, single)...)
	}
	finished := time.Now()
	info := core.RunInfo{
		StartedAt: start,
		Finished:  finished,
		NextRun:   core.NextRun(finished, cfg.IntervalMinutes),
	}
	core.Info("prices: %d items in %v", len(items), info.Duration().Round(time.Millisecond))

	s := Snapshot{
		FetchedAt: finished,
		PriceMsg:  notify.Format(items) + notify.Footer(info),
	}

	// 2. Charts, one at a time.
	prevCharts := map[string]ChartSeries{}
	for _, c := range prev.Charts {
		prevCharts[c.ID] = c
	}
	for _, c := range cfg.Charts {
		if !c.Enabled {
			continue
		}
		if !waitBetween() {
			return
		}
		series, err := core.FetchSeries(ctx, client, cfg.HTTP, c.URL, c.Chart)
		if err != nil {
			core.Error("chart %s: %v", c.ID, err)
			if old, ok := prevCharts[c.ID]; ok {
				s.Charts = append(s.Charts, old)
				core.Info("chart %s: keeping previous data", c.ID)
			}
			continue
		}
		s.Charts = append(s.Charts, ChartSeries{
			ID: c.ID, Group: c.Group, GroupTitle: c.GroupTitle, Title: c.Title, Series: series,
		})
	}
	core.Info("charts: %d fetched", len(s.Charts))

	// 3. Cars.
	if cfg.Cars.Enabled && cfg.Cars.URL != "" {
		if !waitBetween() {
			return
		}
		cars, err := core.FetchCars(ctx, client, cfg.HTTP, cfg.Cars.URL, cfg.Cars.Limit)
		if err != nil {
			core.Error("cars: %v", err)
			if prev.CarsOK {
				s.Cars, s.CarsOK = prev.Cars, true
				core.Info("cars: keeping previous data")
			}
		} else {
			s.Cars, s.CarsOK = cars, true
			core.Info("cars: %d fetched", len(cars))
		}
	}

	setSnapshot(s)
	core.Info("snapshot ready at %s, next fetch at %s",
		s.FetchedAt.Format("15:04:05"), info.NextRun.Format("15:04:05"))
}