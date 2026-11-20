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

// lastSlot is the last chart slot (YYYY-MM-DD HH:MM) that was processed.
var lastSlot string

// dueSlot returns the scheduled time that is due now and not yet processed, if any.
func dueSlot(now time.Time, times []string) (string, bool) {
	hhmm := now.Format("15:04")
	for _, t := range times {
		if t == hhmm {
			slot := now.Format("2006-01-02") + " " + t
			if slot != lastSlot {
				return slot, true
			}
		}
	}
	return "", false
}

// chartTick is called once per minute by the main loop.
func chartTick(ctx context.Context, cfg core.Config, token string) {
	cs := cfg.ChartSchedule
	if !cs.Enabled || len(cs.Times) == 0 {
		return
	}
	loc := time.Local
	if cs.Timezone != "" {
		if l, err := time.LoadLocation(cs.Timezone); err == nil {
			loc = l
		} else {
			core.Error("chart schedule: bad timezone %q: %v", cs.Timezone, err)
		}
	}
	slot, ok := dueSlot(time.Now().In(loc), cs.Times)
	if !ok {
		return
	}
	core.Info("chart slot %s: sending charts", slot)
	sendCharts(ctx, cfg, token)
	lastSlot = slot
}

// sendCharts fetches every enabled chart and sends one grid per group.
func sendCharts(ctx context.Context, cfg core.Config, token string) {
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

	type due struct {
		id, line string
		panel    notify.Panel
	}
	groups := map[string][]due{}
	groupTitle := map[string]string{}
	var order []string

	for _, c := range cfg.Charts {
		if !c.Enabled {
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
		if c.GroupTitle != "" && groupTitle[g] == "" {
			groupTitle[g] = c.GroupTitle
		}
		groups[g] = append(groups[g], due{
			id:    c.ID,
			line:  fmt.Sprintf("%s: avg %.0f | today %.0f (%+.2f%%)", c.Title, s.Average, s.Today, s.DiffPct),
			panel: notify.Panel{Title: c.Title, Points: s.Points},
		})
	}

	for _, g := range order {
		items := groups[g]
		panels := make([]notify.Panel, len(items))
		ids := make([]string, len(items))
		lines := make([]string, len(items))
		for i, it := range items {
			panels[i] = it.panel
			ids[i] = it.id
			lines[i] = it.line
		}
		title := groupTitle[g]
		if title == "" {
			title = g
		}

		png, err := notify.RenderGrid(title, panels, 600, 300)
		if err != nil {
			core.Error("chart group %s render: %v", g, err)
			continue
		}
		caption := title + "\n" + strings.Join(lines, "\n")

		for _, r := range targets {
			if err := sendPhotoRetry(token, r.ChatID, png, caption, 3); err != nil {
				core.Error("chart group %s to %s: %v", g, r.ChatID, err)
				continue
			}
			core.Info("chart group sent: %s (%s) to %s", g, strings.Join(ids, ","), r.ChatID)
		}
	}
}

// sendPhotoRetry is unchanged from before.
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