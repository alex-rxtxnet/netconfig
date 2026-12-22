package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"netconfig/internal/auth"
	"netconfig/internal/authflow"
	"netconfig/internal/authtotp"
	"netconfig/internal/domain"
	"netconfig/internal/store"
	"strings"
	"time"

	"github.com/google/uuid"
)

const sessionCookie = "netconfig_session"
const sessionLifetime = 12 * time.Hour

type AuthStore interface {
	CreateUser(context.Context, domain.User) error
	UserByUsername(context.Context, string) (domain.User, error)
	UserByID(context.Context, string) (domain.User, error)
	ListUsers(context.Context) ([]domain.User, error)
	UpdateUser(context.Context, domain.User) error
	DeleteUser(context.Context, string) error
	ActiveAdmins(context.Context) (int64, error)
	CreateSession(context.Context, domain.Session) error
	SessionByToken(context.Context, string) (domain.Session, error)
	RevokeSession(context.Context, string, time.Time) error
	RevokeUserSessions(context.Context, string, time.Time) error
}

type AuthHandler struct {
	mux      *http.ServeMux
	users    AuthStore
	audit    AuditStore
	flow     *authflow.Service
	totp     *authtotp.Service
	external *store.ExternalAuthRepository
}

func (h *AuthHandler) SetAudit(store AuditStore) { h.audit = store }
func (h *AuthHandler) SetExternalAuth(flow *authflow.Service, totp *authtotp.Service, external *store.ExternalAuthRepository) {
	h.flow, h.totp, h.external = flow, totp, external
}

func NewAuthHandler(users AuthStore) *AuthHandler {
	h := &AuthHandler{mux: http.NewServeMux(), users: users}
	h.mux.HandleFunc("POST /api/v1/auth/login", h.login)
	h.mux.HandleFunc("POST /api/v1/auth/totp/verify", h.verifyTOTP)
	h.mux.HandleFunc("POST /api/v1/auth/logout", h.logout)
	h.mux.HandleFunc("GET /api/v1/auth/me", h.require(h.me, domain.RoleViewer))
	h.mux.HandleFunc("GET /api/v1/admin/users", h.require(h.listUsers, domain.RoleAdmin))
	h.mux.HandleFunc("POST /api/v1/admin/users", h.createUser)
	h.mux.HandleFunc("PATCH /api/v1/admin/users/{id}", h.require(h.updateUser, domain.RoleAdmin))
	h.mux.HandleFunc("DELETE /api/v1/admin/users/{id}", h.require(h.deleteUser, domain.RoleAdmin))
	return h
}
func (h *AuthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { h.mux.ServeHTTP(w, r) }
func (h *AuthHandler) Authenticate(next http.Handler, minimum domain.Role) http.Handler {
	return h.require(func(w http.ResponseWriter, r *http.Request) { next.ServeHTTP(w, r) }, minimum)
}
func (h *AuthHandler) require(next http.HandlerFunc, minimum domain.Role) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !sameOrigin(r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "invalid origin"})
			return
		}
		user, _, ok := h.user(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication required"})
			return
		}
		if !roleAtLeast(user.Role, minimum) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient role"})
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	}
}

type userKey struct{}

