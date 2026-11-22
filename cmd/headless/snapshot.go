package main

import (
	"sync"
	"time"

	"pricewatch/internal/core"
)

// ChartSeries is one fetched chart, ready to render.
type ChartSeries struct {
	ID         string
	Group      string
	GroupTitle string
	Title      string
	Series     core.Series
}

// Snapshot is the latest result of one full fetch cycle (prices, charts, cars).
type Snapshot struct {
	FetchedAt time.Time
	PriceMsg  string
	Charts    []ChartSeries
	Cars      []core.Car
	CarsOK    bool
}

var (
	snapMu sync.RWMutex
	snap   Snapshot
)

func setSnapshot(s Snapshot) {
	snapMu.Lock()
	snap = s
	snapMu.Unlock()
}

func getSnapshot() Snapshot {
	snapMu.RLock()
	defer snapMu.RUnlock()
	return snap
}