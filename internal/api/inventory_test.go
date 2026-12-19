package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"netconfig/internal/domain"
	"netconfig/internal/store"
	"strings"
	"testing"
)

type inventoryStore struct {
	items []domain.DeviceConfig
}

func (s *inventoryStore) ListSourceDevices(context.Context, bool) ([]domain.DeviceConfig, error) {
	return append([]domain.DeviceConfig(nil), s.items...), nil
}

func inventoryRequest(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request = request.WithContext(context.WithValue(request.Context(), userKey{}, domain.User{Username: "admin"}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

const inventoryBody = `{"id":"chr-2","hostname":"chr-two","address":"192.0.2.2","vendor":"MikroTik","model":"CHR","profile_name":"mikrotik","transport":"ssh","port":22,"username":"admin","host_key_policy":"insecure","active":true,"password":"new-secret"}`

func TestInventoryListShowsOnlyDevicesFromActiveSources(t *testing.T) {
	db, err := store.Open(context.Background(), "file:api_source_inventory?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	devices := store.NewDeviceRepository(db, nil)
	sources := store.NewInventorySourceRepository(db, nil)
	for _, source := range []domain.SourceConfig{
		{ID: "active", Name: "Active", Type: "csv", Active: true, MissingPolicy: "disable"},
		{ID: "disabled", Name: "Disabled", Type: "csv", Active: false, MissingPolicy: "disable"},
	} {
		if _, err = sources.SaveSource(context.Background(), source, nil); err != nil {
			t.Fatal(err)
		}
	}
	for _, device := range []domain.DeviceConfig{
		{Device: domain.Device{ID: "active", Hostname: "active"}, Origin: "source", SourceID: "active", ExternalID: "1", Active: true},
		{Device: domain.Device{ID: "disabled-source", Hostname: "disabled-source"}, Origin: "source", SourceID: "disabled", ExternalID: "1", Active: true},
		{Device: domain.Device{ID: "manual", Hostname: "manual"}, Origin: "manual", Active: true},
	} {
		if _, err = devices.SaveDevice(context.Background(), device, nil); err != nil {
			t.Fatal(err)
		}
	}
	handler := NewInventoryHandler(devices)
	response := inventoryRequest(handler, http.MethodGet, "/api/v1/admin/inventory", "")
	if response.Code != http.StatusOK {
		t.Fatalf("list: %d %s", response.Code, response.Body.String())
	}
	var items []domain.DeviceConfig
	if err = json.Unmarshal(response.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != "active" {
		t.Fatalf("unexpected source inventory: %+v", items)
	}
}

func TestInventoryManualCreationIsDisabled(t *testing.T) {
	repository := &inventoryStore{}
	handler := NewInventoryHandler(repository)
	response := inventoryRequest(handler, http.MethodPost, "/api/v1/admin/inventory", inventoryBody)
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("manual creation: got %d, want 405", response.Code)
	}
	if len(repository.items) != 0 {
		t.Fatal("manual device was created")
	}
}

func TestInventoryModificationEndpointsAreDisabled(t *testing.T) {
	repository := &inventoryStore{items: []domain.DeviceConfig{{
		Device: domain.Device{ID: "chr-2", Hostname: "old"},
	}}}
	handler := NewInventoryHandler(repository)
	for _, test := range []struct{ method, path string }{
		{http.MethodPut, "/api/v1/admin/inventory/chr-2"},
		{http.MethodPost, "/api/v1/admin/inventory/test"},
	} {
		response := inventoryRequest(handler, test.method, test.path, inventoryBody)
		if response.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s: got %d, want 405", test.method, test.path, response.Code)
		}
	}
	if repository.items[0].Hostname != "old" {
		t.Fatal("inventory record was modified")
	}
}