func roleAtLeast(actual, minimum domain.Role) bool {
	level := map[domain.Role]int{domain.RoleViewer: 1, domain.RoleOperator: 2, domain.RoleAdmin: 3}
	return level[actual] >= level[minimum] && level[minimum] > 0
}
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	return origin == "" || origin == "http://"+r.Host || origin == "https://"+r.Host
}
func (h *AuthHandler) user(r *http.Request) (domain.User, domain.Session, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return domain.User{}, domain.Session{}, false
	}
	hash := hashToken(cookie.Value)
	session, err := h.users.SessionByToken(r.Context(), hash)
	if err != nil || session.RevokedAt != nil || !session.ExpiresAt.After(time.Now()) {
		return domain.User{}, domain.Session{}, false
	}
	user, err := h.users.UserByID(r.Context(), session.UserID)
	if err != nil && h.external != nil {
		identity, identityErr := h.external.IdentityByID(r.Context(), session.UserID, false)
		if identityErr == nil && identity.Source == domain.AuthSourceRADIUS {
			return domain.User{ID: identity.ID, Username: identity.Username, Role: identity.Role, Active: true, Source: identity.Source, CreatedAt: identity.CreatedAt}, session, true
		}
	}
	return user, session, err == nil && user.Active
}
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func (h *AuthHandler) cookie(r *http.Request, token string, expires time.Time) *http.Cookie {
	forwardedProto := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0])
	secure := r.TLS != nil || strings.EqualFold(forwardedProto, "https")
	return &http.Cookie{Name: sessionCookie, Value: token, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode, Expires: expires, MaxAge: int(time.Until(expires).Seconds())}
}
func (h *AuthHandler) login(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "invalid origin"})
		return
	}
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	if h.flow != nil {
		result, err := h.flow.Login(r.Context(), input.Username, input.Password)
		if err != nil {
			Audit(r.Context(), h.audit, "auth.login", "failed", strings.TrimSpace(input.Username), "", "", "invalid credentials")
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid username or password"})
			return
		}
		if result.TOTPRequired {
			writeJSON(w, http.StatusOK, map[string]any{"totp_required": true, "challenge_token": result.ChallengeToken, "enrollment_required": result.EnrollmentRequired, "secret": result.Secret, "provisioning_uri": result.ProvisioningURI, "qr_code": result.QRCode})
			return
		}
		h.completeLogin(w, r, result.Principal)
		return
	}
	user, err := h.users.UserByUsername(r.Context(), strings.TrimSpace(input.Username))
	if err != nil || !user.Active || auth.VerifyPassword(user.PasswordHash, input.Password) != nil {
		Audit(r.Context(), h.audit, "auth.login", "failed", strings.TrimSpace(input.Username), "", "", "invalid credentials")
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid username or password"})
		return
	}
	h.completeLogin(w, r, authtotp.Principal{ID: user.ID, Username: user.Username, Role: user.Role, Source: domain.AuthSourceLocal})
}

func (h *AuthHandler) completeLogin(w http.ResponseWriter, r *http.Request, principal authtotp.Principal) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "session error"})
		return
	}
	token := hex.EncodeToString(raw)
	now := time.Now()
	session := domain.Session{ID: uuid.NewString(), TokenHash: hashToken(token), UserID: principal.ID, CreatedAt: now, ExpiresAt: now.Add(sessionLifetime)}
	if err := h.users.CreateSession(r.Context(), session); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "session error"})
		return
	}
	http.SetCookie(w, h.cookie(r, token, session.ExpiresAt))
	Audit(r.Context(), h.audit, "auth.login", "success", principal.Username, principal.ID, "", string(principal.Source)+" authentication")
	writeJSON(w, http.StatusOK, domain.User{ID: principal.ID, Username: principal.Username, Role: principal.Role, Active: true, Source: principal.Source})
}

