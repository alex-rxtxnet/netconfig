package api

import (
	"context"
	"net/http"
	"netconfig/internal/config"
	"netconfig/internal/domain"
	"netconfig/internal/githistory"
	"time"
)

func (h *StorageHandler) remoteSecret() ([]byte, error) {
	h.mu.RLock()
	encrypted := append([]byte(nil), h.current.Remote.EncryptedSecret...)
	h.mu.RUnlock()
	if len(encrypted) == 0 {
		return nil, nil
	}
	if h.cipher == nil {
		return nil, context.Canceled
	}
	return h.cipher.Decrypt(encrypted)
}

func (h *StorageHandler) remoteConfiguration() (string, config.RemoteStorage) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.active.DataRoot, h.current.Remote
}

func (h *StorageHandler) setRemoteStatus(status string, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.remoteStatus = status
	h.remoteError = ""
	if err != nil {
		h.remoteError = err.Error()
	}
	if status == "success" {
		now := time.Now().UTC()
		h.remoteSyncedAt = &now
	}
}

func (h *StorageHandler) remoteCheck(w http.ResponseWriter, r *http.Request) {
	h.setRemoteStatus("checking", nil)
	_, remote := h.remoteConfiguration()
	secret, err := h.remoteSecret()
	if err == nil {
		err = githistory.Check(r.Context(), remote, secret)
	}
	if err != nil {
		h.setRemoteStatus("error", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Проверка удалённого Git не прошла: " + err.Error()})
		return
	}
	h.setRemoteStatus("success", nil)
	writeJSON(w, http.StatusOK, h.response())
}

func (h *StorageHandler) remotePush(w http.ResponseWriter, r *http.Request) {
	h.setRemoteStatus("pushing", nil)
	root, remote := h.remoteConfiguration()
	secret, err := h.remoteSecret()
	if err == nil {
		err = githistory.Push(r.Context(), root, remote, secret)
	}
	username := ""
	if user, ok := r.Context().Value(userKey{}).(domain.User); ok {
		username = user.Username
	}
	if err != nil {
		h.setRemoteStatus("error", err)
		Audit(r.Context(), h.audit, "storage.remote_push", "error", username, "storage", "", err.Error())
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Не удалось отправить изменения: " + err.Error()})
		return
	}
	h.setRemoteStatus("success", nil)
	Audit(r.Context(), h.audit, "storage.remote_push", "success", username, "storage", "", "remote Git push completed")
	writeJSON(w, http.StatusOK, h.response())
}

func (h *StorageHandler) PushRemote(ctx context.Context) {
	root, remote := h.remoteConfiguration()
	if !remote.Enabled {
		return
	}
	h.setRemoteStatus("pushing", nil)
	secret, err := h.remoteSecret()
	if err == nil {
		err = githistory.Push(ctx, root, remote, secret)
	}
	if err != nil {
		h.setRemoteStatus("error", err)
		return
	}
	h.setRemoteStatus("success", nil)
}
