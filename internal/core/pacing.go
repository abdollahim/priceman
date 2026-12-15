package core

import (
	"context"
	"math/rand"
	"time"
)

// Pacing controls the pause between source requests, so one snapshot cycle
// does not send a burst of requests to a site at once.
type Pacing struct {
	MinGap time.Duration
	MaxGap time.Duration
}

// Wait sleeps for a random duration in [MinGap, MaxGap], or returns early if
// the context is cancelled. Zero or inverted bounds mean no pause.
func (p Pacing) Wait(ctx context.Context) error {
	if p.MaxGap <= 0 {
		return ctx.Err()
	}
	min := p.MinGap
	if min < 0 {
		min = 0
	}
	if p.MaxGap < min {
		return ctx.Err()
	}
	gap := min
	if span := p.MaxGap - min; span > 0 {
		gap += time.Duration(rand.Int63n(int64(span)))
	}
	t := time.NewTimer(gap)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}