package api

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"netconfig/internal/config"
	"netconfig/internal/domain"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func postRestore(t *testing.T, handler *StorageHandler, kind, archivePath string) *httptest.ResponseRecorder {
	t.Helper()
	content, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("backup", filepath.Base(archivePath))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/restore/"+kind, &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request = request.WithContext(context.WithValue(request.Context(), userKey{}, domain.User{Username: "admin", Role: domain.RoleAdmin}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func makeSQLiteBackup(t *testing.T, directory, value string) string {
	t.Helper()
	databasePath := filepath.Join(directory, "replacement.db")
	db, err := gorm.Open(sqlite.Open(databasePath), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TABLE settings (value TEXT)").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO settings VALUES (?)", value).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TABLE device_models (id TEXT PRIMARY KEY)").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TABLE security_settings (id INTEGER PRIMARY KEY, mode TEXT, key_check BLOB, master_key_file TEXT)").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO security_settings VALUES (1, 'manual', ?, '/run/secrets/netconfig_master_key')", []byte{1, 2, 3}).Error; err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}
	manifest, err := newBackupManifest("sqlite")
	if err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(directory, "sqlite.tar.gz")
	if err := createSQLiteArchive(archivePath, databasePath, manifest); err != nil {
		t.Fatal(err)
	}
	return archivePath
}

