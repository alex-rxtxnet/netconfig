package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"netconfig/internal/domain"
	"netconfig/internal/store"

	"gorm.io/gorm"
)

type SourceSynchronizer interface {
	Preview(context.Context, string) (domain.SyncSummary, error)
	Sync(context.Context, string, string) (domain.SyncSummary, error)
	ApplySourceState(context.Context, string, bool) error
}

type CredentialGroupRuntime interface {
	RefreshCredentialGroup(context.Context, string) error
}

type InventorySourceHandler struct {
	mux              *http.ServeMux
	store            *store.InventorySourceRepository
	sync             SourceSynchronizer
	jumpHosts        *store.JumpHostRepository
	credentialGroups CredentialGroupRuntime
}

func (h *InventorySourceHandler) SetJumpHostRepository(repository *store.JumpHostRepository) {
	h.jumpHosts = repository
}

func (h *InventorySourceHandler) SetCredentialGroupRuntime(runtime CredentialGroupRuntime) {
	h.credentialGroups = runtime
}

func NewInventorySourceHandler(repository *store.InventorySourceRepository, synchronizer SourceSynchronizer) *InventorySourceHandler {
	h := &InventorySourceHandler{mux: http.NewServeMux(), store: repository, sync: synchronizer}
	h.mux.HandleFunc("GET /api/v1/admin/inventory-sources", h.list)
	h.mux.HandleFunc("POST /api/v1/admin/inventory-sources", h.create)
	h.mux.HandleFunc("PUT /api/v1/admin/inventory-sources/{id}", h.update)
	h.mux.HandleFunc("DELETE /api/v1/admin/inventory-sources/{id}", h.deleteSource)
	h.mux.HandleFunc("POST /api/v1/admin/inventory-sources/{id}/test", h.preview)
	h.mux.HandleFunc("POST /api/v1/admin/inventory-sources/{id}/preview", h.preview)
	h.mux.HandleFunc("POST /api/v1/admin/inventory-sources/{id}/sync", h.run)
	h.mux.HandleFunc("GET /api/v1/admin/inventory-sources/{id}/runs", h.runs)
	h.mux.HandleFunc("GET /api/v1/admin/inventory-sources/{id}/runs/{run}/errors", h.runErrors)
	h.mux.HandleFunc("GET /api/v1/admin/credential-groups", h.groups)
	h.mux.HandleFunc("POST /api/v1/admin/credential-groups", h.saveGroup)
	h.mux.HandleFunc("PUT /api/v1/admin/credential-groups/{id}", h.saveGroup)
	h.mux.HandleFunc("DELETE /api/v1/admin/credential-groups/{id}", h.deleteCredentialGroup)
	h.mux.HandleFunc("GET /api/v1/admin/enable-credentials", h.enableCredentials)
	h.mux.HandleFunc("POST /api/v1/admin/enable-credentials", h.saveEnableCredential)
	h.mux.HandleFunc("PUT /api/v1/admin/enable-credentials/{id}", h.saveEnableCredential)
	h.mux.HandleFunc("DELETE /api/v1/admin/enable-credentials/{id}", h.deleteEnableCredential)
	h.mux.HandleFunc("GET /api/v1/admin/assignment-rules", h.rules)
	h.mux.HandleFunc("POST /api/v1/admin/assignment-rules", h.saveRule)
	h.mux.HandleFunc("PUT /api/v1/admin/assignment-rules/{id}", h.saveRule)
	h.mux.HandleFunc("DELETE /api/v1/admin/assignment-rules/{id}", h.deleteAssignmentRule)
	return h
}

func (h *InventorySourceHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func writeDeleteError(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "record not found"})
	case errors.Is(err, store.ErrRecordInUse):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	default:
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": fallback})
	}
}

