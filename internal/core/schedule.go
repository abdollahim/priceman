package core

import "time"

// NextRun returns the time of the next scheduled collection.
func NextRun(last time.Time, intervalMinutes int) time.Time {
	return last.Add(time.Duration(intervalMinutes) * time.Minute)
}

// RunInfo describes one collection cycle for logs and messages.
type RunInfo struct {
	StartedAt time.Time
	Finished  time.Time
	NextRun   time.Time
}

func (r RunInfo) Duration() time.Duration { return r.Finished.Sub(r.StartedAt) }