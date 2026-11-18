package main

import (
	"context"
	"fmt"
	"net/http"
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

		png, err := notify.RenderChart(s.Points, 900, 450)
		if err != nil {
			core.Error("chart %s render: %v", c.ID, err)
			continue
		}
		caption := fmt.Sprintf("%s | avg %.0f | today %.0f (%+.2f%%)",
			c.Title, s.Average, s.Today, s.DiffPct)

		sentAny := false
		for _, r := range targets {
			if err := sendPhotoRetry(token, r.ChatID, png, caption, 3); err != nil {
				core.Error("chart %s to %s: %v", c.ID, r.ChatID, err)
				continue
			}
			sentAny = true
			core.Info("chart sent: %s to %s", c.ID, r.ChatID)
		}
		if sentAny {
			chartSent[c.ID] = now
		}
	}
}