func (h *InventorySourceHandler) deleteSource(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user := r.Context().Value(userKey{}).(domain.User)
	if err := h.store.DeleteSource(r.Context(), id); err != nil {
		Audit(r.Context(), h.store, "inventory-source.delete", "failed", user.Username, id, "", "inventory source deletion rejected")
		writeDeleteError(w, err, "cannot delete source")
		return
	}
	if err := h.sync.ApplySourceState(r.Context(), id, false); err != nil {
		Audit(r.Context(), h.store, "inventory-source.delete", "failed", user.Username, id, "", "source deleted but runtime update failed")
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "source deleted but runtime update failed"})
		return
	}
	Audit(r.Context(), h.store, "inventory-source.delete", "success", user.Username, id, "", "inventory source deleted")
	w.WriteHeader(http.StatusNoContent)
}

func (h *InventorySourceHandler) deleteCredentialGroup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user := r.Context().Value(userKey{}).(domain.User)
	if err := h.store.DeleteCredentialGroup(r.Context(), id); err != nil {
		Audit(r.Context(), h.store, "credential-group.delete", "failed", user.Username, id, "", "credential group deletion rejected")
		writeDeleteError(w, err, "cannot delete credential group")
		return
	}
	Audit(r.Context(), h.store, "credential-group.delete", "success", user.Username, id, "", "credential group deleted")
	w.WriteHeader(http.StatusNoContent)
}

func (h *InventorySourceHandler) deleteAssignmentRule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user := r.Context().Value(userKey{}).(domain.User)
	if err := h.store.DeleteAssignmentRule(r.Context(), id); err != nil {
		Audit(r.Context(), h.store, "assignment-rule.delete", "failed", user.Username, id, "", "assignment rule deletion rejected")
		writeDeleteError(w, err, "cannot delete assignment rule")
		return
	}
	Audit(r.Context(), h.store, "assignment-rule.delete", "success", user.Username, id, "", "assignment rule deleted")
	w.WriteHeader(http.StatusNoContent)
}

type inventorySourceInput struct {
	domain.SourceConfig
	Secret string `json:"secret"`
}

func decodeSource(w http.ResponseWriter, r *http.Request) (inventorySourceInput, bool) {
	var input inventorySourceInput
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 262144)).Decode(&input) != nil {
		return input, false
	}
	return input, validateSource(input.SourceConfig) == nil
}

func validateSource(config domain.SourceConfig) error {
	if !profileID.MatchString(config.ID) || strings.TrimSpace(config.Name) == "" || (config.Type != "csv" && config.Type != "postgresql" && config.Type != "mysql" && config.Type != "sqlite" && config.Type != "netbox") {
		return errors.New("invalid source identity or type")
	}
	if config.Mapping.Hostname == "" || config.Mapping.Address == "" {
		return errors.New("hostname and address mappings are required")
	}
	if config.MissingPolicy != "disable" && config.MissingPolicy != "mark_missing" {
		return errors.New("invalid missing policy")
	}
	if config.ScheduleEnabled {
		if _, err := time.Parse("15:04", config.ScheduleTime); err != nil {
			return errors.New("invalid schedule time")
		}
		if _, err := time.LoadLocation(config.Timezone); err != nil {
			return errors.New("invalid timezone")
		}
	}
	return nil
}

func (h *InventorySourceHandler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListSources(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot list inventory sources"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *InventorySourceHandler) create(w http.ResponseWriter, r *http.Request) {
	input, valid := decodeSource(w, r)
	if !valid {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid inventory source"})
		return
	}
	if _, err := h.store.GetSource(r.Context(), input.ID); err == nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "source id already exists"})
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot check source"})
		return
	}
	h.save(w, r, input, http.StatusCreated)
}

func (h *InventorySourceHandler) update(w http.ResponseWriter, r *http.Request) {
	input, valid := decodeSource(w, r)
	if !valid || input.ID != r.PathValue("id") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid inventory source"})
		return
	}
	if _, err := h.store.GetSource(r.Context(), input.ID); errors.Is(err, gorm.ErrRecordNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "source not found"})
		return
	}
	h.save(w, r, input, http.StatusOK)
}

