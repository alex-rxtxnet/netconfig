package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"netconfig/internal/config"
	"netconfig/internal/domain"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-git/go-git/v5"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestStorageHandlerReportsRealStatusAndSavesConfiguration(t *testing.T) {
	root := t.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	db, err := gorm.Open(sqlite.Open("file:storage-api?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "storage.json")
	current := config.Storage{DatabasePath: "/srv/current.db", DataRoot: root}
	handler := NewStorageHandler(path, current, db, nil)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/storage", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("GET status: %d %s", response.Code, response.Body.String())
	}
	var status StorageResponse
	if err := json.Unmarshal(response.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if !status.Connected || status.DatabaseStatus != "connected" || status.SnapshotStatus != "connected" || status.DatabasePath != current.DatabasePath {
		t.Fatalf("unexpected storage status: %#v", status)
	}

	body := bytes.NewBufferString(`{"database_path":"/srv/netconfig.db","data_root":"/srv/snapshots"}`)
	request = httptest.NewRequest(http.MethodPut, "/api/v1/admin/storage", body).WithContext(context.WithValue(context.Background(), userKey{}, domain.User{Username: "admin"}))
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("PUT status: %d %s", response.Code, response.Body.String())
	}
	saved, err := config.LoadStorage(path)
	if err != nil || saved.DatabasePath != "/srv/netconfig.db" || saved.DataRoot != "/srv/snapshots" {
		t.Fatalf("storage was not saved: %#v %v", saved, err)
	}
	if err := json.Unmarshal(response.Body.Bytes(), &status); err != nil || !status.RestartRequired {
		t.Fatalf("restart was not requested: %#v %v", status, err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestStorageRestart(t *testing.T) {
	called := false
	h := NewStorageHandler(filepath.Join(t.TempDir(), "storage.json"), config.Storage{}, nil, nil)
	h.SetRestart(func() { called = true })
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/restart", nil)
	request = request.WithContext(context.WithValue(request.Context(), userKey{}, domain.User{Username: "admin", Role: domain.RoleAdmin}))
	h.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusAccepted || !called {
		t.Fatalf("code=%d called=%v", recorder.Code, called)
	}
}

func TestStorageRestartUnavailable(t *testing.T) {
	h := NewStorageHandler(filepath.Join(t.TempDir(), "storage.json"), config.Storage{}, nil, nil)
	recorder := httptest.NewRecorder()
	h.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/restart", nil))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("code=%d", recorder.Code)
	}
}

func TestStorageHandlerRejectsInvalidConfiguration(t *testing.T) {
	handler := NewStorageHandler(filepath.Join(t.TempDir(), "storage.json"), config.Storage{}, nil, nil)
	request := httptest.NewRequest(http.MethodPut, "/api/v1/admin/storage", bytes.NewBufferString(`{"database_path":"file:/srv/netconfig.db","data_root":"/srv/snapshots"}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request, got %d", response.Code)
	}
}
