package main

import (
	"context"
	"encoding/hex"
	"errors"
	"net/http"
	"netconfig/internal/config"
	"netconfig/internal/domain"
	"netconfig/internal/security"
	"netconfig/internal/store"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/gorm"
)

func newCoordinatorTestDB(t *testing.T, check []byte) (*store.SecurityRepository, *gorm.DB) {
	t.Helper()
	db, err := store.Open(context.Background(), "file:"+filepath.Join(t.TempDir(), "security.db"))
	if err != nil {
		t.Fatal(err)
	}
	repo := store.NewSecurityRepository(db)
	if err := repo.Save(context.Background(), domain.SecuritySettings{Mode: domain.KeyModeManual, KeyCheck: check}); err != nil {
		t.Fatal(err)
	}
	return repo, db
}

func TestCoordinatorUnlocksOnlyOnce(t *testing.T) {
	key := testApplicationKey()
	check, err := security.CreateKeyCheck(key)
	if err != nil {
		t.Fatal(err)
	}
	repo, db := newCoordinatorTestDB(t, check)
	defer func() { sqlDB, _ := db.DB(); _ = sqlDB.Close() }()
	var builds atomic.Int32
	var starts atomic.Int32
	build := func(context.Context, config.Config, *gorm.DB, []byte) (*application, error) {
		builds.Add(1)
		return &application{handler: http.NotFoundHandler(), start: func(context.Context) { starts.Add(1) }, close: func() error { return nil }}, nil
	}
	coordinator := newManualCoordinator(context.Background(), config.Config{}, db, build)
	coordinator.sleep = func(time.Duration) {}
	var wait sync.WaitGroup
	for index := 0; index < 20; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			if err := coordinator.Unlock(context.Background(), hex.EncodeToString(key), "192.0.2.1"); err != nil {
				t.Error(err)
			}
		}()
	}
	wait.Wait()
	if builds.Load() != 1 || starts.Load() != 1 {
		t.Fatalf("builds=%d starts=%d", builds.Load(), starts.Load())
	}
	current, _ := repo.Current(context.Background())
	if string(current.KeyCheck) != string(check) {
		t.Fatal("key check changed")
	}
}

func TestCoordinatorRejectsWrongKeyAndRetriesFailedBuild(t *testing.T) {
	key := testApplicationKey()
	check, _ := security.CreateKeyCheck(key)
	_, db := newCoordinatorTestDB(t, check)
	defer func() { sqlDB, _ := db.DB(); _ = sqlDB.Close() }()
	calls := 0
	coordinator := newManualCoordinator(context.Background(), config.Config{}, db, func(context.Context, config.Config, *gorm.DB, []byte) (*application, error) {
		calls++
		return nil, errors.New("build failed")
	})
	coordinator.sleep = func(time.Duration) {}
	if err := coordinator.Unlock(context.Background(), string(make([]byte, 64)), "192.0.2.2"); err == nil {
		t.Fatal("expected wrong key error")
	}
	if calls != 0 {
		t.Fatal("wrong key reached builder")
	}
	if err := coordinator.Unlock(context.Background(), hex.EncodeToString(key), "192.0.2.2"); err == nil {
		t.Fatal("expected build error")
	}
	if err := coordinator.Unlock(context.Background(), hex.EncodeToString(key), "192.0.2.2"); err == nil {
		t.Fatal("expected retry to reach builder")
	}
	if calls != 2 {
		t.Fatalf("build calls=%d", calls)
	}
}
