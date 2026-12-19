package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"netconfig/internal/config"
	"netconfig/internal/domain"
	"netconfig/internal/secret"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func putStorageConfig(t *testing.T, handler *StorageHandler, body map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPut, "/api/v1/admin/storage", bytes.NewReader(encoded))
	request = request.WithContext(context.WithValue(request.Context(), userKey{}, domain.User{Username: "admin", Role: domain.RoleAdmin}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("PUT status: %d %s", response.Code, response.Body.String())
	}
	return response
}

func storageResponse(t *testing.T, recorder *httptest.ResponseRecorder) StorageResponse {
	t.Helper()
	var response StorageResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	return response
}

func committedRepository(t *testing.T, root, content string) string {
	t.Helper()
	repo, err := git.PlainInit(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := osWriteFile(filepath.Join(root, "device.txt"), content); err != nil {
		t.Fatal(err)
	}
	worktree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("device.txt"); err != nil {
		t.Fatal(err)
	}
	hash, err := worktree.Commit("snapshot", &git.CommitOptions{Author: &object.Signature{Name: "test", Email: "test@localhost", When: time.Now()}})
	if err != nil {
		t.Fatal(err)
	}
	return hash.String()
}

func osWriteFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o600)
}

func TestStorageRemoteOnlyUpdateDoesNotRequireRestart(t *testing.T) {
	root := t.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "storage.json")
	current := config.Storage{DatabasePath: "/srv/current.db", DataRoot: root}
	handler := NewStorageHandler(path, current, nil, nil)
	cipher, err := secret.NewCipher(bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	handler.SetCipher(cipher)

	response := putStorageConfig(t, handler, map[string]any{
		"database_path":            current.DatabasePath,
		"data_root":                current.DataRoot,
		"remote_enabled":           true,
		"remote_url":               "https://git.example.test/new.git",
		"remote_branch":            "snapshots",
		"remote_auth":              "http",
		"remote_username":          "new-user",
		"remote_secret":            "new-secret",
		"remote_insecure_skip_tls": true,
	})
	if storageResponse(t, response).RestartRequired {
		t.Fatal("remote-only update requested a restart")
	}
	saved, err := config.LoadStorage(path)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Remote.URL != "https://git.example.test/new.git" || saved.Remote.Branch != "snapshots" || saved.Remote.Username != "new-user" || !saved.Remote.InsecureSkipTLS {
		t.Fatalf("remote settings were not applied: %#v", saved.Remote)
	}
	decrypted, err := cipher.Decrypt(saved.Remote.EncryptedSecret)
	if err != nil || string(decrypted) != "new-secret" {
		t.Fatalf("remote secret was not applied: %q %v", decrypted, err)
	}
	if handler.current.Remote.URL != saved.Remote.URL || len(handler.current.Remote.EncryptedSecret) == 0 {
		t.Fatalf("active remote settings were not updated: %#v", handler.current.Remote)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/admin/storage", nil))
	if storageResponse(t, recorder).RestartRequired {
		t.Fatal("remote-only update became pending on GET")
	}
}

func TestStorageRestartRequirementPersistsAcrossGetCheckAndPush(t *testing.T) {
	handler, _, _, _ := storagePushFixture(t)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/admin/storage", nil))
	if !storageResponse(t, recorder).RestartRequired {
		t.Fatal("GET lost restart_required")
	}

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/remote/check", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("remote check: %d %s", recorder.Code, recorder.Body.String())
	}
	if !storageResponse(t, recorder).RestartRequired {
		t.Fatal("remote check lost restart_required")
	}

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/remote/push", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("remote push: %d %s", recorder.Code, recorder.Body.String())
	}
	if !storageResponse(t, recorder).RestartRequired {
		t.Fatal("remote push lost restart_required")
	}
}

func TestStorageManualPushUsesActiveDataRootUntilRestart(t *testing.T) {
	handler, oldHash, newHash, remote := storagePushFixture(t)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/remote/push", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("remote push: %d %s", recorder.Code, recorder.Body.String())
	}
	assertRemoteHash(t, remote, oldHash, newHash)
}

