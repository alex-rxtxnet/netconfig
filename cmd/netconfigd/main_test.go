package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"netconfig/internal/api"
	"netconfig/internal/domain"
	"netconfig/internal/secret"
	"netconfig/internal/store"
)

func TestInventoryRuntimeListsActiveDevicesWithoutCredentials(t *testing.T) {
	db, err := store.Open(context.Background(), "file:inventory_runtime_credentials?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	repo := store.NewDeviceRepository(db, cipher)
	configs := []domain.DeviceConfig{
		{Device: domain.Device{ID: "configured", Hostname: "configured", Address: "192.0.2.1"}, Transport: "ssh", Port: 22, Username: "admin", Active: true, SourceID: "test", ExternalID: "configured"},
		{Device: domain.Device{ID: "unconfigured", Hostname: "unconfigured", Address: "192.0.2.2"}, Transport: "ssh", Port: 22, Username: "admin", Active: true, SourceID: "test", ExternalID: "unconfigured"},
	}
	password := "secret"
	for _, config := range configs {
		var supplied *string
		if config.ID == "configured" {
			supplied = &password
		}
		if _, err := repo.SaveDevice(context.Background(), config, supplied); err != nil {
			t.Fatal(err)
		}
	}
	handler := api.NewHandler(store.NewRunRepository(db), nil, nil, nil, nil)
	runtime := inventoryRuntime{handler: handler, devices: repo}
	if err := runtime.ApplyDevices(context.Background(), configs); err != nil {
		t.Fatalf("unconfigured device blocked inventory synchronization: %v", err)
	}
	for _, id := range []string{"configured", "unconfigured"} {
		if device, _, ok := handler.DeviceTarget(id); !ok || device.ID != id {
			t.Fatalf("active device %s is missing from runtime", id)
		}
	}
}

func TestLoadSourceRuntimeListsActiveDevicesWithoutCredentials(t *testing.T) {
	db, err := store.Open(context.Background(), "file:source_runtime_credentials?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	repo := store.NewDeviceRepository(db, cipher)
	configs := []domain.DeviceConfig{
		{Device: domain.Device{ID: "configured", Hostname: "configured", Address: "192.0.2.1"}, Transport: "ssh", Port: 22, Username: "admin", Active: true, SourceID: "test", ExternalID: "configured"},
		{Device: domain.Device{ID: "unconfigured", Hostname: "unconfigured", Address: "192.0.2.2"}, Transport: "ssh", Port: 22, Username: "admin", Active: true, SourceID: "test", ExternalID: "unconfigured"},
	}
	password := "secret"
	for _, config := range configs {
		var supplied *string
		if config.ID == "configured" {
			supplied = &password
		}
		if _, err := repo.SaveDevice(context.Background(), config, supplied); err != nil {
			t.Fatal(err)
		}
	}

	devices, targets, err := loadSourceRuntime(context.Background(), repo, configs)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 2 || devices[0].ID != "configured" || devices[1].ID != "unconfigured" {
		t.Fatalf("active devices are missing from runtime: %+v", devices)
	}
	if len(targets) != 1 || targets["configured"].Password != password {
		t.Fatalf("configured target was not loaded: %+v", targets)
	}
}

func TestSnapshotRoutesIncludeCommands(t *testing.T) {
	mux := http.NewServeMux()
	snapshots := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	})
	authenticate := func(next http.Handler, _ domain.Role) http.Handler { return next }
	registerSnapshotRoutes(mux, snapshots, authenticate)
	for _, path := range []string{
		"/api/v1/devices/dev/commands",
		"/api/v1/devices/dev/commands/config/versions",
		"/api/v1/devices/dev/commands/config/snapshot",
		"/api/v1/devices/dev/commands/config/diff",
	} {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusNoContent {
			t.Fatalf("%s: status=%d", path, response.Code)
		}
	}
}
