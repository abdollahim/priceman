package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "time/tzdata"

	"pricewatch/internal/core"
	"pricewatch/internal/notify"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func resolveToken(cfg core.Config) string {
	if cfg.Telegram.Token != "" {
		return cfg.Telegram.Token
	}
	return os.Getenv(cfg.Telegram.TokenEnv)
}

func apiBase(cfg core.Config) string {
	return notify.BaseURL(cfg.Telegram.Provider, cfg.Telegram.APIBase)
}

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.BoolVar(showVersion, "v", false, "print version and exit (short)")
	flag.Parse()
	if *showVersion {
		fmt.Printf("pricewatch %s (commit %s, built %s)\n", version, commit, date)
		return
	}
	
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

	// First full fetch so a snapshot exists before any send slot.
	fetchAll(ctx, cfg)

	// Fetch loop: prices, charts and cars together, on interval_minutes.
	go func() {
		t := time.NewTicker(time.Duration(cfg.IntervalMinutes) * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				fetchAll(ctx, cfg)
			}
		}
	}()

	// Send loop: once a minute, send the stored snapshot to recipients whose slot is due.
	minute := time.NewTicker(time.Minute)
	defer minute.Stop()
	for {
		select {
		case <-ctx.Done():
			core.Info("shutting down")
			return
		case <-minute.C:
			sendDue(cfg, resolveToken(cfg))
		}
	}
}