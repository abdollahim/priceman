package main

import (
	"fmt"
	"strings"
	"time"

	"priceman/internal/core"
	"priceman/internal/notify"
)

// sendPhotoRetry retries a photo upload with a growing pause between attempts.
func sendPhotoRetry(base, token string, r core.Recipient, png []byte, caption string, attempts int) error {
	var err error
	for i := 1; i <= attempts; i++ {
		err = notify.SendPhoto(base, token, r.ChatID, png, caption)
		if err == nil {
			return nil
		}
		core.Info("chart send to %s attempt %d/%d failed: %v", who(r), i, attempts, err)
		if i < attempts {
			time.Sleep(time.Duration(i*5) * time.Second)
		}
	}
	return err
}

// sendChartGroups renders the stored charts, one grid image per group, and sends them to one chat.
func sendChartGroups(base, token string, r core.Recipient, charts []ChartSeries) {
	var order []string
	groups := map[string][]ChartSeries{}
	for _, c := range charts {
		g := c.Group
		if g == "" {
			g = c.ID
		}
		if _, ok := groups[g]; !ok {
			order = append(order, g)
		}
		groups[g] = append(groups[g], c)
	}

	for _, g := range order {
		items := groups[g]
		title := items[0].GroupTitle
		if title == "" {
			title = g
		}
		panels := make([]notify.Panel, 0, len(items))
		lines := make([]string, 0, len(items))
		for _, it := range items {
			panels = append(panels, notify.Panel{Title: it.Title, Points: it.Series.Points})
			lines = append(lines, fmt.Sprintf("%s: avg %s | today %s (%s)",
				it.Title, notify.FmtNum(it.Series.Average, 0),
				notify.FmtNum(it.Series.Today, 0), notify.Percent(it.Series.DiffPct)))
		}

		png, err := notify.RenderGrid(title, panels, 600, 300)
		if err != nil {
			core.Error("chart group %s render: %v", g, err)
			continue
		}
		caption := title + "\n" + strings.Join(lines, "\n")
		if err := sendPhotoRetry(base, token, r, png, caption, 3); err != nil {
			core.Error("chart group %s to %s: %v", g, who(r), err)
			continue
		}
		core.Info("chart group sent: %s to %s", g, who(r))
	}
}