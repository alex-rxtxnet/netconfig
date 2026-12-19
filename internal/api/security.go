package api

import (
	"context"
	"encoding/json"
	"net/http"
	"netconfig/internal/domain"
	"netconfig/internal/security"
	"netconfig/internal/store"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type SecurityHandler struct {
	mux        *http.ServeMux
	repo       *store.SecurityRepository
	audit      *store.AdminRepository
	activeMode domain.KeyMode
}

type securityResponse struct {
	Mode              domain.KeyMode `json:"mode"`
	ActiveMode        domain.KeyMode `json:"active_mode"`
	State             string         `json:"state"`
	MasterKeyFile     string         `json:"master_key_file"`
	RestartRequired   bool           `json:"restart_required"`
	FileSourcePresent bool           `json:"file_source_present"`
}

func NewSecurityHandler(repo *store.SecurityRepository, audit *store.AdminRepository, activeMode domain.KeyMode) *SecurityHandler {
	h := &SecurityHandler{mux: http.NewServeMux(), repo: repo, audit: audit, activeMode: activeMode}
	h.mux.HandleFunc("GET /api/v1/admin/security", h.get)
	h.mux.HandleFunc("PUT /api/v1/admin/security", h.put)
	h.mux.HandleFunc("GET /api/v1/security/status", h.status)
	return h
}
func (h *SecurityHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { h.mux.ServeHTTP(w, r) }
func (h *SecurityHandler) status(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"mode": string(h.activeMode), "state": "unlocked"})
}
func (h *SecurityHandler) response(ctxContext context.Context) (securityResponse, error) {
	settings, err := h.repo.Current(ctxContext)
	if err != nil {
		return securityResponse{}, err
	}
	return securityResponse{Mode: settings.Mode, ActiveMode: h.activeMode, State: "unlocked", MasterKeyFile: settings.MasterKeyFile, RestartRequired: settings.Mode != h.activeMode, FileSourcePresent: strings.TrimSpace(os.Getenv("MASTER_KEY_FILE")) != "" || strings.TrimSpace(settings.MasterKeyFile) != ""}, nil
}
func (h *SecurityHandler) get(w http.ResponseWriter, r *http.Request) {
	response, err := h.response(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot load security settings"})
		return
	}
	writeJSON(w, http.StatusOK, response)
}
func (h *SecurityHandler) put(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Mode          domain.KeyMode `json:"mode"`
		MasterKeyFile string         `json:"master_key_file"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil || !input.Mode.Valid() {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid security settings"})
		return
	}
	settings, err := h.repo.Current(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot load security settings"})
		return
	}
	input.MasterKeyFile = strings.TrimSpace(input.MasterKeyFile)
	if input.Mode == domain.KeyModeFile {
		if !filepath.IsAbs(input.MasterKeyFile) || filepath.Clean(input.MasterKeyFile) != input.MasterKeyFile {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "master key file must be an absolute clean path"})
			return
		}
		loaded, loadErr := security.LoadKey(func(key string) string {
			if key == "MASTER_KEY_FILE" {
				return input.MasterKeyFile
			}
			return ""
		}, "")
		if loadErr != nil || security.VerifyKey(loaded.Key, settings.KeyCheck) != nil {
			for index := range loaded.Key {
				loaded.Key[index] = 0
			}
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "master key file could not be verified"})
			return
		}
		for index := range loaded.Key {
			loaded.Key[index] = 0
		}
	}
	settings.Mode = input.Mode
	settings.MasterKeyFile = input.MasterKeyFile
	settings.UpdatedAt = time.Now().UTC()
	settings.UpdatedBy = r.Context().Value(userKey{}).(domain.User).Username
	if err := h.repo.Save(r.Context(), settings); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot save security settings"})
		return
	}
	Audit(r.Context(), h.audit, "security.update", "success", settings.UpdatedBy, "master key mode", "", "restart required")
	response, err := h.response(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot load security settings"})
		return
	}
	writeJSON(w, http.StatusOK, response)
}
