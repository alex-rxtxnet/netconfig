package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"netconfig/internal/authldap"
	"netconfig/internal/domain"
	"netconfig/internal/secret"
	"netconfig/internal/store"
)

func TestExternalAuthAcceptsSecretsWithoutReturningThem(t *testing.T) {
	db, err := store.Open(context.Background(), fmt.Sprintf("file:external-api-%s?mode=memory&cache=shared", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repo := store.NewExternalAuthRepository(db, cipher)
	handler := NewExternalAuthHandler(repo, store.NewAuthRepository(db), nil, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPut, "/api/v1/admin/auth/ldap", strings.NewReader(`{"enabled":true,"url":"ldap://127.0.0.1","base_dn":"dc=test","bind_password":"ldap-secret","default_role":"viewer"}`)))
	if response.Code != 200 {
		t.Fatalf("save LDAP: %d %s", response.Code, response.Body.String())
	}
	config, err := repo.LoadLDAP(context.Background(), true)
	if err != nil || config.BindPassword != "ldap-secret" {
		t.Fatalf("LDAP secret was not saved: %v", err)
	}
	if strings.Contains(response.Body.String(), "ldap-secret") {
		t.Fatal("LDAP secret returned")
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/admin/auth/radius", strings.NewReader(`{"name":"one","address":"127.0.0.1:1812","secret":"radius-secret","default_role":"viewer"}`)))
	if response.Code != 200 {
		t.Fatalf("save RADIUS: %d %s", response.Code, response.Body.String())
	}
	servers, err := repo.ListRADIUS(context.Background(), true)
	if err != nil || len(servers) != 1 || servers[0].Secret != "radius-secret" {
		t.Fatalf("RADIUS secret was not saved: %+v %v", servers, err)
	}
	if strings.Contains(response.Body.String(), "radius-secret") {
		t.Fatal("RADIUS secret returned")
	}
}

func TestLDAPCheckUsesUnsavedFormAndPreservesStoredPassword(t *testing.T) {
	db, err := store.Open(context.Background(), fmt.Sprintf("file:external-api-%s?mode=memory&cache=shared", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repo := store.NewExternalAuthRepository(db, cipher)
	if err := repo.SaveLDAP(context.Background(), domain.LDAPConfig{ID: "default", Name: "Saved", URL: "ldap://old", BaseDN: "dc=old", BindPassword: "stored-secret", DefaultRole: domain.RoleViewer}); err != nil {
		t.Fatal(err)
	}
	handler := NewExternalAuthHandler(repo, store.NewAuthRepository(db), nil, nil)
	var checked domain.LDAPConfig
	handler.ldapListUsers = func(_ context.Context, config domain.LDAPConfig) ([]authldap.LDAPIdentity, error) {
		checked = config
		return []authldap.LDAPIdentity{{Username: "one"}, {Username: "two"}}, nil
	}
	body := `{"id":"default","name":"Unsaved","enabled":true,"url":"ldaps://new:636","base_dn":"dc=new","bind_password":"","insecure_skip_verify":true,"default_role":"viewer"}`
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/admin/auth/ldap/check", strings.NewReader(body)))
	if response.Code != 200 || !strings.Contains(response.Body.String(), `"users":2`) {
		t.Fatalf("check: %d %s", response.Code, response.Body.String())
	}
	if checked.URL != "ldaps://new:636" || checked.BaseDN != "dc=new" || !checked.InsecureSkipVerify {
		t.Fatalf("saved config used: %+v", checked)
	}
	if checked.BindPassword != "stored-secret" {
		t.Fatalf("stored password not reused: %+v", checked)
	}
	stored, err := repo.LoadLDAP(context.Background(), true)
	if err != nil || stored.URL != "ldap://old" {
		t.Fatalf("check modified saved settings: %+v %v", stored, err)
	}
}

func TestLDAPCollectionCreatesUpdatesAndDeletesServers(t *testing.T) {
	db, err := store.Open(context.Background(), fmt.Sprintf("file:external-api-%s?mode=memory&cache=shared", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repo := store.NewExternalAuthRepository(db, cipher)
	if err := repo.SaveLDAP(context.Background(), domain.LDAPConfig{ID: "default", Name: "Existing", URL: "ldap://old", BaseDN: "dc=old", BindPassword: "secret", Priority: 20, DefaultRole: domain.RoleViewer}); err != nil {
		t.Fatal(err)
	}
	handler := NewExternalAuthHandler(repo, store.NewAuthRepository(db), nil, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/admin/auth/ldap", nil))
	if response.Code != 200 || !strings.HasPrefix(strings.TrimSpace(response.Body.String()), "[") || !strings.Contains(response.Body.String(), "Existing") {
		t.Fatalf("list: %d %s", response.Code, response.Body.String())
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/admin/auth/ldap", strings.NewReader(`{"name":"Secure","enabled":true,"url":"ldaps://new","base_dn":"dc=new","priority":10,"default_role":"viewer"}`)))
	if response.Code != 200 {
		t.Fatalf("create: %d %s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), `"bind_password_set":true`) {
		t.Fatalf("empty password marked as saved: %s", response.Body.String())
	}
	servers, err := repo.ListLDAP(context.Background(), false)
	if err != nil || len(servers) != 2 || servers[0].Name != "Secure" || servers[0].ID == "default" {
		t.Fatalf("servers: %+v %v", servers, err)
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodDelete, "/api/v1/admin/auth/ldap/"+servers[0].ID, nil))
	if response.Code != 204 {
		t.Fatalf("delete: %d %s", response.Code, response.Body.String())
	}
	servers, _ = repo.ListLDAP(context.Background(), false)
	if len(servers) != 1 || servers[0].ID != "default" {
		t.Fatalf("existing server lost: %+v", servers)
	}
}

func TestLDAPRejectsOversizedBodyWithoutPanic(t *testing.T) {
	db, err := store.Open(context.Background(), fmt.Sprintf("file:external-api-%s?mode=memory&cache=shared", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	handler := NewExternalAuthHandler(store.NewExternalAuthRepository(db, cipher), store.NewAuthRepository(db), nil, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/admin/auth/ldap/check", strings.NewReader(`{"url":"`+strings.Repeat("x", 20000)+`"}`)))
	if response.Code != 400 {
		t.Fatalf("status = %d", response.Code)
	}
}
