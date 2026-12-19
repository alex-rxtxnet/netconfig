package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"gorm.io/gorm"

	"netconfig/internal/domain"
	"netconfig/internal/store"
	"netconfig/internal/transport"
)

type JumpHostChecker interface {
	CheckJumpHost(context.Context, transport.JumpHostTarget) error
}

type JumpHostHandler struct {
	mux     *http.ServeMux
	repo    *store.JumpHostRepository
	checker JumpHostChecker
	audit   AuditStore
}

type jumpHostInput struct {
	domain.JumpHost
	Password   *string `json:"password"`
	PrivateKey *string `json:"private_key"`
	Passphrase *string `json:"passphrase"`
}

func NewJumpHostHandler(repo *store.JumpHostRepository, checker JumpHostChecker, audit AuditStore) *JumpHostHandler {
	h := &JumpHostHandler{mux: http.NewServeMux(), repo: repo, checker: checker, audit: audit}
	h.mux.HandleFunc("GET /api/v1/admin/jump-hosts", h.list)
	h.mux.HandleFunc("POST /api/v1/admin/jump-hosts", h.create)
	h.mux.HandleFunc("POST /api/v1/admin/jump-hosts/test", h.test)
	h.mux.HandleFunc("PUT /api/v1/admin/jump-hosts/{id}", h.update)
	h.mux.HandleFunc("DELETE /api/v1/admin/jump-hosts/{id}", h.remove)
	return h
}

func (h *JumpHostHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func decodeJumpHost(w http.ResponseWriter, r *http.Request) (jumpHostInput, bool) {
	var input jumpHostInput
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024*1024)).Decode(&input) != nil {
		return input, false
	}
	return input, true
}

func jumpHostActor(r *http.Request) string {
	user, _ := r.Context().Value(userKey{}).(domain.User)
	return user.Username
}

func (h *JumpHostHandler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.ListJumpHosts(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot list jump hosts"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *JumpHostHandler) create(w http.ResponseWriter, r *http.Request) {
	input, valid := decodeJumpHost(w, r)
	if !valid {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid jump host"})
		return
	}
	if _, err := h.repo.GetJumpHost(r.Context(), input.ID); err == nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "jump host id already exists"})
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot check jump host"})
		return
	}
	h.save(w, r, input, http.StatusCreated)
}

func (h *JumpHostHandler) update(w http.ResponseWriter, r *http.Request) {
	input, valid := decodeJumpHost(w, r)
	if !valid || input.ID != r.PathValue("id") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid jump host"})
		return
	}
	if _, err := h.repo.GetJumpHost(r.Context(), input.ID); errors.Is(err, gorm.ErrRecordNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "jump host not found"})
		return
	} else if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot check jump host"})
		return
	}
	h.save(w, r, input, http.StatusOK)
}

func (h *JumpHostHandler) save(w http.ResponseWriter, r *http.Request, input jumpHostInput, status int) {
	saved, err := h.repo.SaveJumpHost(r.Context(), input.JumpHost, store.JumpHostSecrets{Password: input.Password, PrivateKey: input.PrivateKey, Passphrase: input.Passphrase})
	if err != nil {
		Audit(r.Context(), h.audit, "jump-host.save", "failed", jumpHostActor(r), input.ID, "", "jump host validation or storage failed")
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	Audit(r.Context(), h.audit, "jump-host.save", "success", jumpHostActor(r), saved.ID, "", "jump host saved")
	writeJSON(w, status, saved)
}

func (h *JumpHostHandler) test(w http.ResponseWriter, r *http.Request) {
	input, valid := decodeJumpHost(w, r)
	if !valid {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid jump host"})
		return
	}
	value := func(secret *string) string {
		if secret == nil {
			return ""
		}
		return *secret
	}
	target := transport.JumpHostTarget{
		ID: input.ID, Name: input.Name, Address: input.Address, Port: input.Port,
		Username: input.Username, Password: value(input.Password), PrivateKey: value(input.PrivateKey),
		Passphrase: value(input.Passphrase), HostKey: input.HostKeyPolicy,
		Timeout: time.Duration(input.TimeoutSeconds) * time.Second,
	}
	if err := h.checker.CheckJumpHost(r.Context(), target); err != nil {
		response := map[string]string{"status": "failed", "error": err.Error(), "error_code": transport.ErrorCode(err)}
		var typed *transport.Error
		if errors.As(err, &typed) {
			response["stage"] = typed.Stage
		}
		Audit(r.Context(), h.audit, "jump-host.test", "failed", jumpHostActor(r), input.ID, "", "jump host connection test failed")
		writeJSON(w, http.StatusBadGateway, response)
		return
	}
	Audit(r.Context(), h.audit, "jump-host.test", "success", jumpHostActor(r), input.ID, "", "jump host connection test succeeded")
	writeJSON(w, http.StatusOK, map[string]string{"status": "success"})
}

func (h *JumpHostHandler) remove(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.repo.DeleteJumpHost(r.Context(), id); err != nil {
		Audit(r.Context(), h.audit, "jump-host.delete", "failed", jumpHostActor(r), id, "", "jump host deletion rejected")
		writeDeleteError(w, err, "cannot delete jump host")
		return
	}
	Audit(r.Context(), h.audit, "jump-host.delete", "success", jumpHostActor(r), id, "", "jump host deleted")
	w.WriteHeader(http.StatusNoContent)
}
