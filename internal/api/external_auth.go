package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"netconfig/internal/authldap"
	"netconfig/internal/authradius"
	"netconfig/internal/authtotp"
	"netconfig/internal/domain"
	"netconfig/internal/store"
)

type ExternalAuthHandler struct {
	mux           *http.ServeMux
	repo          *store.ExternalAuthRepository
	users         *store.AuthRepository
	audit         AuditStore
	totp          *authtotp.Service
	ldapListUsers func(context.Context, domain.LDAPConfig) ([]authldap.LDAPIdentity, error)
}

func NewExternalAuthHandler(repo *store.ExternalAuthRepository, users *store.AuthRepository, audit AuditStore, totp *authtotp.Service) *ExternalAuthHandler {
	h := &ExternalAuthHandler{mux: http.NewServeMux(), repo: repo, users: users, audit: audit, totp: totp}
	h.ldapListUsers = func(ctx context.Context, config domain.LDAPConfig) ([]authldap.LDAPIdentity, error) {
		return authldap.NewClient(config).ListUsers(ctx)
	}
	h.mux.HandleFunc("GET /api/v1/admin/auth/policy", h.getPolicy)
	h.mux.HandleFunc("PUT /api/v1/admin/auth/policy", h.putPolicy)
	h.mux.HandleFunc("GET /api/v1/admin/auth/ldap", h.getLDAP)
	h.mux.HandleFunc("POST /api/v1/admin/auth/ldap", h.putLDAP)
	h.mux.HandleFunc("PUT /api/v1/admin/auth/ldap", h.putLDAP)
	h.mux.HandleFunc("PUT /api/v1/admin/auth/ldap/{id}", h.putLDAP)
	h.mux.HandleFunc("DELETE /api/v1/admin/auth/ldap/{id}", h.deleteLDAP)
	h.mux.HandleFunc("POST /api/v1/admin/auth/ldap/check", h.checkLDAP)
	h.mux.HandleFunc("POST /api/v1/admin/auth/ldap/sync", h.syncLDAP)
	h.mux.HandleFunc("GET /api/v1/admin/auth/radius", h.listRADIUS)
	h.mux.HandleFunc("POST /api/v1/admin/auth/radius", h.saveRADIUS)
	h.mux.HandleFunc("PUT /api/v1/admin/auth/radius/{id}", h.saveRADIUS)
	h.mux.HandleFunc("DELETE /api/v1/admin/auth/radius/{id}", h.deleteRADIUS)
	h.mux.HandleFunc("POST /api/v1/admin/auth/radius/{id}/check", h.checkRADIUS)
	h.mux.HandleFunc("DELETE /api/v1/admin/auth/identities/{id}/totp", h.resetTOTP)
	return h
}
func (h *ExternalAuthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}
func (h *ExternalAuthHandler) username(r *http.Request) string {
	if user, ok := r.Context().Value(userKey{}).(domain.User); ok {
		return user.Username
	}
	return "system"
}

