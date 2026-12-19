package api

import (
	"context"
	"encoding/json"
	"net/http"
	"netconfig/internal/collector"
	"netconfig/internal/domain"
	"netconfig/internal/outputparse"
	"netconfig/internal/profile"
	"netconfig/internal/sanitize"
	"netconfig/internal/store"
	"netconfig/internal/transport"
	"regexp"
	"time"
)

type ProfileRecord = store.ProfileRecord
type ProfileStore interface {
	ListProfiles(context.Context) ([]ProfileRecord, error)
	SaveProfile(context.Context, string, string, string, bool) (ProfileRecord, error)
	DeleteProfile(context.Context, string) error
}
type ProfileRuntime interface {
	UpdateProfile(string, domain.Profile)
	RemoveProfile(string)
	DeviceTarget(string) (domain.Device, transport.Target, bool)
}
type ProfileTargetResolver func(context.Context, string, domain.Profile) (transport.Target, error)
type ProfileTargetRefresher func(context.Context, string) error

type ProfileHandler struct {
	mux            *http.ServeMux
	store          ProfileStore
	runtime        ProfileRuntime
	collector      Collector
	devices        map[string]domain.Device
	targets        map[string]transport.Target
	dialer         transport.Dialer
	rules          []sanitize.Rule
	resolveTarget  ProfileTargetResolver
	refreshTargets ProfileTargetRefresher
}

func NewProfileHandler(store ProfileStore, runtime ProfileRuntime, dialer transport.Dialer, devices map[string]domain.Device, targets map[string]transport.Target, rules []sanitize.Rule) *ProfileHandler {
	h := &ProfileHandler{mux: http.NewServeMux(), store: store, runtime: runtime, dialer: dialer, devices: devices, targets: targets, rules: rules}
	h.mux.HandleFunc("GET /api/v1/admin/profiles", h.list)
	h.mux.HandleFunc("POST /api/v1/admin/profiles", h.create)
	h.mux.HandleFunc("PUT /api/v1/admin/profiles/{id}", h.update)
	h.mux.HandleFunc("DELETE /api/v1/admin/profiles/{id}", h.delete)
	h.mux.HandleFunc("POST /api/v1/admin/profiles/test", h.test)
	return h
}

func (h *ProfileHandler) SetTargetResolver(resolver ProfileTargetResolver) {
	h.resolveTarget = resolver
}

func (h *ProfileHandler) SetTargetRefresher(refresher ProfileTargetRefresher) {
	h.refreshTargets = refresher
}

