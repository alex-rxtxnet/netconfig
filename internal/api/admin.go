package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"netconfig/internal/domain"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type AdminStore interface {
	AddLog(context.Context, domain.LogEvent) error
	ListLogs(context.Context, string, string, string, string, int, int, string, string) ([]domain.LogEvent, int64, error)
	CurrentSettings(context.Context) (domain.CollectionSettings, error)
	SaveSettings(context.Context, domain.CollectionSettings) error
}
type AuditStore interface {
	AddLog(context.Context, domain.LogEvent) error
}

func Audit(ctx context.Context, store AuditStore, action, result, username, subject, runID, details string) {
	if store == nil {
		return
	}
	_ = store.AddLog(ctx, domain.LogEvent{ID: uuid.NewString(), Time: time.Now().UTC(), Category: "audit", Action: action, Result: result, Username: username, Subject: subject, RunID: runID, Details: details})
}

type AdminHandler struct {
	mux   *http.ServeMux
	store AdminStore
}

func NewAdminHandler(store AdminStore) *AdminHandler {
	h := &AdminHandler{mux: http.NewServeMux(), store: store}
	h.mux.HandleFunc("GET /api/v1/logs", h.logs)
	h.mux.HandleFunc("GET /api/v1/admin/settings", h.getSettings)
	h.mux.HandleFunc("PUT /api/v1/admin/settings", h.putSettings)
	h.mux.HandleFunc("GET /api/v1/ui-config", h.uiConfig)
	return h
}
func (h *AdminHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { h.mux.ServeHTTP(w, r) }
func (h *AdminHandler) logs(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	size, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if size < 1 || size > 100 {
		size = 50
	}
	q := r.URL.Query()
	items, total, err := h.store.ListLogs(r.Context(), q.Get("category"), q.Get("action"), q.Get("result"), q.Get("q"), page, size, q.Get("sort"), q.Get("direction"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot list logs"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": page, "page_size": size})
}
func (h *AdminHandler) getSettings(w http.ResponseWriter, r *http.Request) {
	s, err := h.store.CurrentSettings(r.Context())
	if err != nil {
		s = domain.DefaultCollectionSettings()
	}
	writeJSON(w, http.StatusOK, s)
}

var supportedLanguages = []string{"en", "ru", "de", "es", "zh-CN"}

func (h *AdminHandler) uiConfig(w http.ResponseWriter, r *http.Request) {
	s, err := h.store.CurrentSettings(r.Context())
	if err != nil {
		s = domain.DefaultCollectionSettings()
	}
	writeJSON(w, http.StatusOK, map[string]any{"language": s.Language, "supported_languages": supportedLanguages})
}
func (h *AdminHandler) putSettings(w http.ResponseWriter, r *http.Request) {
	var input struct {
		domain.CollectionSettings
		Language *string `json:"language"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&input) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid collection settings"})
		return
	}
	s := input.CollectionSettings
	if input.Language != nil {
		s.Language = *input.Language
	} else if current, err := h.store.CurrentSettings(r.Context()); err == nil {
		s.Language = current.Language
	} else {
		s.Language = "en"
	}
	if ValidateCollectionSettings(s) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid collection settings"})
		return
	}
	current := r.Context().Value(userKey{}).(domain.User)
	s.UpdatedBy = current.Username
	s.UpdatedAt = time.Now().UTC()
	s.Version = 0
	if err := h.store.SaveSettings(r.Context(), s); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot save settings"})
		return
	}
	Audit(r.Context(), h.store, "settings.update", "success", current.Username, "collection", "", "settings version saved")
	if saved, loadErr := h.store.CurrentSettings(r.Context()); loadErr == nil {
		s = saved
	}
	writeJSON(w, http.StatusOK, s)
}
func ValidateCollectionSettings(s domain.CollectionSettings) error {
	switch s.Language {
	case "en", "ru", "de", "es", "zh-CN":
	default:
		return errors.New("invalid language")
	}
	if s.MaxConcurrent < 1 || s.MaxConcurrent > 100 || s.ConnectTimeout < 1 || s.ConnectTimeout > 300 || s.RunTimeout < 30 || s.RunTimeout > 3600 || s.Retries < 0 || s.Retries > 5 {
		return errors.New("value out of range")
	}
	if t, err := time.Parse("15:04", s.ScheduleTime); err != nil || t.Format("15:04") != s.ScheduleTime {
		return errors.New("invalid schedule time")
	}
	if _, err := time.LoadLocation(s.Timezone); err != nil {
		return errors.New("invalid timezone")
	}
	return nil
}
