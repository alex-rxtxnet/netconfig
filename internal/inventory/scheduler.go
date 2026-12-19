package inventory

import (
	"context"
	"log"
	"time"

	"netconfig/internal/domain"
)

type SourceLister interface {
	ListSources(context.Context) ([]domain.SourceConfig, error)
}

type SourceSynchronizer interface {
	Sync(context.Context, string, string) (domain.SyncSummary, error)
}

type Scheduler struct {
	Sources  SourceLister
	Syncer   SourceSynchronizer
	Interval time.Duration
	lastRun  map[string]string
}

func NewScheduler(sources SourceLister, syncer SourceSynchronizer) *Scheduler {
	return &Scheduler{Sources: sources, Syncer: syncer, Interval: 20 * time.Second, lastRun: map[string]string{}}
}

func (s *Scheduler) Run(ctx context.Context) error {
	interval := s.Interval
	if interval <= 0 {
		interval = 20 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case now := <-ticker.C:
			if err := s.Tick(ctx, now); err != nil {
				log.Printf("inventory scheduler: %v", err)
			}
		}
	}
}

func (s *Scheduler) Tick(ctx context.Context, now time.Time) error {
	sources, err := s.Sources.ListSources(ctx)
	if err != nil {
		return err
	}
	for _, source := range sources {
		if ctx.Err() != nil {
			return nil
		}
		if !source.Active || !source.ScheduleEnabled {
			continue
		}
		location, locationErr := time.LoadLocation(source.Timezone)
		if locationErr != nil {
			log.Printf("inventory source %s: invalid timezone: %v", source.ID, locationErr)
			continue
		}
		local := now.In(location)
		if local.Format("15:04") != source.ScheduleTime {
			continue
		}
		mark := local.Format("2006-01-02 15:04")
		if s.lastRun[source.ID] == mark {
			continue
		}
		s.lastRun[source.ID] = mark
		if _, syncErr := s.Syncer.Sync(ctx, source.ID, "inventory-scheduler"); syncErr != nil {
			log.Printf("inventory source %s synchronization failed: %v", source.ID, syncErr)
		}
	}
	return nil
}
