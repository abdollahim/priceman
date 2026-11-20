package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pricewatch/internal/core"
	"pricewatch/internal/notify"
)

var version = "dev"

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
	core.Info("service starting version %s, interval=%dm debug=%v log=%v", version, cfg.IntervalMinutes, cfg.Debug, cfg.Log.Enabled)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	lastSent := map[string]time.Time{}
	run := func() {
		start := time.Now()
		items := core.Collect(ctx, cfg)
		finished := time.Now()
		info := core.RunInfo{
			StartedAt: start,
			Finished:  finished,
			NextRun:   core.NextRun(finished, cfg.IntervalMinutes),
		}
		core.Info("cycle done in %v, next run at %s", info.Duration().Round(time.Millisecond), info.NextRun.Format("15:04:05"))
		msg := notify.Format(items) + notify.Footer(info)
		core.Info("collected %d items", len(items))
		core.Info("updated: %s | next: %s",
			info.Finished.Format("15:04:05"),
			info.NextRun.Format("15:04:05"))

		if !cfg.Telegram.Enabled {
			return
		}
		token := cfg.Telegram.Token
		if token == "" {
			token = os.Getenv(cfg.Telegram.TokenEnv)
		}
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
			interval := time.Duration(r.IntervalMinutes) * time.Minute
			if last, ok := lastSent[r.ChatID]; ok && now.Sub(last) < interval {
				core.Info("telegram skip %s: next in %v", r.ChatID, (interval - now.Sub(last)).Round(time.Second))
				continue
			}
			sent, err := notify.Send(token, r.ChatID, msg)
			if err != nil {
				core.Error("telegram to %s: %v", r.ChatID, err)
				continue
			}
			lastSent[r.ChatID] = now
			core.Info("telegram sent: %s", sent)
		}
	}

	run()
	// Checks once a minute whether a chart slot is due.
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				token := cfg.Telegram.Token
				if token == "" {
					token = os.Getenv(cfg.Telegram.TokenEnv)
				}
				if token != "" {
					chartTick(ctx, cfg, token)
				}
			}
		}
	}()
	ticker := time.NewTicker(time.Duration(cfg.IntervalMinutes) * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			core.Info("shutting down")
			return
		case <-ticker.C:
			run()
		}
	}
}