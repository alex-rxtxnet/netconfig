package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"netconfig/internal/config"
	"netconfig/internal/store"
	"os"
	"path/filepath"
	"testing"
)

func TestBuildApplicationServesHealthAndStartsOnce(t *testing.T) {
	directory := t.TempDir()
	cfg := config.Config{DSN: "file:" + filepath.Join(directory, "netconfig.db"), DataRoot: filepath.Join(directory, "data"), BootstrapAdmin: "admin", BootstrapPassword: "test-password"}
	db, err := store.Open(context.Background(), cfg.DSN)
	if err != nil {
		t.Fatal(err)
	}
	app, err := buildApplication(context.Background(), cfg, db, testApplicationKey())
	if err != nil {
		t.Fatal(err)
	}
	defer app.close()
	profiles, err := store.NewProfileRepository(db).ListProfiles(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 0 {
		t.Fatalf("clean installation contains %d default profiles", len(profiles))
	}
	recorder := httptest.NewRecorder()
	app.handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("health status=%d", recorder.Code)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	app.start(ctx)
	app.start(ctx)
}

func TestRestartRestoredServiceExitsWhenSystemctlUnavailable(t *testing.T) {
	exitCode := -1
	restartCalled := false
	restartRestoredService(func(string) (string, error) { return "", os.ErrNotExist }, func() error {
		restartCalled = true
		return nil
	}, func(code int) { exitCode = code })
	if exitCode != 0 || restartCalled {
		t.Fatalf("exitCode=%d restartCalled=%v", exitCode, restartCalled)
	}
}

func testApplicationKey() []byte {
	key := make([]byte, 32)
	for index := range key {
		key[index] = 0x42
	}
	return key
}