func (h *AuthHandler) verifyTOTP(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "invalid origin"})
		return
	}
	if h.totp == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "TOTP is not configured"})
		return
	}
	var input struct {
		Token string `json:"challenge_token"`
		Code  string `json:"code"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	principal, err := h.totp.Verify(r.Context(), input.Token, input.Code)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or expired code"})
		return
	}
	h.completeLogin(w, r, principal)
}
func (h *AuthHandler) logout(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "invalid origin"})
		return
	}
	current, session, ok := h.user(r)
	if ok {
		_ = h.users.RevokeSession(r.Context(), session.ID, time.Now())
		Audit(r.Context(), h.audit, "auth.logout", "success", current.Username, current.ID, "", "session revoked")
	}
	http.SetCookie(w, h.cookie(r, "", time.Unix(1, 0)))
	w.WriteHeader(http.StatusNoContent)
}
func (h *AuthHandler) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, r.Context().Value(userKey{}).(domain.User))
}
func (h *AuthHandler) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.users.ListUsers(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot list users"})
		return
	}
	writeJSON(w, http.StatusOK, users)
}

type userInput struct {
	Username string      `json:"username"`
	Password string      `json:"password"`
	Role     domain.Role `json:"role"`
}

func (h *AuthHandler) createUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !sameOrigin(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "invalid origin"})
		return
	}
	var input userInput
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&input) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	input.Username = strings.TrimSpace(input.Username)
	if len(input.Username) < 2 || len(input.Username) > 64 || !input.Role.Valid() {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid username or role"})
		return
	}
	if users, err := h.users.ListUsers(r.Context()); err != nil || len(users) > 0 {
		if _, _, ok := h.user(r); !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication required"})
			return
		}
		current, _, _ := h.user(r)
		if current.Role != domain.RoleAdmin {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient role"})
			return
		}
	}
	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	user := domain.User{ID: uuid.NewString(), Username: input.Username, PasswordHash: hash, Role: input.Role, Active: true, CreatedAt: time.Now()}
	if err = h.users.CreateUser(r.Context(), user); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "user already exists"})
		return
	}
	username := "system"
	if current, _, ok := h.user(r); ok {
		username = current.Username
	}
	Audit(r.Context(), h.audit, "user.create", "success", username, user.Username, "", "role="+string(user.Role))
	writeJSON(w, http.StatusCreated, user)
}
func (h *AuthHandler) updateUser(w http.ResponseWriter, r *http.Request) {
	user, err := h.users.UserByID(r.Context(), r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}
	var input struct {
		Active   *bool        `json:"active"`
		Role     *domain.Role `json:"role"`
		Password string       `json:"password"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&input) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	if input.Role != nil {
		if !input.Role.Valid() {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid role"})
			return
		}
		user.Role = *input.Role
	}
	if input.Active != nil {
		user.Active = *input.Active
	}
	if user.Role != domain.RoleAdmin || !user.Active {
		if old, _ := h.users.UserByID(r.Context(), user.ID); old.Role == domain.RoleAdmin && old.Active {
			count, _ := h.users.ActiveAdmins(r.Context())
			if count <= 1 {
				writeJSON(w, http.StatusConflict, map[string]string{"error": "last active administrator required"})
				return
			}
		}
	}
	if input.Password != "" {
		user.PasswordHash, err = auth.HashPassword(input.Password)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
	}
	if err = h.users.UpdateUser(r.Context(), user); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot update user"})
		return
	}
	if !user.Active || input.Password != "" {
		_ = h.users.RevokeUserSessions(r.Context(), user.ID, time.Now())
	}
	current := r.Context().Value(userKey{}).(domain.User)
	Audit(r.Context(), h.audit, "user.update", "success", current.Username, user.Username, "", "user settings changed")
	writeJSON(w, http.StatusOK, user)
}

func (h *AuthHandler) deleteUser(w http.ResponseWriter, r *http.Request) {
	current := r.Context().Value(userKey{}).(domain.User)
	id := r.PathValue("id")
	if current.ID == id {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "cannot delete current user"})
		return
	}
	user, err := h.users.UserByID(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}
	if user.Active && user.Role == domain.RoleAdmin {
		count, countErr := h.users.ActiveAdmins(r.Context())
		if countErr != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot check administrators"})
			return
		}
		if count <= 1 {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "last active administrator required"})
			return
		}
	}
	if err = h.users.DeleteUser(r.Context(), id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot delete user"})
		return
	}
	Audit(r.Context(), h.audit, "user.delete", "success", current.Username, user.Username, "", "user and sessions deleted")
	w.WriteHeader(http.StatusNoContent)
}

var ErrAuthRequired = errors.New("authentication required")
