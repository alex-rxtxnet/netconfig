package api

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"netconfig/internal/domain"
	"netconfig/internal/security"
	"netconfig/internal/store"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func newSecurityHandlerTest(t *testing.T) (*SecurityHandler, *store.SecurityRepository, []byte) {
	t.Helper()
	db, err := store.Open(context.Background(), "file:"+filepath.Join(t.TempDir(), "security.db"))
	if err != nil {
		t.Fatal(err)
	}
	key := bytes.Repeat([]byte{0x42}, 32)
	check, err := security.CreateKeyCheck(key)
	if err != nil {
		t.Fatal(err)
	}
	repo := store.NewSecurityRepository(db)
	if err := repo.Save(context.Background(), domain.SecuritySettings{Mode: domain.KeyModeManual, KeyCheck: check}); err != nil {
		t.Fatal(err)
	}
	return NewSecurityHandler(repo, store.NewAdminRepository(db), domain.KeyModeManual), repo, key
}

func TestSecurityHandlerDoesNotExposeKeyCheck(t *testing.T) {
	handler, _, _ := newSecurityHandlerTest(t)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/admin/security", nil))
	if recorder.Code != http.StatusOK || strings.Contains(recorder.Body.String(), "key_check") {
		t.Fatalf("response=%d %s", recorder.Code, recorder.Body.String())
	}
	var body map[string]any
	_ = json.Unmarshal(recorder.Body.Bytes(), &body)
	if body["active_mode"] != "manual" || body["state"] != "unlocked" {
		t.Fatalf("unexpected body=%v", body)
	}
}

func TestSecurityHandlerChangesModeOnlyAfterRestart(t *testing.T) {
	handler, repo, _ := newSecurityHandlerTest(t)
	request := httptest.NewRequest(http.MethodPut, "/api/v1/admin/security", bytes.NewBufferString(`{"mode":"file","master_key_file":"/relative"}`)).WithContext(context.WithValue(context.Background(), userKey{}, domain.User{Username: "admin", Role: domain.RoleAdmin}))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("relative path status=%d", recorder.Code)
	}
	settings, _ := repo.Current(context.Background())
	if settings.Mode != domain.KeyModeManual {
		t.Fatal("invalid request changed mode")
	}
	request = httptest.NewRequest(http.MethodPut, "/api/v1/admin/security", bytes.NewBufferString(`{"mode":"file","master_key_file":"/tmp/missing-key"}`)).WithContext(context.WithValue(context.Background(), userKey{}, domain.User{Username: "admin", Role: domain.RoleAdmin}))
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("missing key status=%d", recorder.Code)
	}
}

func TestSecurityHandlerValidatesFutureFileKey(t *testing.T) {
	handler, repo, key := newSecurityHandlerTest(t)
	path := filepath.Join(t.TempDir(), "master-key")
	if err := os.WriteFile(path, []byte(hex.EncodeToString(key)), 0o600); err != nil {
		t.Fatal(err)
	}
	body := `{"mode":"file","master_key_file":` + strconv.Quote(path) + `}`
	request := httptest.NewRequest(http.MethodPut, "/api/v1/admin/security", bytes.NewBufferString(body)).WithContext(context.WithValue(context.Background(), userKey{}, domain.User{Username: "admin", Role: domain.RoleAdmin}))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"restart_required":true`) {
		t.Fatalf("response=%d %s", recorder.Code, recorder.Body.String())
	}
	settings, _ := repo.Current(context.Background())
	if settings.Mode != domain.KeyModeFile || settings.MasterKeyFile != path {
		t.Fatalf("settings=%#v", settings)
	}
}
