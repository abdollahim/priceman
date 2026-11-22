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

// locationOr returns the named time zone, or local time if the name is empty or invalid.
func locationOr(name string) *time.Location {
	if name == "" {
		return time.Local
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.Local
	}
	return loc
}

// timeSlotDue reports whether now matches one of the HH:MM times and that slot
// has not been handled yet (last holds the last handled slot key).
func timeSlotDue(now time.Time, times []string, last string) (string, bool) {
	hhmm := now.Format("15:04")
	for _, t := range times {
		if t == hhmm {
			slot := now.Format("2006-01-02") + " " + t
			if slot != last {
				return slot, true
			}
		}
	}
	return "", false
}