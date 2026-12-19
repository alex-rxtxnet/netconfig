package domain

import (
	"testing"
	"time"
)

func TestStatisticsWindowSevenDays(t *testing.T) {
	now := time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)
	window, err := NewStatisticsWindow("7d", "Europe/Moscow", now)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := window.From.In(window.Location), time.Date(2026, 11, 11, 0, 0, 0, 0, window.Location); !got.Equal(want) {
		t.Fatalf("from=%v want=%v", got, want)
	}
	if len(window.Days) != 7 || window.Days[0] != "2026-11-11" || window.Days[6] != "2026-11-17" {
		t.Fatalf("days=%v", window.Days)
	}
}

func TestStatisticsWindow24HoursSpansCalendarDays(t *testing.T) {
	now := time.Date(2026, 11, 17, 1, 0, 0, 0, time.UTC)
	window, err := NewStatisticsWindow("24h", "Europe/Moscow", now)
	if err != nil {
		t.Fatal(err)
	}
	if !window.To.Equal(now) || !window.From.Equal(now.Add(-24*time.Hour)) {
		t.Fatalf("window=%+v", window)
	}
	if len(window.Days) != 2 || window.Days[0] != "2026-11-16" || window.Days[1] != "2026-11-17" {
		t.Fatalf("days=%v", window.Days)
	}
}

func TestStatisticsWindowRejectsInvalidInput(t *testing.T) {
	now := time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC)
	for _, input := range [][2]string{{"1h", "UTC"}, {"7d", "Mars/Olympus"}} {
		if _, err := NewStatisticsWindow(input[0], input[1], now); err == nil {
			t.Fatalf("expected error for %v", input)
		}
	}
}
