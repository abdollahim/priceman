package main

import "time"

// alignedDue reports whether a recipient with the given interval is due now.
// Sends happen when the minutes since local midnight are a multiple of the interval.
// lastKey stores the last slot already sent, so a slot fires only once.
func alignedDue(now time.Time, intervalMin int, lastKey string) (string, bool) {
	if intervalMin <= 0 {
		return "", false
	}
	minutes := now.Hour()*60 + now.Minute()
	if minutes%intervalMin != 0 {
		return "", false
	}
	key := now.Format("2006-01-02 15:04")
	if key == lastKey {
		return "", false
	}
	return key, true
}