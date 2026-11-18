package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"pricewatch/internal/core"
	"pricewatch/internal/notify"
)

// chartSent remembers when each chart was last delivered, so each one follows its own interval.
var chartSent = map[string]time.Time{}

// sendPhotoRetry retries a photo upload with a growing pause between attempts.
func sendPhotoRetry(token, chatID string, png []byte, caption string, attempts int) error {
	var err error
	for i := 1; i <= attempts; i++ {
		err = notify.SendPhoto(token, chatID, png, caption)
		if err == nil {
			return nil
		}
		core.Info("chart send to %s attempt %d/%d failed: %v", chatID, i, attempts, err)
		if i < attempts {
			time.Sleep(time.Duration(i*5) * time.Second)
		}
	}
	return err
}

func runCharts(ctx context.Context, cfg core.Config, token string) {
	var targets []core.Recipient
	for _, r := range cfg.Telegram.Recipients {
		if r.Charts {
			targets = append(targets, r)
		}
	}
	if len(targets) == 0 {
		return
	}

	client := &http.Client{Timeout: time.Duration(cfg.HTTP.TimeoutSeconds) * time.Second}
	now := time.Now()

	// group -> charts that are due and fetched successfully
	type due struct {
		id, caption string
		panel       notify.Panel
	}
	groups := map[string][]due{}
	var order []string

	for _, c := range cfg.Charts {
		if !c.Enabled {
			continue
		}
		interval := time.Duration(c.IntervalHours) * time.Hour
		if last, ok := chartSent[c.ID]; ok && now.Sub(last) < interval {
			continue
		}
		s, err := core.FetchSeries(ctx, client, cfg.HTTP, c.URL, c.Chart)
		if err != nil {
			core.Error("chart %s: %v", c.ID, err)
			continue
		}
		g := c.Group
		if g == "" {
			g = c.ID
		}
		if _, ok := groups[g]; !ok {
			order = append(order, g)
		}
		groups[g] = append(groups[g], due{
			id: c.ID,
			caption: fmt.Sprintf("avg %.0f | today %.0f (%+.2f%%)", s.Average, s.Today, s.DiffPct),
			panel:   notify.Panel{Title: c.Title, Points: s.Points},
		})
	}

	for _, g := range order {
		items := groups[g]
		panels := make([]notify.Panel, len(items))
		var parts []string
		for i, it := range items {
			panels[i] = it.panel
			parts = append(parts, it.id)
		}
		png, err := notify.RenderGrid(panels, 600, 300)
		if err != nil {
			core.Error("chart group %s render: %v", g, err)
			continue
		}
		caption := ""
		for _, it := range items {
			caption += it.panel.Title + ": " + it.caption + "\n"
		}

		sentAny := false
		for _, r := range targets {
			if err := sendPhotoRetry(token, r.ChatID, png, caption, 3); err != nil {
				core.Error("chart group %s to %s: %v", g, r.ChatID, err)
				continue
			}
			sentAny = true
			core.Info("chart group sent: %s (%s) to %s", g, strings.Join(parts, ","), r.ChatID)
		}
		if sentAny {
			for _, it := range items {
				chartSent[it.id] = now
			}
		}
	}
}