func (h *ExternalAuthHandler) getPolicy(w http.ResponseWriter, r *http.Request) {
	value, err := h.repo.LoadPolicy(r.Context())
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "cannot load policy"})
		return
	}
	writeJSON(w, 200, value)
}
func (h *ExternalAuthHandler) putPolicy(w http.ResponseWriter, r *http.Request) {
	var value domain.AuthPolicy
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&value) != nil || !domain.ValidAuthMethodOrder(value.Order) || (!value.LocalEnabled && !value.LDAPEnabled && !value.RADIUSEnabled) {
		writeJSON(w, 400, map[string]string{"error": "invalid authentication policy"})
		return
	}
	if err := h.repo.SavePolicy(r.Context(), value); err != nil {
		writeJSON(w, 500, map[string]string{"error": "cannot save policy"})
		return
	}
	Audit(r.Context(), h.audit, "auth.policy.update", "success", h.username(r), "policy", "", "authentication policy saved")
	writeJSON(w, 200, value)
}
func (h *ExternalAuthHandler) getLDAP(w http.ResponseWriter, r *http.Request) {
	values, err := h.repo.ListLDAP(r.Context(), false)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "cannot load LDAP settings"})
		return
	}
	writeJSON(w, 200, values)
}
func decodeLDAP(r *http.Request) (domain.LDAPConfig, error) {
	var input struct {
		domain.LDAPConfig
		BindPassword string `json:"bind_password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 16384)).Decode(&input); err != nil {
		return domain.LDAPConfig{}, err
	}
	value := input.LDAPConfig
	value.BindPassword = input.BindPassword
	value.Name = strings.TrimSpace(value.Name)
	value.URL = strings.TrimSpace(value.URL)
	value.BaseDN = strings.TrimSpace(value.BaseDN)
	return value, nil
}
func validLDAP(value domain.LDAPConfig) bool {
	return value.Name != "" && value.URL != "" && value.BaseDN != "" && value.DefaultRole.Valid()
}
func (h *ExternalAuthHandler) putLDAP(w http.ResponseWriter, r *http.Request) {
	value, err := decodeLDAP(r)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	if r.Method == http.MethodPost {
		value.ID = uuid.NewString()
	} else if id := r.PathValue("id"); id != "" {
		value.ID = id
	} else {
		value.ID = "default"
	}
	if value.Name == "" {
		value.Name = "LDAP"
	}
	if value.DefaultRole == "" {
		value.DefaultRole = domain.RoleViewer
	}
	if value.URL == "" || value.BaseDN == "" || !value.DefaultRole.Valid() {
		writeJSON(w, 400, map[string]string{"error": "LDAP URL, Base DN and valid default role are required"})
		return
	}
	if err := h.repo.SaveLDAP(r.Context(), value); err != nil {
		writeJSON(w, 500, map[string]string{"error": "cannot save LDAP settings"})
		return
	}
	Audit(r.Context(), h.audit, "auth.ldap.update", "success", h.username(r), value.ID, "", "LDAP settings saved")
	stored, err := h.repo.ListLDAP(r.Context(), false)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "cannot reload LDAP settings"})
		return
	}
	for _, item := range stored {
		if item.ID == value.ID {
			writeJSON(w, 200, item)
			return
		}
	}
	writeJSON(w, 500, map[string]string{"error": "cannot reload LDAP settings"})
}
func (h *ExternalAuthHandler) deleteLDAP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.repo.DeleteLDAP(r.Context(), id); err != nil {
		writeJSON(w, 500, map[string]string{"error": "cannot delete LDAP server"})
		return
	}
	Audit(r.Context(), h.audit, "auth.ldap.delete", "success", h.username(r), id, "", "LDAP server deleted")
	w.WriteHeader(204)
}
func (h *ExternalAuthHandler) checkLDAP(w http.ResponseWriter, r *http.Request) {
	var config domain.LDAPConfig
	var err error
	if r.ContentLength == 0 {
		config, err = h.repo.LoadLDAP(r.Context(), true)
	} else {
		config, err = decodeLDAP(r)
		if err == nil && config.BindPassword == "" && config.ID != "" {
			var saved []domain.LDAPConfig
			saved, err = h.repo.ListLDAP(r.Context(), true)
			for _, item := range saved {
				if item.ID == config.ID {
					config.BindPassword = item.BindPassword
					break
				}
			}
		}
	}
	if err == nil {
		var users []authldap.LDAPIdentity
		users, err = h.ldapListUsers(r.Context(), config)
		if err == nil {
			writeJSON(w, 200, map[string]any{"ok": true, "users": len(users)})
			return
		}
	}
	Audit(r.Context(), h.audit, "auth.ldap.check", "failed", h.username(r), config.ID, "", "LDAP connection failed")
	writeJSON(w, 400, map[string]string{"error": "LDAP connection or query failed"})
}
func (h *ExternalAuthHandler) syncLDAP(w http.ResponseWriter, r *http.Request) {
	configs, err := h.repo.ListLDAP(r.Context(), true)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "cannot load LDAP settings"})
		return
	}
	directory := authldap.MultiDirectory{}
	for _, config := range configs {
		if config.Enabled {
			directory.Directories = append(directory.Directories, authldap.NewClient(config))
		}
	}
	if len(directory.Directories) == 0 {
		writeJSON(w, 400, map[string]string{"error": "no enabled LDAP servers"})
		return
	}
	result, err := authldap.NewSynchronizer(directory, h.users, h.audit).Sync(r.Context())
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "LDAP synchronization failed"})
		return
	}
	writeJSON(w, 200, result)
}
func (h *ExternalAuthHandler) listRADIUS(w http.ResponseWriter, r *http.Request) {
	values, err := h.repo.ListRADIUS(r.Context(), false)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "cannot list RADIUS servers"})
		return
	}
	writeJSON(w, 200, values)
}
func (h *ExternalAuthHandler) saveRADIUS(w http.ResponseWriter, r *http.Request) {
	var input struct {
		domain.RadiusServer
		Secret string `json:"secret"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&input) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	value := input.RadiusServer
	value.Secret = input.Secret
	if r.Method == http.MethodPost {
		value.ID = uuid.NewString()
	} else {
		value.ID = r.PathValue("id")
	}
	value.Name = strings.TrimSpace(value.Name)
	value.Address = strings.TrimSpace(value.Address)
	if value.Name == "" || value.Address == "" || !value.DefaultRole.Valid() {
		writeJSON(w, 400, map[string]string{"error": "name, address and valid default role are required"})
		return
	}
	if err := h.repo.SaveRADIUS(r.Context(), value); err != nil {
		writeJSON(w, 500, map[string]string{"error": "cannot save RADIUS server"})
		return
	}
	Audit(r.Context(), h.audit, "auth.radius.update", "success", h.username(r), value.ID, "", "RADIUS server saved")
	writeJSON(w, 200, domain.RadiusServer{ID: value.ID, Name: value.Name, Enabled: value.Enabled, Address: value.Address, Priority: value.Priority, SecretSet: true, TimeoutSeconds: value.TimeoutSeconds, RoleMap: value.RoleMap, DefaultRole: value.DefaultRole})
}
func (h *ExternalAuthHandler) deleteRADIUS(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.repo.DeleteRADIUS(r.Context(), id); err != nil {
		writeJSON(w, 500, map[string]string{"error": "cannot delete RADIUS server"})
		return
	}
	Audit(r.Context(), h.audit, "auth.radius.delete", "success", h.username(r), id, "", "RADIUS server deleted")
	w.WriteHeader(204)
}
func (h *ExternalAuthHandler) checkRADIUS(w http.ResponseWriter, r *http.Request) {
	servers, err := h.repo.ListRADIUS(r.Context(), true)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "cannot load RADIUS server"})
		return
	}
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	for _, server := range servers {
		if server.ID != r.PathValue("id") {
			continue
		}
		_, _, err = authradius.NewClient(server).Authenticate(r.Context(), input.Username, input.Password)
		if err == nil {
			writeJSON(w, 200, map[string]bool{"ok": true})
			return
		}
		break
	}
	writeJSON(w, 400, map[string]string{"error": "RADIUS authentication failed"})
}
func (h *ExternalAuthHandler) resetTOTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.totp.Reset(r.Context(), id); err != nil {
		writeJSON(w, 500, map[string]string{"error": "cannot reset TOTP"})
		return
	}
	Audit(r.Context(), h.audit, "auth.totp.reset", "success", h.username(r), id, "", "TOTP secret reset")
	w.WriteHeader(204)
}
