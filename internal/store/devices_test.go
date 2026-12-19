package store

import (
	"context"
	"testing"
	"time"

	"netconfig/internal/domain"
	"netconfig/internal/secret"
)

func TestDeviceRepositoryPreservesEncryptedPasswordAndActiveState(t *testing.T) {
	db, err := Open(context.Background(), "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	repo := NewDeviceRepository(db, cipher)
	password := "initial-secret"
	config := domain.DeviceConfig{
		Device:    domain.Device{ID: "chr-1", Hostname: "chr-lab", Address: "192.0.2.1", Vendor: "MikroTik", Model: "CHR", ProfileName: "mikrotik"},
		Transport: "ssh", Port: 22, Username: "admin", HostKeyPolicy: "insecure", Active: true,
		UpdatedBy: "admin", UpdatedAt: time.Now().UTC(),
	}
	if _, err = repo.SaveDevice(context.Background(), config, &password); err != nil {
		t.Fatal(err)
	}
	var model DeviceModel
	if err = db.First(&model, "id = ?", "chr-1").Error; err != nil {
		t.Fatal(err)
	}
	if string(model.PasswordCiphertext) == password || len(model.PasswordCiphertext) == 0 {
		t.Fatal("password was not encrypted")
	}
	config.Hostname = "renamed"
	config.Active = false
	saved, err := repo.SaveDevice(context.Background(), config, nil)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Active || !saved.PasswordSet {
		t.Fatalf("unexpected saved state: %+v", saved)
	}
	target, err := repo.Target(context.Background(), "chr-1")
	if err != nil {
		t.Fatal(err)
	}
	if target.Password != password {
		t.Fatal("blank password did not preserve the old secret")
	}
	active, err := repo.ListDevices(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 0 {
		t.Fatalf("inactive device returned as active: %+v", active)
	}
	all, err := repo.ListDevices(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].Hostname != "renamed" || all[0].Active {
		t.Fatalf("unexpected inventory: %+v", all)
	}
}

func TestListSourceDevicesIncludesOnlyDevicesFromActiveSources(t *testing.T) {
	db, err := Open(context.Background(), "file:source_devices?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	sources := NewInventorySourceRepository(db, cipher)
	for _, source := range []domain.SourceConfig{
		{ID: "active", Name: "Active", Type: "csv", Active: true, MissingPolicy: "disable"},
		{ID: "disabled", Name: "Disabled", Type: "csv", Active: false, MissingPolicy: "disable"},
	} {
		if _, err = sources.SaveSource(context.Background(), source, nil); err != nil {
			t.Fatal(err)
		}
	}
	repo := NewDeviceRepository(db, cipher)
	for _, device := range []domain.DeviceConfig{
		{Device: domain.Device{ID: "active", Hostname: "active"}, Origin: "source", SourceID: "active", ExternalID: "1", Active: true},
		{Device: domain.Device{ID: "inactive-device", Hostname: "inactive-device"}, Origin: "source", SourceID: "active", ExternalID: "2", Active: false},
		{Device: domain.Device{ID: "disabled-source", Hostname: "disabled-source"}, Origin: "source", SourceID: "disabled", ExternalID: "1", Active: true},
		{Device: domain.Device{ID: "manual", Hostname: "manual"}, Origin: "manual", Active: true},
	} {
		if _, err = repo.SaveDevice(context.Background(), device, nil); err != nil {
			t.Fatal(err)
		}
	}

	all, err := repo.ListSourceDevices(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 || all[0].SourceID != "active" || all[1].SourceID != "active" {
		t.Fatalf("unexpected source inventory: %+v", all)
	}
	active, err := repo.ListSourceDevices(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 1 || active[0].ID != "active" {
		t.Fatalf("unexpected operational inventory: %+v", active)
	}
	legacy, err := repo.ListDevices(context.Background(), false)
	if err != nil || len(legacy) != 4 {
		t.Fatalf("synchronization inventory must stay complete: %+v %v", legacy, err)
	}
}

func TestDeviceRepositoryReturnsEmptyOverridesAsArray(t *testing.T) {
	db, err := Open(context.Background(), "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	repo := NewDeviceRepository(db, cipher)
	saved, err := repo.SaveDevice(context.Background(), domain.DeviceConfig{
		Device: domain.Device{ID: "chr-1", Hostname: "chr-lab", ProfileName: "mikrotik"},
		Active: true,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Overrides == nil {
		t.Fatal("nil overrides must be returned as an empty JSON array")
	}
}

func TestDeviceTargetResolvesJumpHostForEachAlternative(t *testing.T) {
	db, err := Open(t.Context(), "file:device_jump_targets?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	jumpHosts := NewJumpHostRepository(db, cipher)
	for _, id := range []string{"jump-1", "jump-2"} {
		secretValue := id + "-secret"
		_, err := jumpHosts.SaveJumpHost(t.Context(), domain.JumpHost{ID: id, Name: id, Address: "127.0.0.1", Port: 22, Username: "jump", AuthMethod: "password", HostKeyPolicy: "insecure", TimeoutSeconds: 20}, JumpHostSecrets{Password: &secretValue})
		if err != nil {
			t.Fatal(err)
		}
	}
	devices := NewDeviceRepository(db, cipher)
	devices.SetJumpHostRepository(jumpHosts)
	password := "secret"
	_, err = devices.SaveDevice(t.Context(), domain.DeviceConfig{Device: domain.Device{ID: "sw1", Address: "10.0.0.1"}, Username: "admin", Active: true, Methods: []domain.ConnectionMethod{
		{Transport: "ssh-jump", Port: 22, JumpHostID: "jump-1"},
		{Transport: "ssh-jump", Port: 2222, JumpHostID: "jump-2"},
		{Transport: "telnet", Port: 23},
	}}, &password)
	if err != nil {
		t.Fatal(err)
	}
	target, err := devices.Target(t.Context(), "sw1")
	if err != nil {
		t.Fatal(err)
	}
	if target.Method != "ssh-jump" || target.JumpHost == nil || target.JumpHost.ID != "jump-1" || target.JumpHost.Password != "jump-1-secret" {
		t.Fatalf("target=%+v", target)
	}
	if target.Alternatives[0].JumpHost == nil || target.Alternatives[0].JumpHost.ID != "jump-2" || target.Alternatives[0].JumpHost == target.JumpHost {
		t.Fatalf("alternatives=%+v", target.Alternatives)
	}
	if target.Alternatives[1].JumpHost != nil {
		t.Fatal("telnet unexpectedly has jump host")
	}
}