func TestRestoreRejectsMismatchedBackupKind(t *testing.T) {
	directory := t.TempDir()
	root := filepath.Join(directory, "data")
	committedRepository(t, root, "old")
	databasePath := filepath.Join(directory, "netconfig.db")
	db, err := gorm.Open(sqlite.Open(databasePath), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	handler := NewStorageHandler(filepath.Join(directory, "storage.json"), config.Storage{DatabasePath: databasePath, DataRoot: root}, db, nil)
	handler.SetGitWriteLocker(&sync.Mutex{})
	manifest, err := newBackupManifest("git")
	if err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(directory, "git.tar.gz")
	if err := createGitArchive(archive, manifest, root); err != nil {
		t.Fatal(err)
	}
	response := postRestore(t, handler, "sqlite", archive)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	matches, err := filepath.Glob(filepath.Join(directory, "netconfig-safety-*"))
	if err != nil || len(matches) != 0 {
		t.Fatalf("safety files=%v err=%v", matches, err)
	}
}

func TestGitBackupRestoreRoundTripLeavesSQLiteUntouched(t *testing.T) {
	directory := t.TempDir()
	root := filepath.Join(directory, "data")
	committedRepository(t, root, "original")
	databasePath := filepath.Join(directory, "netconfig.db")
	db, err := gorm.Open(sqlite.Open(databasePath), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TABLE device_models (id TEXT PRIMARY KEY)").Error; err != nil {
		t.Fatal(err)
	}
	handler := NewStorageHandler(filepath.Join(directory, "storage.json"), config.Storage{DatabasePath: databasePath, DataRoot: root}, db, nil)
	locker := &recordingLocker{}
	handler.SetGitWriteLocker(locker)

	backupRequest := httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/backup/git", nil)
	backupRequest = backupRequest.WithContext(context.WithValue(backupRequest.Context(), userKey{}, domain.User{Username: "admin", Role: domain.RoleAdmin}))
	backupResponse := httptest.NewRecorder()
	handler.ServeHTTP(backupResponse, backupRequest)
	if backupResponse.Code != http.StatusOK {
		t.Fatalf("backup status=%d body=%s", backupResponse.Code, backupResponse.Body.String())
	}
	archive := filepath.Join(directory, "roundtrip.tar.gz")
	if err := os.WriteFile(archive, backupResponse.Body.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "device.txt"), []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	response := postRestore(t, handler, "git", archive)
	if response.Code != http.StatusOK {
		t.Fatalf("restore status=%d body=%s", response.Code, response.Body.String())
	}
	content, err := os.ReadFile(filepath.Join(root, "device.txt"))
	if err != nil || string(content) != "original" {
		t.Fatalf("restored content=%q err=%v", content, err)
	}
	if locker.locked != 2 {
		t.Fatalf("backup and restore must use the snapshot lock, locks=%d", locker.locked)
	}
	matches, err := filepath.Glob(filepath.Join(directory, "netconfig-safety-*"))
	if err != nil || len(matches) != 0 {
		t.Fatalf("safety files=%v err=%v", matches, err)
	}
}

func TestReplaceDirectoryWithMountedRoot(t *testing.T) {
	root := t.TempDir()
	destination := filepath.Join(root, "destination")
	source := filepath.Join(root, "source")
	scratch := filepath.Join(root, "scratch")
	for _, directory := range []string{destination, source, scratch} {
		if err := os.Mkdir(directory, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(destination, "old.txt"), []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(source, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "nested", "new.txt"), []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}

	calls := 0
	rename := func(oldPath, newPath string) error {
		calls++
		if calls == 1 {
			return syscall.EBUSY
		}
		return os.Rename(oldPath, newPath)
	}
	if err := replaceDirectoryWithRename(destination, source, scratch, rename); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(destination, "nested", "new.txt"))
	if err != nil || string(content) != "new" {
		t.Fatalf("content=%q err=%v", content, err)
	}
	if _, err := os.Stat(filepath.Join(destination, "old.txt")); !os.IsNotExist(err) {
		t.Fatalf("old file remains: %v", err)
	}
	entries, err := os.ReadDir(destination)
	if err != nil || len(entries) != 1 || entries[0].Name() != "nested" {
		t.Fatalf("destination entries=%v err=%v", entries, err)
	}
}

func TestReplaceDirectoryWithMountedRootRollsBack(t *testing.T) {
	root := t.TempDir()
	destination := filepath.Join(root, "destination")
	source := filepath.Join(root, "source")
	scratch := filepath.Join(root, "scratch")
	for _, directory := range []string{destination, source, scratch} {
		if err := os.Mkdir(directory, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(destination, "old.txt"), []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "new.txt"), []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}

	calls := 0
	rename := func(oldPath, newPath string) error {
		calls++
		if calls == 1 {
			return syscall.EBUSY
		}
		if calls == 3 {
			return syscall.EIO
		}
		return os.Rename(oldPath, newPath)
	}
	if err := replaceDirectoryWithRename(destination, source, scratch, rename); !errors.Is(err, syscall.EIO) {
		t.Fatalf("error=%v", err)
	}
	content, err := os.ReadFile(filepath.Join(destination, "old.txt"))
	if err != nil || string(content) != "old" {
		t.Fatalf("old content=%q err=%v", content, err)
	}
	if _, err := os.Stat(filepath.Join(destination, "new.txt")); !os.IsNotExist(err) {
		t.Fatalf("new file remains: %v", err)
	}
	entries, err := os.ReadDir(destination)
	if err != nil || len(entries) != 1 || entries[0].Name() != "old.txt" {
		t.Fatalf("destination entries=%v err=%v", entries, err)
	}
}

func TestRestoreSQLiteLeavesGitUntouched(t *testing.T) {
	directory := t.TempDir()
	root := filepath.Join(directory, "data")
	committedRepository(t, root, "old")
	databasePath := filepath.Join(directory, "netconfig.db")
	db, err := gorm.Open(sqlite.Open(databasePath), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	handler := NewStorageHandler(filepath.Join(directory, "storage.json"), config.Storage{DatabasePath: databasePath, DataRoot: root}, db, nil)
	handler.SetGitWriteLocker(&sync.Mutex{})
	restarted := false
	handler.SetRestart(func() { restarted = true })
	response := postRestore(t, handler, "sqlite", makeSQLiteBackup(t, directory, "new"))
	if response.Code != http.StatusOK || !restarted {
		t.Fatalf("status=%d restarted=%v body=%s", response.Code, restarted, response.Body.String())
	}
	content, err := os.ReadFile(filepath.Join(root, "device.txt"))
	if err != nil || string(content) != "old" {
		t.Fatalf("Git changed: %q %v", content, err)
	}
	restored, err := gorm.Open(sqlite.Open(databasePath), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	var value string
	if err := restored.Raw("SELECT value FROM settings").Scan(&value).Error; err != nil || value != "new" {
		t.Fatalf("value=%q err=%v", value, err)
	}
	var mode, keyPath string
	var keyCheck []byte
	if err := restored.Raw("SELECT mode, key_check, master_key_file FROM security_settings WHERE id = 1").Row().Scan(&mode, &keyCheck, &keyPath); err != nil || mode != "manual" || keyPath != "/run/secrets/netconfig_master_key" || !bytes.Equal(keyCheck, []byte{1, 2, 3}) {
		t.Fatalf("security settings were not restored: mode=%q path=%q check=%v err=%v", mode, keyPath, keyCheck, err)
	}
	matches, err := filepath.Glob(filepath.Join(directory, "netconfig-safety-*"))
	if err != nil || len(matches) != 0 {
		t.Fatalf("safety files=%v err=%v", matches, err)
	}
}
