package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"netconfig/internal/config"
	"netconfig/internal/domain"
	"netconfig/internal/secret"
	"os"
	"sync"
	"time"

	"github.com/go-git/go-git/v5"
	"gorm.io/gorm"
)

type StorageResponse struct {
	DatabasePath          string     `json:"database_path"`
	DataRoot              string     `json:"data_root"`
	RemoteEnabled         bool       `json:"remote_enabled"`
	RemoteURL             string     `json:"remote_url"`
	RemoteBranch          string     `json:"remote_branch"`
	RemoteAuth            string     `json:"remote_auth"`
	RemoteUsername        string     `json:"remote_username"`
	RemoteSecretSet       bool       `json:"remote_secret_set"`
	RemoteInsecureSkipTLS bool       `json:"remote_insecure_skip_tls"`
	RemoteStatus          string     `json:"remote_status"`
	RemoteError           string     `json:"remote_error,omitempty"`
	RemoteSyncedAt        *time.Time `json:"remote_synced_at,omitempty"`
	Connected             bool       `json:"connected"`
	DatabaseStatus        string     `json:"database_status"`
	SnapshotStatus        string     `json:"snapshot_status"`
	DatabaseError         string     `json:"database_error,omitempty"`
	SnapshotError         string     `json:"snapshot_error,omitempty"`
	RestartRequired       bool       `json:"restart_required"`
}

type StorageHandler struct {
	mux            *http.ServeMux
	path           string
	current        config.Storage
	active         config.Storage
	db             *gorm.DB
	audit          AuditStore
	cipher         *secret.Cipher
	mu             sync.RWMutex
	operationMu    sync.Mutex
	operations     map[string]bool
	gitWrites      sync.Locker
	remoteStatus   string
	remoteError    string
	remoteSyncedAt *time.Time
	restart        func()
}

func NewStorageHandler(path string, current config.Storage, db *gorm.DB, audit AuditStore) *StorageHandler {
	h := &StorageHandler{mux: http.NewServeMux(), path: path, current: current, active: current, db: db, audit: audit, operations: map[string]bool{}}
	if saved, err := config.LoadStorage(path); err == nil && saved.DatabasePath != "" && saved.DataRoot != "" {
		h.current = saved
		h.active.Remote = saved.Remote
	}
	h.mux.HandleFunc("GET /api/v1/admin/storage", h.get)
	h.mux.HandleFunc("PUT /api/v1/admin/storage", h.put)
	h.mux.HandleFunc("POST /api/v1/admin/storage/backup/sqlite", h.backupSQLite)
	h.mux.HandleFunc("POST /api/v1/admin/storage/backup/git", h.backupGit)
	h.mux.HandleFunc("POST /api/v1/admin/storage/remote/check", h.remoteCheck)
	h.mux.HandleFunc("POST /api/v1/admin/storage/remote/push", h.remotePush)
	h.mux.HandleFunc("POST /api/v1/admin/storage/restore/sqlite", h.restoreSQLite)
	h.mux.HandleFunc("POST /api/v1/admin/storage/restore/git", h.restoreGit)
	h.mux.HandleFunc("POST /api/v1/admin/storage/restart", h.restartNow)
	return h
}

func (h *StorageHandler) beginOperation(kind string) bool {
	h.operationMu.Lock()
	defer h.operationMu.Unlock()
	if h.operations[kind] {
		return false
	}
	h.operations[kind] = true
	return true
}

func (h *StorageHandler) endOperation(kind string) {
	h.operationMu.Lock()
	delete(h.operations, kind)
	h.operationMu.Unlock()
}

func (h *StorageHandler) SetCipher(cipher *secret.Cipher)      { h.cipher = cipher }
func (h *StorageHandler) SetRestart(restart func())            { h.restart = restart }
func (h *StorageHandler) SetGitWriteLocker(locker sync.Locker) { h.gitWrites = locker }

func (h *StorageHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { h.mux.ServeHTTP(w, r) }

func (h *StorageHandler) restartNow(w http.ResponseWriter, r *http.Request) {
	if h.restart == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Механизм перезапуска недоступен"})
		return
	}
	username := ""
	if user, ok := r.Context().Value(userKey{}).(domain.User); ok {
		username = user.Username
	}
	Audit(r.Context(), h.audit, "storage.restart", "success", username, "storage", "", "restart requested to apply storage paths")
	h.restart()
	writeJSON(w, http.StatusAccepted, map[string]bool{"restart_required": true})
}

