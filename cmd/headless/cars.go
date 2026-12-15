package main

import (
	"priceman/internal/core"
	"priceman/internal/notify"
	"time"
)

const carsPerMessage = 10

// sendCarsSnapshot splits the stored car list into messages of carsPerMessage items
// and sends them in order. Numbering continues across messages.
func sendCarsSnapshot(base, token string, r core.Recipient, s Snapshot) {
	total := len(s.Cars)
	for start := 0; start < total; start += carsPerMessage {
		end := start + carsPerMessage
		if end > total {
			end = total
		}
		chunk := s.Cars[start:end]
		msg := notify.FormatCars(chunk, s.FetchedAt, start+1, start == 0)

		sent, err := sendTextRetry(base, token, r.ChatID, msg, 3)
		if err != nil {
			core.Error("cars part %d-%d to %s: %v", start+1, end, who(r), err)
			continue
		}
		core.Info("cars sent: %d-%d of %d to %s (%s)", start+1, end, total, who(r), sent)
	}
}

// sendTextRetry retries a Telegram text send with a growing pause.
func sendTextRetry(base, token, chatID, msg string, attempts int) (string, error) {
	var lastErr error
	for i := 1; i <= attempts; i++ {
		sent, err := notify.Send(base, token, chatID, msg)
		if err == nil {
			return sent, nil
		}
		lastErr = err
		core.Info("text send to %s attempt %d/%d failed: %v", chatID, i, attempts, err)
		if i < attempts {
			time.Sleep(time.Duration(i*5) * time.Second)
		}
	}
	return "", lastErr
}