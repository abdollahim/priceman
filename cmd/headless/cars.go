package main

import (
	"context"
	"net/http"
	"time"

	"pricewatch/internal/core"
	"pricewatch/internal/notify"
)

// lastCarSlot is the last car slot handled, so each slot runs once.
var lastCarSlot string

// carTick is called once a minute. It sends the car list at the configured times.
func carTick(ctx context.Context, cfg core.Config, token string) {
	cc := cfg.Cars
	if !cc.Enabled || len(cc.Times) == 0 || cc.URL == "" {
		return
	}
	now := time.Now().In(locationOr(cc.Timezone))
	slot, ok := timeSlotDue(now, cc.Times, lastCarSlot)
	if !ok {
		return
	}
	lastCarSlot = slot
	core.Info("car slot %s: sending car prices", slot)
	sendCars(ctx, cfg, token)
}

func sendCars(ctx context.Context, cfg core.Config, token string) {
	var targets []core.Recipient
	for _, r := range cfg.Telegram.Recipients {
		if r.Cars {
			targets = append(targets, r)
		}
	}
	if len(targets) == 0 {
		return
	}

	client := &http.Client{Timeout: time.Duration(cfg.HTTP.TimeoutSeconds) * time.Second}
	cars, err := core.FetchCars(ctx, client, cfg.HTTP, cfg.Cars.URL, cfg.Cars.Limit)
	if err != nil {
		core.Error("cars: %v", err)
		return
	}

	msg := notify.FormatCars(cars, time.Now())
	for _, r := range targets {
		sent, err := notify.Send(token, r.ChatID, msg)
		if err != nil {
			core.Error("cars to %s: %v", r.ChatID, err)
			continue
		}
		core.Info("cars sent: %d items to %s (%s)", len(cars), r.ChatID, sent)
	}
}