func (h *ProfileHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { h.mux.ServeHTTP(w, r) }
func (h *ProfileHandler) delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user := r.Context().Value(userKey{}).(domain.User)
	if err := h.store.DeleteProfile(r.Context(), id); err != nil {
		Audit(r.Context(), h.auditStore(), "profile.delete", "failed", user.Username, id, "", "profile deletion rejected")
		writeDeleteError(w, err, "cannot delete profile")
		return
	}
	h.runtime.RemoveProfile(id)
	Audit(r.Context(), h.auditStore(), "profile.delete", "success", user.Username, id, "", "profile deactivated")
	w.WriteHeader(http.StatusNoContent)
}
func (h *ProfileHandler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListProfiles(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot list profiles"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

var profileID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,63}$`)

func (h *ProfileHandler) create(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID, YAML string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 262144)).Decode(&in) != nil || !profileID.MatchString(in.ID) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid profile id or yaml"})
		return
	}
	h.save(w, r, in.ID, in.YAML)
}
func (h *ProfileHandler) update(w http.ResponseWriter, r *http.Request) {
	var in struct {
		YAML string `json:"yaml"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 262144)).Decode(&in) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid yaml"})
		return
	}
	h.save(w, r, r.PathValue("id"), in.YAML)
}
func (h *ProfileHandler) save(w http.ResponseWriter, r *http.Request, id, yaml string) {
	parsed, err := profile.Parse([]byte(yaml))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	user := r.Context().Value(userKey{}).(domain.User)
	record, err := h.store.SaveProfile(r.Context(), id, yaml, user.Username, true)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "cannot save profile"})
		return
	}
	h.runtime.UpdateProfile(id, parsed)
	if h.refreshTargets != nil {
		if err := h.refreshTargets(r.Context(), id); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "profile saved but device connections were not refreshed"})
			return
		}
	}
	Audit(r.Context(), h.auditStore(), "profile.save", "success", user.Username, id, "", "profile version saved")
	writeJSON(w, http.StatusOK, record)
}
func (h *ProfileHandler) auditStore() AuditStore {
	if s, ok := h.store.(AuditStore); ok {
		return s
	}
	return nil
}
func (h *ProfileHandler) test(w http.ResponseWriter, r *http.Request) {
	var in struct {
		DeviceID string `json:"device_id"`
		YAML     string `json:"yaml"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 262144)).Decode(&in) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	parsed, err := profile.Parse([]byte(in.YAML))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	device, target, ok := h.runtime.DeviceTarget(in.DeviceID)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "device not found"})
		return
	}
	if h.resolveTarget != nil {
		target, err = h.resolveTarget(r.Context(), in.DeviceID, parsed)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot resolve device credentials"})
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	run, err := (&collector.Collector{Dialer: h.dialer}).Collect(ctx, device, parsed, in.DeviceID, target)
	_ = err
	previews := make([]profileTestResult, len(run.Results))
	for i := range run.Results {
		previews[i].CommandResult = run.Results[i]
		if run.Results[i].Status == domain.CommandSuccess {
			masked, maskErr := sanitize.Mask(string(sanitize.Clean(run.Results[i].Data)), append(append([]sanitize.Rule{}, h.rules...), parsed.Replacements...))
			if maskErr != nil {
				run.Results[i].Status = domain.CommandFailed
				run.Results[i].ErrorCode = "sanitize_failed"
				previews[i].CommandResult = run.Results[i]
			} else {
				if parser := profileCommandParser(parsed, run.Results[i].CommandID); parser != nil && parser.Enabled {
					parsedResult := outputparse.Parse(masked, *parser)
					run.Results[i].ParserStatus = parsedResult.Status
					run.Results[i].ParserRowCount = parsedResult.RowCount
					if parsedResult.Error != nil {
						run.Results[i].ParserErrorCode = parsedResult.Error.Code
						run.Results[i].ParserErrorMessage = parsedResult.Error.Message
					}
					previews[i].CommandResult = run.Results[i]
					previews[i].Parsed = &parsedResult
					if len(parsedResult.Rows) > 200 {
						parsedResult.Rows = parsedResult.Rows[:200]
						previews[i].ParsedPreviewLimited = true
					}
				}
				if len(masked) > 262144 {
					masked = masked[:262144]
				}
				run.Results[i].Data = []byte(masked)
				previews[i].Data = []byte(masked)
			}
		}
	}
	user := r.Context().Value(userKey{}).(domain.User)
	auditResult := "success"
	if run.Status != domain.RunSuccess && run.Status != domain.RunUnchanged {
		auditResult = "failed"
	}
	Audit(r.Context(), h.auditStore(), "profile.test", auditResult, user.Username, device.ID, "", "profile validation")
	response := struct {
		domain.Run
		Results []profileTestResult `json:"results"`
	}{Run: run, Results: previews}
	response.Run.Results = run.Results
	writeJSON(w, http.StatusOK, response)
}

type profileTestResult struct {
	domain.CommandResult
	Data                 []byte              `json:"data,omitempty"`
	Parsed               *outputparse.Result `json:"parsed,omitempty"`
	ParsedPreviewLimited bool                `json:"parsed_preview_limited,omitempty"`
}

func profileCommandParser(profile domain.Profile, commandID string) *outputparse.Config {
	for _, command := range profile.Commands {
		if command.ID == commandID {
			return command.Parser
		}
	}
	return nil
}
