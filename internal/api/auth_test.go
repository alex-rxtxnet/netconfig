package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"netconfig/internal/domain"
	"strings"
	"testing"
	"time"
)

type authStore struct {
	users    map[string]domain.User
	sessions map[string]domain.Session
}

func (s *authStore) CreateUser(_ context.Context, u domain.User) error { s.users[u.ID] = u; return nil }
func (s *authStore) UserByUsername(_ context.Context, name string) (domain.User, error) {
	for _, u := range s.users {
		if u.Username == name {
			return u, nil
		}
	}
	return domain.User{}, errors.New("not found")
}
func (s *authStore) UserByID(_ context.Context, id string) (domain.User, error) {
	u, ok := s.users[id]
	if !ok {
		return u, errors.New("not found")
	}
	return u, nil
}
func (s *authStore) ListUsers(context.Context) ([]domain.User, error) {
	var result []domain.User
	for _, u := range s.users {
		result = append(result, u)
	}
	return result, nil
}
func (s *authStore) UpdateUser(_ context.Context, u domain.User) error { s.users[u.ID] = u; return nil }
func (s *authStore) DeleteUser(_ context.Context, id string) error {
	delete(s.users, id)
	for key, session := range s.sessions {
		if session.UserID == id {
			delete(s.sessions, key)
		}
	}
	return nil
}
func (s *authStore) ActiveAdmins(context.Context) (int64, error) {
	var n int64
	for _, u := range s.users {
		if u.Active && u.Role == domain.RoleAdmin {
			n++
		}
	}
	return n, nil
}
func (s *authStore) CreateSession(_ context.Context, v domain.Session) error {
	s.sessions[v.TokenHash] = v
	return nil
}
func (s *authStore) SessionByToken(_ context.Context, hash string) (domain.Session, error) {
	v, ok := s.sessions[hash]
	if !ok {
		return v, errors.New("not found")
	}
	return v, nil
}
func (s *authStore) RevokeSession(_ context.Context, id string, at time.Time) error {
	for k, v := range s.sessions {
		if v.ID == id {
			v.RevokedAt = &at
			s.sessions[k] = v
		}
	}
	return nil
}
func (s *authStore) RevokeUserSessions(_ context.Context, userID string, at time.Time) error {
	for k, v := range s.sessions {
		if v.UserID == userID {
			v.RevokedAt = &at
			s.sessions[k] = v
		}
	}
	return nil
}

func TestAuthLifecycleAndRoles(t *testing.T) {
	handler := NewAuthHandler(&authStore{users: map[string]domain.User{}, sessions: map[string]domain.Session{}})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", strings.NewReader(`{"username":"admin","password":"very-long-test-password","role":"admin"}`)))
	if response.Code != http.StatusCreated {
		t.Fatalf("bootstrap: %d %s", response.Code, response.Body.String())
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"username":"admin","password":"very-long-test-password"}`)))
	if response.Code != http.StatusOK {
		t.Fatalf("login: %d %s", response.Code, response.Body.String())
	}
	cookie := response.Result().Cookies()[0]
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatal("unsafe cookie")
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	request.AddCookie(cookie)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || strings.Contains(response.Body.String(), "password") {
		t.Fatalf("me: %d %s", response.Code, response.Body.String())
	}
	request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	request.AddCookie(cookie)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("logout: %d", response.Code)
	}
	request = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	request.AddCookie(cookie)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session: %d", response.Code)
	}
}

func TestDeleteUserRemovesOtherAccountButNotCurrentAdmin(t *testing.T) {
	store := &authStore{users: map[string]domain.User{}, sessions: map[string]domain.Session{}}
	handler := NewAuthHandler(store)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", strings.NewReader(`{"username":"admin","password":"very-long-test-password","role":"admin"}`)))
	var admin domain.User
	_ = json.NewDecoder(response.Body).Decode(&admin)
	viewer := domain.User{ID: "viewer-id", Username: "viewer", Role: domain.RoleViewer, Active: true}
	store.users[viewer.ID] = viewer
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"username":"admin","password":"very-long-test-password"}`)))
	cookie := response.Result().Cookies()[0]

	request := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/users/"+viewer.ID, nil)
	request.AddCookie(cookie)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("delete other user: %d %s", response.Code, response.Body.String())
	}
	if _, err := store.UserByID(context.Background(), viewer.ID); err == nil {
		t.Fatal("deleted user still exists")
	}

	request = httptest.NewRequest(http.MethodDelete, "/api/v1/admin/users/"+admin.ID, nil)
	request.AddCookie(cookie)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusConflict {
		t.Fatalf("delete current admin: %d %s", response.Code, response.Body.String())
	}
}

func TestUserAdminRequiresAdminAndProtectsLastAdmin(t *testing.T) {
	handler := NewAuthHandler(&authStore{users: map[string]domain.User{}, sessions: map[string]domain.Session{}})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/admin/users", strings.NewReader(`{"username":"admin","password":"very-long-test-password","role":"admin"}`)))
	var admin domain.User
	_ = json.NewDecoder(response.Body).Decode(&admin)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/admin/users", nil))
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous users: %d", response.Code)
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"username":"admin","password":"very-long-test-password"}`)))
	cookie := response.Result().Cookies()[0]
	body, _ := json.Marshal(map[string]any{"active": false})
	request := httptest.NewRequest(http.MethodPatch, "/api/v1/admin/users/"+admin.ID, bytes.NewReader(body))
	request.AddCookie(cookie)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusConflict {
		t.Fatalf("last admin: %d %s", response.Code, response.Body.String())
	}
}

func TestSessionCookieSecureFollowsRequestScheme(t *testing.T) {
	handler := NewAuthHandler(&authStore{users: map[string]domain.User{}, sessions: map[string]domain.Session{}})
	tests := []struct {
		name       string
		target     string
		forwarded  string
		wantSecure bool
	}{
		{name: "direct HTTP", target: "http://netconfig.test/login"},
		{name: "direct HTTPS", target: "https://netconfig.test/login", wantSecure: true},
		{name: "HTTPS proxy", target: "http://netconfig.test/login", forwarded: "https", wantSecure: true},
		{name: "HTTPS proxy list", target: "http://netconfig.test/login", forwarded: " HTTPS, http", wantSecure: true},
		{name: "HTTP proxy", target: "http://netconfig.test/login", forwarded: "http"},
		{name: "unknown scheme", target: "http://netconfig.test/login", forwarded: "javascript"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, test.target, nil)
			if test.forwarded != "" {
				request.Header.Set("X-Forwarded-Proto", test.forwarded)
			}
			cookie := handler.cookie(request, "token", time.Now().Add(time.Hour))
			if cookie.Secure != test.wantSecure {
				t.Fatalf("Secure=%v, want %v", cookie.Secure, test.wantSecure)
			}
			if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" {
				t.Fatal("existing cookie protections changed")
			}
		})
	}
}
