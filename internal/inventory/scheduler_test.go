package inventory

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"netconfig/internal/domain"
)

type schedulerSources struct {
	items []domain.SourceConfig
}

func (s *schedulerSources) ListSources(context.Context) ([]domain.SourceConfig, error) {
	return append([]domain.SourceConfig(nil), s.items...), nil
}

type schedulerSync struct {
	mu    sync.Mutex
	calls []string
	fail  map[string]bool
}

func (s *schedulerSync) Sync(_ context.Context, id, _ string) (domain.SyncSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, id)
	if s.fail[id] {
		return domain.SyncSummary{}, errors.New("test synchronization failure")
	}
	return domain.SyncSummary{}, nil
}

func (s *schedulerSync) count(id string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for _, call := range s.calls {
		if call == id {
			count++
		}
	}
	return count
}

func scheduledSource(id, schedule, timezone string) domain.SourceConfig {
	return domain.SourceConfig{ID: id, Active: true, ScheduleEnabled: true, ScheduleTime: schedule, Timezone: timezone}
}

func TestSchedulerRunsEachSourceOncePerScheduledMinute(t *testing.T) {
	sources := &schedulerSources{items: []domain.SourceConfig{
		scheduledSource("moscow", "09:00", "Europe/Moscow"),
		scheduledSource("disabled", "09:00", "Europe/Moscow"),
	}}
	sources.items[1].ScheduleEnabled = false
	synchronizer := &schedulerSync{}
	scheduler := NewScheduler(sources, synchronizer)
	now := time.Date(2026, 11, 3, 6, 0, 10, 0, time.UTC)

	if err := scheduler.Tick(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if err := scheduler.Tick(context.Background(), now.Add(20*time.Second)); err != nil {
		t.Fatal(err)
	}
	if got := synchronizer.count("moscow"); got != 1 {
		t.Fatalf("scheduled source ran %d times, want once", got)
	}
	if got := synchronizer.count("disabled"); got != 0 {
		t.Fatalf("disabled source ran %d times", got)
	}
}

func TestSchedulerUsesSourceTimezone(t *testing.T) {
	sources := &schedulerSources{items: []domain.SourceConfig{scheduledSource("utc", "09:00", "UTC")}}
	synchronizer := &schedulerSync{}
	scheduler := NewScheduler(sources, synchronizer)

	if err := scheduler.Tick(context.Background(), time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if got := synchronizer.count("utc"); got != 1 {
		t.Fatalf("source ran %d times, want once", got)
	}
}

func TestSchedulerContinuesAfterFailureAndReloadsSchedule(t *testing.T) {
	sources := &schedulerSources{items: []domain.SourceConfig{
		scheduledSource("broken", "09:00", "UTC"),
		scheduledSource("working", "09:00", "UTC"),
	}}
	synchronizer := &schedulerSync{fail: map[string]bool{"broken": true}}
	scheduler := NewScheduler(sources, synchronizer)
	now := time.Date(2026, 11, 3, 9, 0, 10, 0, time.UTC)
	if err := scheduler.Tick(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if got := synchronizer.count("working"); got != 1 {
		t.Fatalf("working source ran %d times after another source failed", got)
	}

	sources.items[0].Active = false
	sources.items[1].ScheduleTime = "09:01"
	if err := scheduler.Tick(context.Background(), now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if got := synchronizer.count("broken"); got != 1 {
		t.Fatalf("inactive source ran again: %d calls", got)
	}
	if got := synchronizer.count("working"); got != 2 {
		t.Fatalf("updated schedule was not applied: %d calls", got)
	}
}

func TestSchedulerRunStopsOnContextCancellation(t *testing.T) {
	scheduler := NewScheduler(&schedulerSources{}, &schedulerSync{})
	scheduler.Interval = time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- scheduler.Run(ctx) }()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("scheduler did not stop after context cancellation")
	}
}
