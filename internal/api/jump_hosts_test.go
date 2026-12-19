package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"netconfig/internal/secret"
	"netconfig/internal/store"
	"netconfig/internal/transport"
)

type fakeJumpHostChecker struct{ err error }

func (f fakeJumpHostChecker) CheckJumpHost(context.Context, transport.JumpHostTarget) error {
	return f.err
}

const jumpHostBody = `{"id":"lab-jump","name":"Lab","address":"127.0.0.1","port":22,"username":"jump","auth_method":"password","host_key_policy":"insecure","timeout_seconds":20,"password":"jump-secret"}`

func TestJumpHostAPIHidesSecretsAndAudits(t *testing.T) {
	db, err := store.Open(t.Context(), "file:api_jump_hosts?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	repo := store.NewJumpHostRepository(db, cipher)
	admin := store.NewAdminRepository(db)
	handler := NewJumpHostHandler(repo, fakeJumpHostChecker{}, admin)
	response := inventoryRequest(handler, http.MethodPost, "/api/v1/admin/jump-hosts", jumpHostBody)
	if response.Code != http.StatusCreated || strings.Contains(response.Body.String(), "jump-secret") || !strings.Contains(response.Body.String(), `"password_set":true`) {
		t.Fatalf("create: %d %s", response.Code, response.Body.String())
	}
	response = inventoryRequest(handler, http.MethodPut, "/api/v1/admin/jump-hosts/lab-jump", strings.Replace(jumpHostBody, `"password":"jump-secret"`, `"name":"Updated"`, 1))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"password_set":true`) {
		t.Fatalf("update: %d %s", response.Code, response.Body.String())
	}
	target, err := repo.JumpHostTarget(t.Context(), "lab-jump")
	if err != nil || target.Password != "jump-secret" || target.Name != "Updated" {
		t.Fatalf("secret was not preserved: %+v %v", target, err)
	}
	response = inventoryRequest(handler, http.MethodPost, "/api/v1/admin/jump-hosts/test", jumpHostBody)
	if response.Code != http.StatusOK || strings.Contains(response.Body.String(), "jump-secret") {
		t.Fatalf("test: %d %s", response.Code, response.Body.String())
	}
	response = inventoryRequest(handler, http.MethodDelete, "/api/v1/admin/jump-hosts/lab-jump", "")
	if response.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", response.Code, response.Body.String())
	}
	logs, _, err := admin.ListLogs(t.Context(), "audit", "", "", "", 1, 100, "time", "desc")
	if err != nil {
		t.Fatal(err)
	}
	actions := map[string]bool{}
	for _, log := range logs {
		actions[log.Action] = true
		if strings.Contains(log.Details, "jump-secret") {
			t.Fatal("secret leaked into audit")
		}
	}
	for _, action := range []string{"jump-host.save", "jump-host.test", "jump-host.delete"} {
		if !actions[action] {
			t.Fatalf("missing audit %s: %#v", action, logs)
		}
	}
}

func TestJumpHostAPITestFailureIsSafe(t *testing.T) {
	db, err := store.Open(t.Context(), "file:api_jump_test_failure?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	handler := NewJumpHostHandler(store.NewJumpHostRepository(db, cipher), fakeJumpHostChecker{err: &transport.Error{Code: "jump_authentication", Stage: "jump_auth", Op: "jump authentication"}}, store.NewAdminRepository(db))
	response := inventoryRequest(handler, http.MethodPost, "/api/v1/admin/jump-hosts/test", jumpHostBody)
	if response.Code != http.StatusBadGateway || !strings.Contains(response.Body.String(), `"stage":"jump_auth"`) || strings.Contains(response.Body.String(), "jump-secret") {
		t.Fatalf("response: %d %s", response.Code, response.Body.String())
	}
}

func TestAssignmentRuleRequiresExistingJumpHost(t *testing.T) {
	db, err := store.Open(t.Context(), "file:api_jump_rule?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repo := store.NewInventorySourceRepository(db, cipher)
	handler := NewInventorySourceHandler(repo, fakeSourceSync{})
	handler.SetJumpHostRepository(store.NewJumpHostRepository(db, cipher))
	body := `{"id":"rule","vendor":"Cisco","profile_name":"cisco","methods":[{"transport":"ssh-jump","port":22}]}`
	response := inventoryRequest(handler, http.MethodPost, "/api/v1/admin/assignment-rules", body)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("missing jump host: %d %s", response.Code, response.Body.String())
	}
	response = inventoryRequest(handler, http.MethodPost, "/api/v1/admin/assignment-rules", strings.Replace(body, `"port":22`, `"port":22,"jump_host_id":"missing"`, 1))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("unknown jump host: %d %s", response.Code, response.Body.String())
	}
}

func TestJumpHostAPIRejectsInvalidPrivateKey(t *testing.T) {
	db, err := store.Open(t.Context(), "file:api_jump_invalid_key?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	handler := NewJumpHostHandler(store.NewJumpHostRepository(db, cipher), fakeJumpHostChecker{}, nil)
	body := `{"id":"lab-jump","name":"Lab","address":"127.0.0.1","port":22,"username":"jump","auth_method":"key","host_key_policy":"insecure","timeout_seconds":20,"private_key":"not-a-key"}`
	response := inventoryRequest(handler, http.MethodPost, "/api/v1/admin/jump-hosts", body)
	if response.Code != http.StatusBadRequest || strings.Contains(response.Body.String(), "not-a-key") {
		t.Fatalf("response: %d %s", response.Code, response.Body.String())
	}
}
