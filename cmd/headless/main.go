package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"pricewatch/internal/core"
	"pricewatch/internal/notify"

	_ "time/tzdata"
)

var version = "dev"

// latestMsg is the most recent formatted price message. The fetch loop writes it,
// the send loop reads it.
var (
	dataMu    sync.RWMutex
	latestMsg string
)

func resolveToken(cfg core.Config) string {
	if cfg.Telegram.Token != "" {
		return cfg.Telegram.Token
	}
	return os.Getenv(cfg.Telegram.TokenEnv)
}

func main() {
	cfg, err := core.LoadConfig("config.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	core.SetDebug(cfg.Debug)

	logFile, err := core.SetupLogging(cfg.Log)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer logFile.Close()
	core.Info("service starting version %s, fetch every %dm debug=%v log=%v",
		version, cfg.IntervalMinutes, cfg.Debug, cfg.Log.Enabled)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Fetch: collect from tgju on the configured cadence and keep the latest message.
	refreshData := func() {
		start := time.Now()
		items := core.Collect(ctx, cfg)
		finished := time.Now()
		info := core.RunInfo{
			StartedAt: start,
			Finished:  finished,
			NextRun:   core.NextRun(finished, cfg.IntervalMinutes),
		}
		core.Info("cycle done in %v, collected %d items, next fetch at %s",
			info.Duration().Round(time.Millisecond), len(items), info.NextRun.Format("15:04:05"))

		msg := notify.Format(items) + notify.Footer(info)
		dataMu.Lock()
		latestMsg = msg
		dataMu.Unlock()
	}

	// Send: once a minute, send the latest message to recipients whose slot is due.
	lastSent := map[string]string{} // only used from the send loop
	sendDue := func() {
		dataMu.RLock()
		msg := latestMsg
		dataMu.RUnlock()
		if msg == "" || !cfg.Telegram.Enabled {
			return
		}
		token := resolveToken(cfg)
		if token == "" {
			core.Error("no telegram token configured")
			return
		}
		if len(cfg.Telegram.Recipients) == 0 {
			core.Error("telegram: no recipients configured")
			return
		}

		now := time.Now()
		for _, r := range cfg.Telegram.Recipients {
			key, due := alignedDue(now, r.IntervalMinutes, lastSent[r.ChatID])
			if !due {
				continue
			}
			sent, err := notify.Send(token, r.ChatID, msg)
			if err != nil {
				core.Error("telegram to %s: %v", r.ChatID, err)
				continue
			}
			lastSent[r.ChatID] = key
			core.Info("telegram sent: %s", sent)
		}
	}

	// First fetch right away so a message is ready for the next slot.
	refreshData()

	// Fetch loop on the configured interval.
	go func() {
		t := time.NewTicker(time.Duration(cfg.IntervalMinutes) * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				refreshData()
			}
		}
	}()

	// Chart loop: checks once a minute whether a chart slot is due.
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if token := resolveToken(cfg); token != "" {
					chartTick(ctx, cfg, token)
				}
			}
		}
	}()

	// Car list: checks once a minute whether a car slot is due.
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if token := resolveToken(cfg); token != "" {
					carTick(ctx, cfg, token)
				}
			}
		}
	}()

	// Send loop on the minute. It runs here, so lastSent stays single-goroutine.
	minute := time.NewTicker(time.Minute)
	defer minute.Stop()
	for {
		select {
		case <-ctx.Done():
			core.Info("shutting down")
			return
		case <-minute.C:
			sendDue()
		}
	}
}