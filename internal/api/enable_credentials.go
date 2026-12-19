package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"netconfig/internal/domain"
	"netconfig/internal/store"
)

func (h *InventorySourceHandler) enableCredentials(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListEnableCredentials(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot list enable credentials"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *InventorySourceHandler) saveEnableCredential(w http.ResponseWriter, r *http.Request) {
	var input struct {
		domain.EnableCredential
		Secret              *string   `json:"secret"`
		Secrets             *[]string `json:"secrets"`
		AddSecrets          []string  `json:"add_secrets"`
		RemoveSecretIndexes []int     `json:"remove_secret_indexes"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&input) != nil || !profileID.MatchString(input.ID) || input.Name == "" || (r.Method == http.MethodPut && input.ID != r.PathValue("id")) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid enable credential"})
		return
	}
	if input.Secret != nil && (input.Secrets != nil || len(input.AddSecrets) > 0 || len(input.RemoveSecretIndexes) > 0) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "secret replacement cannot be combined with list edits"})
		return
	}
	var update *store.EnableSecretUpdate
	if input.Secret != nil {
		values := []string{*input.Secret}
		update = &store.EnableSecretUpdate{Secrets: &values}
	} else if input.Secrets != nil {
		update = &store.EnableSecretUpdate{Secrets: input.Secrets}
	} else if len(input.AddSecrets) > 0 || len(input.RemoveSecretIndexes) > 0 {
		update = &store.EnableSecretUpdate{AddSecrets: input.AddSecrets, RemoveSecretIndexes: input.RemoveSecretIndexes}
	}
	saved, err := h.store.SaveEnableCredential(r.Context(), input.EnableCredential, update)
	if errors.Is(err, store.ErrInvalidEnableSecrets) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot save enable credential"})
		return
	}
	user := r.Context().Value(userKey{}).(domain.User)
	Audit(r.Context(), h.store, "enable-credential.save", "success", user.Username, saved.ID, "", "enable credential saved")
	status := http.StatusCreated
	if r.Method == http.MethodPut {
		status = http.StatusOK
	}
	writeJSON(w, status, saved)
}

func (h *InventorySourceHandler) deleteEnableCredential(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user := r.Context().Value(userKey{}).(domain.User)
	if err := h.store.DeleteEnableCredentials(r.Context(), []string{id}); err != nil {
		Audit(r.Context(), h.store, "enable-credential.delete", "failed", user.Username, id, "", "enable credential deletion rejected")
		writeDeleteError(w, err, "cannot delete enable credential")
		return
	}
	Audit(r.Context(), h.store, "enable-credential.delete", "success", user.Username, id, "", "enable credential deleted")
	w.WriteHeader(http.StatusNoContent)
}
