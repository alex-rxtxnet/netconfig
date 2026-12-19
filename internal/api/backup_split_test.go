package api

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"netconfig/internal/config"
	"netconfig/internal/domain"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func regularArchiveFiles(t *testing.T, content []byte) map[string][]byte {
	t.Helper()
	compressed, err := gzip.NewReader(bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	defer compressed.Close()
	archive := tar.NewReader(compressed)
	files := map[string][]byte{}
	for {
		header, err := archive.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		data, err := io.ReadAll(archive)
		if err != nil {
			t.Fatal(err)
		}
		files[header.Name] = data
	}
	return files
}

func TestStorageHandlerDownloadsSplitBackups(t *testing.T) {
	directory := t.TempDir()
	root := filepath.Join(directory, "data")
	committedRepository(t, root, "configuration")
	databasePath := filepath.Join(directory, "netconfig.db")
	db, err := gorm.Open(sqlite.Open(databasePath), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TABLE settings (value TEXT)").Error; err != nil {
		t.Fatal(err)
	}
	handler := NewStorageHandler(filepath.Join(directory, "storage.json"), config.Storage{DatabasePath: databasePath, DataRoot: root}, db, nil)
	handler.SetGitWriteLocker(&sync.Mutex{})
	for _, kind := range []string{"sqlite", "git"} {
		t.Run(kind, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/backup/"+kind, nil)
			request = request.WithContext(context.WithValue(request.Context(), userKey{}, domain.User{Username: "admin", Role: domain.RoleAdmin}))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
			}
			files := regularArchiveFiles(t, response.Body.Bytes())
			var manifest struct {
				Format int    `json:"format"`
				Kind   string `json:"kind"`
			}
			if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil {
				t.Fatal(err)
			}
			if manifest.Format != 2 || manifest.Kind != kind {
				t.Fatalf("manifest=%#v", manifest)
			}
			_, hasDatabase := files["netconfig.db"]
			_, hasData := files["data/device.txt"]
			if kind == "sqlite" && (!hasDatabase || hasData) {
				t.Fatalf("unexpected SQLite files: %v", files)
			}
			if kind == "git" && (hasDatabase || !hasData) {
				t.Fatalf("unexpected Git files: %v", files)
			}
			if _, err := os.Stat(filepath.Join(directory, ".backup-tmp")); !os.IsNotExist(err) {
				t.Fatalf("temporary archive remains: %v", err)
			}
		})
	}
}

type recordingLocker struct {
	mu     sync.Mutex
	locked int
}

func (l *recordingLocker) Lock() {
	l.mu.Lock()
	l.locked++
	l.mu.Unlock()
}
func (l *recordingLocker) Unlock() {}

func TestGitBackupUsesSnapshotWriteLock(t *testing.T) {
	directory := t.TempDir()
	root := filepath.Join(directory, "data")
	committedRepository(t, root, "configuration")
	handler := NewStorageHandler(filepath.Join(directory, "storage.json"), config.Storage{DataRoot: root}, nil, nil)
	locker := &recordingLocker{}
	handler.SetGitWriteLocker(locker)
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/backup/git", nil)
	request = request.WithContext(context.WithValue(request.Context(), userKey{}, domain.User{Username: "admin", Role: domain.RoleAdmin}))
	handler.ServeHTTP(response, request)
	locker.mu.Lock()
	defer locker.mu.Unlock()
	if response.Code != http.StatusOK || locker.locked != 1 {
		t.Fatalf("status=%d locks=%d", response.Code, locker.locked)
	}
}
