package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"netconfig/internal/secret"
	"netconfig/internal/store"
)

func TestEnableCredentialAPI(t *testing.T) {
	db, _ := store.Open(context.Background(), "file:api_enable_credentials?mode=memory&cache=shared")
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repository := store.NewInventorySourceRepository(db, cipher)
	handler := NewInventorySourceHandler(repository, fakeSourceSync{})
	response := inventoryRequest(handler, http.MethodPost, "/api/v1/admin/enable-credentials", `{"id":"cisco-enable","name":"Cisco","secret":"enable-secret"}`)
	if response.Code != http.StatusCreated || strings.Contains(response.Body.String(), "enable-secret") || !strings.Contains(response.Body.String(), `"secret_set":true`) {
		t.Fatalf("create: %d %s", response.Code, response.Body.String())
	}
	response = inventoryRequest(handler, http.MethodPut, "/api/v1/admin/enable-credentials/cisco-enable", `{"id":"cisco-enable","name":"Cisco updated"}`)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"secret_set":true`) {
		t.Fatalf("update: %d %s", response.Code, response.Body.String())
	}
	response = inventoryRequest(handler, http.MethodPost, "/api/v1/admin/assignment-rules", `{"id":"rule","vendor":"Cisco","profile_name":"cisco","methods":[{"transport":"ssh","port":22}],"enable_credential_id":"cisco-enable"}`)
	if response.Code != http.StatusCreated || !strings.Contains(response.Body.String(), `"enable_credential_id":"cisco-enable"`) {
		t.Fatalf("rule: %d %s", response.Code, response.Body.String())
	}
	rules, err := repository.ListAssignmentRules(context.Background())
	if err != nil || len(rules) != 1 || rules[0].EnableCredentialID != "cisco-enable" {
		t.Fatalf("stored rule: %#v %v", rules, err)
	}
	response = inventoryRequest(handler, http.MethodDelete, "/api/v1/admin/enable-credentials/cisco-enable", "")
	if response.Code != http.StatusConflict {
		t.Fatalf("delete in use: %d %s", response.Code, response.Body.String())
	}
	response = inventoryRequest(handler, http.MethodDelete, "/api/v1/admin/assignment-rules/rule", "")
	if response.Code != http.StatusNoContent {
		t.Fatalf("delete rule: %d", response.Code)
	}
	response = inventoryRequest(handler, http.MethodDelete, "/api/v1/admin/enable-credentials/cisco-enable", "")
	if response.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", response.Code, response.Body.String())
	}
}

func TestEnableCredentialAPIListEdits(t *testing.T) {
	db, _ := store.Open(context.Background(), "file:api_enable_secret_lists?mode=memory&cache=shared")
	cipher, _ := secret.NewCipher(make([]byte, 32))
	handler := NewInventorySourceHandler(store.NewInventorySourceRepository(db, cipher), fakeSourceSync{})
	response := inventoryRequest(handler, http.MethodPost, "/api/v1/admin/enable-credentials", `{"id":"multi","name":"Multi","secrets":["bad","good"]}`)
	if response.Code != http.StatusCreated || !strings.Contains(response.Body.String(), `"secret_count":2`) || strings.Contains(response.Body.String(), "bad") || strings.Contains(response.Body.String(), "good") {
		t.Fatalf("create list: %d %s", response.Code, response.Body.String())
	}
	response = inventoryRequest(handler, http.MethodPut, "/api/v1/admin/enable-credentials/multi", `{"id":"multi","name":"Multi","add_secrets":["last"],"remove_secret_indexes":[0]}`)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"secret_count":2`) || strings.Contains(response.Body.String(), "last") {
		t.Fatalf("edit list: %d %s", response.Code, response.Body.String())
	}
	response = inventoryRequest(handler, http.MethodPut, "/api/v1/admin/enable-credentials/multi", `{"id":"multi","name":"Renamed"}`)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"secret_count":2`) {
		t.Fatalf("name update: %d %s", response.Code, response.Body.String())
	}
	for _, body := range []string{
		`{"id":"multi","name":"Multi","secret":"one","add_secrets":["two"]}`,
		`{"id":"multi","name":"Multi","remove_secret_indexes":[4]}`,
		`{"id":"multi","name":"Multi","remove_secret_indexes":[0,1]}`,
	} {
		response = inventoryRequest(handler, http.MethodPut, "/api/v1/admin/enable-credentials/multi", body)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("invalid edit: %d %s", response.Code, response.Body.String())
		}
	}
	response = inventoryRequest(handler, http.MethodGet, "/api/v1/admin/enable-credentials", "")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"secret_count":2`) || strings.Contains(response.Body.String(), "good") {
		t.Fatalf("unchanged list: %d %s", response.Code, response.Body.String())
	}
}