func TestStorageAutomaticPushUsesActiveDataRootUntilRestart(t *testing.T) {
	handler, oldHash, newHash, remote := storagePushFixture(t)
	handler.PushRemote(context.Background())
	assertRemoteHash(t, remote, oldHash, newHash)
}

func storagePushFixture(t *testing.T) (*StorageHandler, string, string, string) {
	t.Helper()
	directory := t.TempDir()
	oldRoot := filepath.Join(directory, "old")
	newRoot := filepath.Join(directory, "new")
	remote := filepath.Join(directory, "remote.git")
	oldHash := committedRepository(t, oldRoot, "old active snapshot")
	newHash := committedRepository(t, newRoot, "new pending snapshot")
	if _, err := git.PlainInit(remote, true); err != nil {
		t.Fatal(err)
	}
	handler := NewStorageHandler(filepath.Join(directory, "storage.json"), config.Storage{DatabasePath: "/srv/current.db", DataRoot: oldRoot}, nil, nil)
	putStorageConfig(t, handler, map[string]any{
		"database_path":   "/srv/current.db",
		"data_root":       newRoot,
		"remote_enabled":  false,
		"remote_url":      remote,
		"remote_branch":   "main",
		"remote_auth":     "http",
		"remote_username": "test",
	})
	handler.current.Remote = config.RemoteStorage{Enabled: true, URL: remote, Branch: "main", Auth: "http", Username: "test"}
	return handler, oldHash, newHash, remote
}

func assertRemoteHash(t *testing.T, remote, oldHash, newHash string) {
	t.Helper()
	repo, err := git.PlainOpen(remote)
	if err != nil {
		t.Fatal(err)
	}
	reference, err := repo.Reference(plumbing.ReferenceName("refs/heads/main"), true)
	if err != nil {
		t.Fatal(err)
	}
	if reference.Hash().String() != oldHash {
		t.Fatalf("push used pending DataRoot: remote=%s old=%s new=%s", reference.Hash(), oldHash, newHash)
	}
}

type restartAuditStore struct{ events []domain.LogEvent }

func (s *restartAuditStore) AddLog(_ context.Context, event domain.LogEvent) error {
	s.events = append(s.events, event)
	return nil
}

func TestStorageRestartRequiresAdminAndWritesAudit(t *testing.T) {
	viewer := domain.User{ID: "viewer", Username: "viewer", Role: domain.RoleViewer, Active: true}
	admin := domain.User{ID: "admin", Username: "admin", Role: domain.RoleAdmin, Active: true}
	users := &authStore{users: map[string]domain.User{viewer.ID: viewer, admin.ID: admin}, sessions: map[string]domain.Session{}}
	now := time.Now()
	users.sessions[hashToken("viewer-token")] = domain.Session{UserID: viewer.ID, ExpiresAt: now.Add(time.Hour)}
	users.sessions[hashToken("admin-token")] = domain.Session{UserID: admin.ID, ExpiresAt: now.Add(time.Hour)}
	auth := NewAuthHandler(users, false)
	audit := &restartAuditStore{}
	storage := NewStorageHandler(filepath.Join(t.TempDir(), "storage.json"), config.Storage{}, nil, audit)
	called := 0
	storage.SetRestart(func() { called++ })
	handler := auth.Authenticate(storage, domain.RoleAdmin)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/restart", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: "viewer-token"})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden || called != 0 {
		t.Fatalf("viewer restart: code=%d called=%d", recorder.Code, called)
	}

	request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/storage/restart", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: "admin-token"})
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusAccepted || called != 1 {
		t.Fatalf("admin restart: code=%d called=%d", recorder.Code, called)
	}
	if len(audit.events) != 1 || audit.events[0].Action != "storage.restart" || audit.events[0].Result != "success" || audit.events[0].Username != "admin" {
		t.Fatalf("restart audit: %#v", audit.events)
	}
}
