package authldap

import (
	"context"
	"sync/atomic"
	"time"
)

type Syncer interface {
	Sync(context.Context) (SyncResult, error)
}

type Scheduler struct {
	syncer  Syncer
	running atomic.Bool
}

func NewScheduler(syncer Syncer) *Scheduler { return &Scheduler{syncer: syncer} }

func (s *Scheduler) RunOnce(ctx context.Context) error {
	if !s.running.CompareAndSwap(false, true) {
		return nil
	}
	defer s.running.Store(false)
	_, err := s.syncer.Sync(ctx)
	return err
}

func (s *Scheduler) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		return
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = s.RunOnce(ctx)
		}
	}
}
