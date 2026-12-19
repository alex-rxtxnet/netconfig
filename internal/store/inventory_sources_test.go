package store

import (
	"bytes"
	"context"
	"testing"

	"netconfig/internal/domain"
	"netconfig/internal/secret"
)

func TestInventorySourceSecretRoundTrip(t *testing.T) {
	db, err := Open(context.Background(), "file:inventory_sources?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	repo := NewInventorySourceRepository(db, cipher)
	password := "db-password"
	config := domain.SourceConfig{
		ID: "netbox-cache", Name: "Cache", Type: "postgresql", Active: true,
		MissingPolicy: "disable", Mapping: domain.FieldMapping{Hostname: "name", Address: "ip_address"},
		Settings: map[string]any{"database": "netbox"},
	}
	saved, err := repo.SaveSource(context.Background(), config, &password)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.SecretSet {
		t.Fatal("secret must be set")
	}
	var before InventorySourceModel
	if err = db.First(&before, "id = ?", saved.ID).Error; err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(before.SecretCiphertext, []byte(password)) {
		t.Fatal("plaintext secret stored")
	}
	loaded, err := repo.SourceSecret(context.Background(), saved.ID)
	if err != nil || loaded != password {
		t.Fatalf("secret round trip failed: %v", err)
	}
	if _, err = repo.SaveSource(context.Background(), saved, nil); err != nil {
		t.Fatal(err)
	}
	var after InventorySourceModel
	if err = db.First(&after, "id = ?", saved.ID).Error; err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before.SecretCiphertext, after.SecretCiphertext) {
		t.Fatal("nil secret replaced ciphertext")
	}
}

func TestCredentialGroupSuppliesDeviceTarget(t *testing.T) {
	db, _ := Open(context.Background(), "file:credential_group_target?mode=memory&cache=shared")
	cipher, _ := secret.NewCipher(make([]byte, 32))
	groups := NewInventorySourceRepository(db, cipher)
	devices := NewDeviceRepository(db, cipher)
	password := "group-secret"
	if _, err := groups.SaveCredentialGroup(context.Background(), domain.CredentialGroup{ID: "network", Name: "Network", Username: "collector"}, &password); err != nil {
		t.Fatal(err)
	}
	if _, err := devices.SaveDevice(context.Background(), domain.DeviceConfig{Device: domain.Device{ID: "sw1", Hostname: "sw1", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300", ProfileName: "cisco"}, CredentialGroupID: "network", Transport: "ssh", Port: 22, Active: true}, nil); err != nil {
		t.Fatal(err)
	}
	target, err := devices.Target(context.Background(), "sw1")
	if err != nil || target.Username != "collector" || target.Password != password {
		t.Fatalf("group target failed: %+v %v", target, err)
	}
}

func TestCredentialGroupDoesNotProvideEnableSecrets(t *testing.T) {
	db, _ := Open(context.Background(), "file:group_without_enable?mode=memory&cache=shared")
	cipher, _ := secret.NewCipher(make([]byte, 32))
	groups := NewInventorySourceRepository(db, cipher)
	devices := NewDeviceRepository(db, cipher)
	password := "group-secret"
	if _, err := groups.SaveCredentialGroup(context.Background(), domain.CredentialGroup{ID: "network", Name: "Network", Username: "collector"}, &password); err != nil {
		t.Fatal(err)
	}
	if _, err := devices.SaveDevice(context.Background(), domain.DeviceConfig{Device: domain.Device{ID: "sw1", Hostname: "sw1", Address: "192.0.2.1"}, CredentialGroupID: "network", Active: true}, nil); err != nil {
		t.Fatal(err)
	}
	target, err := devices.Target(context.Background(), "sw1")
	if err != nil || len(target.EnablePasswords) != 0 {
		t.Fatalf("target: %#v %v", target, err)
	}
}

func TestDeviceRepositoryStoresSourceMetadata(t *testing.T) {
	db, err := Open(context.Background(), "file:device_source_metadata?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repo := NewDeviceRepository(db, cipher)
	password := "secret"
	config := domain.DeviceConfig{
		Device: domain.Device{ID: "src-1", Hostname: "sw1", Address: "192.0.2.1", Vendor: "Cisco", Model: "C9300", ProfileName: "cisco"},
		Origin: "source", SourceID: "csv", ExternalID: "42", Missing: true,
		SyncProtected: true, Overrides: []string{"profile_name"}, DisabledReason: "missing_from_source",
		Transport: "ssh", Port: 22, Username: "admin", Active: false,
	}
	saved, err := repo.SaveDevice(context.Background(), config, &password)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Origin != "source" || saved.SourceID != "csv" || saved.ExternalID != "42" || !saved.Missing || !saved.SyncProtected || saved.DisabledReason != "missing_from_source" || len(saved.Overrides) != 1 {
		t.Fatalf("source metadata not preserved: %+v", saved)
	}
}
