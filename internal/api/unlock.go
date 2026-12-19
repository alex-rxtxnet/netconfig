package api

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"time"
)

type UnlockService interface {
	Status(context.Context) (mode string, state string, warning string)
	Unlock(context.Context, string, string) error
}

type UnlockHandler struct {
	mux          *http.ServeMux
	service      UnlockService
	failureDelay time.Duration
}

func NewUnlockHandler(service UnlockService) *UnlockHandler {
	h := &UnlockHandler{mux: http.NewServeMux(), service: service, failureDelay: 500 * time.Millisecond}
	h.mux.HandleFunc("GET /healthz", h.health)
	h.mux.HandleFunc("GET /api/v1/security/status", h.status)
	h.mux.HandleFunc("POST /api/v1/security/unlock", h.unlock)
	h.mux.HandleFunc("/api/v1/", h.locked)
	return h
}

func (h *UnlockHandler) SetFailureDelay(delay time.Duration) { h.failureDelay = delay }
func (h *UnlockHandler) SetUIConfig(handler http.Handler) {
	h.mux.Handle("GET /api/v1/ui-config", handler)
}
func (h *UnlockHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { h.mux.ServeHTTP(w, r) }
func (h *UnlockHandler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "state": "locked"})
}
func (h *UnlockHandler) status(w http.ResponseWriter, r *http.Request) {
	mode, state, warning := h.service.Status(r.Context())
	writeJSON(w, http.StatusOK, map[string]string{"mode": mode, "state": state, "warning": warning})
}
func (h *UnlockHandler) locked(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusLocked, map[string]string{"error": "system is locked"})
}
func (h *UnlockHandler) unlock(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "invalid origin"})
		return
	}
	_, state, _ := h.service.Status(r.Context())
	if state == "unlocked" {
		writeJSON(w, http.StatusOK, map[string]string{"state": "unlocked"})
		return
	}
	var input struct {
		MasterKey string `json:"master_key"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
		h.unlockFailure(w)
		return
	}
	if len(input.MasterKey) != 64 {
		h.unlockFailure(w)
		return
	}
	ip := r.RemoteAddr
	if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}
	if err := h.service.Unlock(r.Context(), input.MasterKey, ip); err != nil {
		h.unlockFailure(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"state": "unlocked"})
}
func (h *UnlockHandler) unlockFailure(w http.ResponseWriter) {
	if h.failureDelay > 0 {
		time.Sleep(h.failureDelay)
	}
	writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "master key could not be verified"})
}
