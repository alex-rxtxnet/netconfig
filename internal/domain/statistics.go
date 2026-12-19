package domain

import (
	"fmt"
	"time"
)

type StatisticsWindow struct {
	From     time.Time
	To       time.Time
	Location *time.Location
	Days     []string
}

type DailyRunStatistics struct {
	Day       string `json:"day"`
	Success   int    `json:"success"`
	Unchanged int    `json:"unchanged"`
	Partial   int    `json:"partial"`
	Failed    int    `json:"failed"`
	Cancelled int    `json:"cancelled"`
}

type ErrorStatistics struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

type RunStatistics struct {
	Total   int
	Changed int
	Daily   []DailyRunStatistics
	Errors  []ErrorStatistics
	Latest  map[string]Run
}

func NewStatisticsWindow(period, timezone string, now time.Time) (StatisticsWindow, error) {
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return StatisticsWindow{}, fmt.Errorf("invalid timezone: %w", err)
	}
	localNow := now.In(location)
	window := StatisticsWindow{To: now, Location: location}
	switch period {
	case "24h":
		window.From = now.Add(-24 * time.Hour)
	case "7d", "30d":
		days := 7
		if period == "30d" {
			days = 30
		}
		window.From = time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, location).AddDate(0, 0, -(days - 1))
	default:
		return StatisticsWindow{}, fmt.Errorf("invalid statistics period %q", period)
	}
	localFrom := window.From.In(location)
	firstDay := time.Date(localFrom.Year(), localFrom.Month(), localFrom.Day(), 0, 0, 0, 0, location)
	lastDay := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, location)
	for day := firstDay; !day.After(lastDay); day = day.AddDate(0, 0, 1) {
		window.Days = append(window.Days, day.Format("2006-01-02"))
	}
	return window, nil
}