func (h *StorageHandler) response() StorageResponse {
	h.mu.RLock()
	restartRequired := h.active.DatabasePath != h.current.DatabasePath || h.active.DataRoot != h.current.DataRoot
	activeDataRoot := h.active.DataRoot
	response := StorageResponse{DatabasePath: h.current.DatabasePath, DataRoot: h.current.DataRoot, RemoteEnabled: h.current.Remote.Enabled, RemoteURL: h.current.Remote.URL, RemoteBranch: h.current.Remote.Branch, RemoteAuth: h.current.Remote.Auth, RemoteUsername: h.current.Remote.Username, RemoteSecretSet: len(h.current.Remote.EncryptedSecret) > 0, RemoteInsecureSkipTLS: h.current.Remote.InsecureSkipTLS, RemoteStatus: h.remoteStatus, RemoteError: h.remoteError, RemoteSyncedAt: h.remoteSyncedAt, DatabaseStatus: "connected", SnapshotStatus: "connected", RestartRequired: restartRequired}
	h.mu.RUnlock()
	if h.db == nil {
		response.DatabaseStatus = "error"
		response.DatabaseError = "database is not initialized"
	} else if sqlDB, err := h.db.DB(); err != nil {
		response.DatabaseStatus = "error"
		response.DatabaseError = err.Error()
	} else if err := sqlDB.Ping(); err != nil {
		response.DatabaseStatus = "error"
		response.DatabaseError = err.Error()
	}
	if _, err := git.PlainOpen(activeDataRoot); err != nil {
		response.SnapshotStatus = "error"
		response.SnapshotError = err.Error()
	}
	response.Connected = response.DatabaseStatus == "connected" && response.SnapshotStatus == "connected"
	return response
}

func (h *StorageHandler) get(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.response())
}

func (h *StorageHandler) put(w http.ResponseWriter, r *http.Request) {
	var request struct {
		DatabasePath          string `json:"database_path"`
		DataRoot              string `json:"data_root"`
		RemoteEnabled         bool   `json:"remote_enabled"`
		RemoteURL             string `json:"remote_url"`
		RemoteBranch          string `json:"remote_branch"`
		RemoteAuth            string `json:"remote_auth"`
		RemoteUsername        string `json:"remote_username"`
		RemoteSecret          string `json:"remote_secret"`
		RemoteInsecureSkipTLS bool   `json:"remote_insecure_skip_tls"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Некорректные настройки хранилища"})
		return
	}
	h.mu.Lock()
	storage := config.Storage{DatabasePath: request.DatabasePath, DataRoot: request.DataRoot, Remote: config.RemoteStorage{Enabled: request.RemoteEnabled, URL: request.RemoteURL, Branch: request.RemoteBranch, Auth: request.RemoteAuth, Username: request.RemoteUsername, InsecureSkipTLS: request.RemoteInsecureSkipTLS, EncryptedSecret: h.current.Remote.EncryptedSecret}}
	h.mu.Unlock()
	if request.RemoteSecret != "" {
		if h.cipher == nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Шифрование секретов недоступно"})
			return
		}
		encrypted, err := h.cipher.Encrypt([]byte(request.RemoteSecret))
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Не удалось зашифровать секрет"})
			return
		}
		storage.Remote.EncryptedSecret = encrypted
	}
	if err := config.ValidateStorage(storage); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Проверьте пути, URL, ветку и способ аутентификации удалённого Git"})
		return
	}
	if err := config.SaveStorage(h.path, storage); err != nil {
		if errors.Is(err, os.ErrPermission) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Нет прав на запись конфигурации хранилища"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Не удалось сохранить конфигурацию хранилища"})
		return
	}
	current := r.Context().Value(userKey{}).(domain.User)
	h.mu.Lock()
	h.current = storage
	restartRequired := h.active.DatabasePath != h.current.DatabasePath || h.active.DataRoot != h.current.DataRoot
	h.mu.Unlock()
	details := "remote storage configuration saved"
	if restartRequired {
		details = "storage configuration saved; restart required"
	}
	Audit(r.Context(), h.audit, "storage.update", "success", current.Username, "storage", "", details)
	writeJSON(w, http.StatusOK, h.response())
}
