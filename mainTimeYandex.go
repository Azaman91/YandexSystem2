package main

import (
	"time"
)

func GetTimeMultiplier(t time.Time) float64 {
	hours := t.Hour()
	isWeekend := t.Weekday() == time.Sunday || t.Weekday() == time.Saturday

	switch {
	case hours >= 0 && hours < 5:
		return 1.5
	case hours >= 7 && hours < 10 && !isWeekend:
		return 1.3
	case isWeekend:
		return 1.2
	default:
		return 1.0
	}
}
