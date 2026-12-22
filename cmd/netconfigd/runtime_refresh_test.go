package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"netconfig/internal/api"
	"netconfig/internal/domain"
	"netconfig/internal/secret"
	"netconfig/internal/store"
	"netconfig/internal/transport"
)

func TestCredentialGroupSaveRefreshesRuntimeTarget(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, "file:credential_group_runtime_refresh?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	devices := store.NewDeviceRepository(db, cipher)
	groups := store.NewInventorySourceRepository(db, cipher)
	oldPassword := "old-password"
	if _, err := groups.SaveCredentialGroup(ctx, domain.CredentialGroup{ID: "network", Name: "Network", Username: "admin"}, &oldPassword); err != nil {
		t.Fatal(err)
	}
	device := domain.DeviceConfig{
		Device:    domain.Device{ID: "chr-1", Hostname: "chr-1", Address: "192.0.2.1"},
		Transport: "ssh", Port: 22, Active: true, CredentialGroupID: "network",
	}
	if _, err := devices.SaveDevice(ctx, device, nil); err != nil {
		t.Fatal(err)
	}
	oldTarget, err := devices.Target(ctx, device.ID)
	if err != nil {
		t.Fatal(err)
	}
	runtimeHandler := api.NewHandler(store.NewRunRepository(db), nil, []domain.Device{device.Device}, nil, map[string]transport.Target{device.ID: oldTarget})
	runtime := inventoryRuntime{handler: runtimeHandler, devices: devices}
	handler := api.NewInventorySourceHandler(groups, nil)
	handler.SetCredentialGroupRuntime(runtime)

	request := httptest.NewRequest(http.MethodPut, "/api/v1/admin/credential-groups/network", strings.NewReader(`{"id":"network","name":"Network","username":"admin","secret":"new-password"}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("save credential group: status=%d body=%s", response.Code, response.Body.String())
	}
	_, target, ok := runtimeHandler.DeviceTarget(device.ID)
	if !ok || target.Password != "new-password" {
		t.Fatalf("runtime password was not refreshed: ok=%t password=%q", ok, target.Password)
	}
}