func (h *InventorySourceHandler) save(w http.ResponseWriter, r *http.Request, input inventorySourceInput, status int) {
	var secret *string
	if input.Secret != "" {
		secret = &input.Secret
	}
	saved, err := h.store.SaveSource(r.Context(), input.SourceConfig, secret)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot save source"})
		return
	}
	if err = h.sync.ApplySourceState(r.Context(), saved.ID, saved.Active); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot apply source state"})
		return
	}
	user := r.Context().Value(userKey{}).(domain.User)
	Audit(r.Context(), h.store, "inventory-source.save", "success", user.Username, saved.ID, "", "inventory source saved")
	writeJSON(w, status, saved)
}

func (h *InventorySourceHandler) preview(w http.ResponseWriter, r *http.Request) {
	summary, err := h.sync.Preview(r.Context(), r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (h *InventorySourceHandler) run(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userKey{}).(domain.User)
	id := r.PathValue("id")
	summary, err := h.sync.Sync(r.Context(), id, user.Username)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (h *InventorySourceHandler) runs(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListSyncRuns(r.Context(), r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot list sync runs"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *InventorySourceHandler) runErrors(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListSyncErrors(r.Context(), r.PathValue("run"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot list sync errors"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *InventorySourceHandler) groups(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListCredentialGroups(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot list credential groups"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *InventorySourceHandler) saveGroup(w http.ResponseWriter, r *http.Request) {
	var input struct {
		domain.CredentialGroup
		Secret string `json:"secret"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&input) != nil || !profileID.MatchString(input.ID) || input.Name == "" || input.Username == "" || (r.Method == http.MethodPut && input.ID != r.PathValue("id")) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid credential group"})
		return
	}
	var password *string
	if input.Secret != "" {
		password = &input.Secret
	}
	saved, err := h.store.SaveCredentialGroup(r.Context(), input.CredentialGroup, password)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot save credential group"})
		return
	}
	if h.credentialGroups != nil {
		if err := h.credentialGroups.RefreshCredentialGroup(r.Context(), saved.ID); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "credential group saved but runtime update failed"})
			return
		}
	}
	status := http.StatusCreated
	if r.Method == http.MethodPut {
		status = http.StatusOK
	}
	writeJSON(w, status, saved)
}

func (h *InventorySourceHandler) rules(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListAssignmentRules(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot list assignment rules"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *InventorySourceHandler) saveRule(w http.ResponseWriter, r *http.Request) {
	var input domain.AssignmentRule
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&input) != nil || !profileID.MatchString(input.ID) || input.Vendor == "" || input.ProfileName == "" || (r.Method == http.MethodPut && input.ID != r.PathValue("id")) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid assignment rule"})
		return
	}
	input.Methods = domain.NormalizeMethods(input.Methods, input.Transport, input.Port)
	if len(input.Methods) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "at least one connection method is required"})
		return
	}
	for index := range input.Methods {
		method := &input.Methods[index]
		if (method.Transport != "ssh" && method.Transport != "telnet" && method.Transport != "ssh-jump") || method.Port < 1 || method.Port > 65535 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid connection method"})
			return
		}
		if method.Transport != "ssh-jump" {
			method.JumpHostID = ""
			continue
		}
		if method.JumpHostID == "" || h.jumpHosts == nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "jump host is required for ssh-jump"})
			return
		}
		if _, err := h.jumpHosts.GetJumpHost(r.Context(), method.JumpHostID); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "selected jump host does not exist"})
			return
		}
	}
	input.Transport, input.Port = input.Methods[0].Transport, input.Methods[0].Port
	saved, err := h.store.SaveAssignmentRule(r.Context(), input)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot save assignment rule"})
		return
	}
	status := http.StatusCreated
	if r.Method == http.MethodPut {
		status = http.StatusOK
	}
	writeJSON(w, status, saved)
}
