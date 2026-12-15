package main

import (
	"time"

	"priceman/internal/core"
	"priceman/internal/notify"
)

// Last handled slot per recipient, per message kind. Only the send loop touches these.
var (
	lastPriceSlot = map[string]string{}
	lastChartSlot = map[string]string{}
	lastCarSlot   = map[string]string{}
)

// sendDue runs once a minute. It sends the stored snapshot to every recipient whose slot is due.
func sendDue(cfg core.Config, token string) {
	if !cfg.Telegram.Enabled || token == "" {
		return
	}
	base := apiBase(cfg)
	s := getSnapshot()
	if s.FetchedAt.IsZero() {
		return
	}
	now := time.Now()
	if skipToday(now.In(locationOr(cfg.ChartSchedule.Timezone)), cfg.SkipDays) {
		return
	}
	if cfg.ActiveHours.Enabled {
		ah := locationOr(cfg.ActiveHours.Timezone)
		if !inActiveHours(now.In(ah), cfg.ActiveHours.Start, cfg.ActiveHours.End) {
			return
		}
	}
	chartLoc := locationOr(cfg.ChartSchedule.Timezone)
	carLoc := locationOr(cfg.Cars.Timezone)

	for _, r := range cfg.Telegram.Recipients {
		// Prices: clock-aligned per recipient interval.
		if key, due := alignedDue(now, r.IntervalMinutes, lastPriceSlot[r.ChatID]); due {
			if sent, err := notify.Send(base, token, r.ChatID, s.PriceMsg); err != nil {
				core.Error("price to %s: %v", who(r), err)
			} else {
				lastPriceSlot[r.ChatID] = key
				core.Info("price sent to %s: %s", who(r), sent)
			}
		}

		// Charts: fixed times from chart_schedule.
		if r.Charts && cfg.ChartSchedule.Enabled {
			if key, due := timeSlotDue(now.In(chartLoc), cfg.ChartSchedule.Times, lastChartSlot[r.ChatID]); due {
				core.Info("chart slot %s to %s", key, who(r))
				sendChartGroups(base, token, r, s.Charts)
				lastChartSlot[r.ChatID] = key
			}
		}

		// Cars: fixed times from cars.times.
		if r.Cars && cfg.Cars.Enabled && s.CarsOK {
			if key, due := timeSlotDue(now.In(carLoc), cfg.Cars.Times, lastCarSlot[r.ChatID]); due {
				core.Info("car slot %s to %s", key, who(r))
				sendCarsSnapshot(base, token, r, s)
				lastCarSlot[r.ChatID] = key
			}
		}
	}
}

// who returns "name (chat_id)" for logs, or just the chat ID if no name is set.
func who(r core.Recipient) string {
	if r.Name == "" {
		return r.ChatID
	}
	return r.Name + " (" + r.ChatID + ")"
}