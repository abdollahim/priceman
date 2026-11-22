package main

import (
	"pricewatch/internal/core"
	"pricewatch/internal/notify"
)

// sendCarsSnapshot formats the stored car list and sends it to one chat.
func sendCarsSnapshot(token, chatID string, s Snapshot) {
	msg := notify.FormatCars(s.Cars, s.FetchedAt)
	sent, err := notify.Send(token, chatID, msg)
	if err != nil {
		core.Error("cars to %s: %v", chatID, err)
		return
	}
	core.Info("cars sent: %d items to %s (%s)", len(s.Cars), chatID, sent)
}