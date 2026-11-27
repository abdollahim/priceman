package main

import (
	"strings"
	"time"
)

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

var weekdayByName = map[string]time.Weekday{
	"sunday": time.Sunday, "monday": time.Monday, "tuesday": time.Tuesday,
	"wednesday": time.Wednesday, "thursday": time.Thursday,
	"friday": time.Friday, "saturday": time.Saturday,
}

// skipToday reports whether today is one of the configured skip days.
// It uses the local time zone the messages are scheduled in.
func skipToday(now time.Time, skipDays []string) bool {
	for _, name := range skipDays {
		if wd, ok := weekdayByName[strings.ToLower(strings.TrimSpace(name))]; ok && now.Weekday() == wd {
			return true
		}
	}
	return false
}

// inActiveHours reports whether now falls inside [start, end) in the given window.
// The window may cross midnight, for example start "22:00" and end "06:00".
func inActiveHours(now time.Time, start, end string) bool {
	s, err1 := time.Parse("15:04", start)
	e, err2 := time.Parse("15:04", end)
	if err1 != nil || err2 != nil {
		return true // invalid config: do not block messages
	}
	cur := now.Hour()*60 + now.Minute()
	from := s.Hour()*60 + s.Minute()
	to := e.Hour()*60 + e.Minute()
	if from <= to {
		return cur >= from && cur < to
	}
	return cur >= from || cur < to // crosses midnight
}