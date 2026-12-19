package store

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"netconfig/internal/domain"
	"netconfig/internal/secret"
)

func TestEnableCredentialLifecycle(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "file:enable_credentials?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repo := NewInventorySourceRepository(db, cipher)
	password := "enable-secret"
	saved, err := repo.SaveEnableCredential(ctx, domain.EnableCredential{ID: "cisco-enable", Name: "Cisco"}, testEnableSecrets(password))
	if err != nil || !saved.SecretSet {
		t.Fatalf("save: %#v %v", saved, err)
	}
	var model EnableCredentialModel
	if err := db.First(&model, "id = ?", "cisco-enable").Error; err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(model.SecretCiphertext, []byte(password)) {
		t.Fatal("plaintext enable secret stored")
	}
	if _, err := repo.SaveEnableCredential(ctx, domain.EnableCredential{ID: "cisco-enable", Name: "Cisco new"}, nil); err != nil {
		t.Fatal(err)
	}
	items, err := repo.ListEnableCredentials(ctx)
	if err != nil || len(items) != 1 || items[0].Name != "Cisco new" || !items[0].SecretSet {
		t.Fatalf("list: %#v %v", items, err)
	}
	if err := repo.DeleteEnableCredentials(ctx, []string{"cisco-enable"}); err != nil {
		t.Fatal(err)
	}
	items, _ = repo.ListEnableCredentials(ctx)
	if len(items) != 0 {
		t.Fatalf("not deleted: %#v", items)
	}
}

func TestEnableCredentialInUseCannotBeDeleted(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "file:enable_credentials_in_use?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repo := NewInventorySourceRepository(db, cipher)
	password := "secret"
	if _, err := repo.SaveEnableCredential(ctx, domain.EnableCredential{ID: "used", Name: "Used"}, testEnableSecrets(password)); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SaveEnableCredential(ctx, domain.EnableCredential{ID: "free", Name: "Free"}, testEnableSecrets(password)); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&AssignmentRuleModel{ID: "rule", EnableCredentialID: "used"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteEnableCredentials(ctx, []string{"used", "free"}); !errors.Is(err, ErrRecordInUse) {
		t.Fatalf("expected in use, got %v", err)
	}
	items, _ := repo.ListEnableCredentials(ctx)
	if len(items) != 2 {
		t.Fatalf("delete was not atomic: %#v", items)
	}
}

func TestEnableCredentialAssignedToDeviceCannotBeDeleted(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "file:enable_device_in_use?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repo := NewInventorySourceRepository(db, cipher)
	devices := NewDeviceRepository(db, cipher)
	password := "secret"
	if _, err := repo.SaveEnableCredential(ctx, domain.EnableCredential{ID: "used", Name: "Used"}, testEnableSecrets(password)); err != nil {
		t.Fatal(err)
	}
	if _, err := devices.SaveDevice(ctx, domain.DeviceConfig{Device: domain.Device{ID: "sw1"}, EnableCredentialID: "used"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteEnableCredentials(ctx, []string{"used"}); !errors.Is(err, ErrRecordInUse) {
		t.Fatalf("expected device reference to prevent deletion, got %v", err)
	}
}

func TestDeviceTargetUsesAssignedEnableCredential(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "file:enable_target?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repo := NewInventorySourceRepository(db, cipher)
	devices := NewDeviceRepository(db, cipher)
	loginPassword, enablePassword := "login-secret", "enable-secret"
	if _, err := repo.SaveCredentialGroup(ctx, domain.CredentialGroup{ID: "login", Name: "Login", Username: "admin"}, &loginPassword); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SaveEnableCredential(ctx, domain.EnableCredential{ID: "enable", Name: "Enable"}, testEnableSecrets("bad", "also-bad", enablePassword)); err != nil {
		t.Fatal(err)
	}
	if _, err := devices.SaveDevice(ctx, domain.DeviceConfig{Device: domain.Device{ID: "sw1", Address: "192.0.2.1"}, CredentialGroupID: "login", EnableCredentialID: "enable", Active: true}, nil); err != nil {
		t.Fatal(err)
	}
	target, err := devices.Target(ctx, "sw1")
	if err != nil {
		t.Fatal(err)
	}
	if target.Username != "admin" || target.Password != loginPassword || len(target.EnablePasswords) != 3 || target.EnablePasswords[0] != "bad" || target.EnablePasswords[1] != "also-bad" || target.EnablePasswords[2] != enablePassword {
		t.Fatalf("target: %#v", target)
	}
}

func TestDeviceTargetUsesEnableCredentialFromProfile(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "file:enable_profile_target?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repo := NewInventorySourceRepository(db, cipher)
	devices := NewDeviceRepository(db, cipher)
	profiles := NewProfileRepository(db)
	loginPassword := "login-secret"
	if _, err := repo.SaveCredentialGroup(ctx, domain.CredentialGroup{ID: "login", Name: "Login", Username: "admin"}, &loginPassword); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SaveEnableCredential(ctx, domain.EnableCredential{ID: "legacy", Name: "Legacy"}, testEnableSecrets("legacy-secret")); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SaveEnableCredential(ctx, domain.EnableCredential{ID: "profile-enable", Name: "Profile"}, testEnableSecrets("bad", "profile-secret")); err != nil {
		t.Fatal(err)
	}
	yaml := "name: Cisco\nenable:\n  enabled: true\n  command: enable\n  credential_id: profile-enable\ncommands_per_session: 0\nmax_batches: 1\ncommands:\n  - id: config\n    command: show run\n    output: config.txt\n"
	if _, err := profiles.SaveProfile(ctx, "cisco", yaml, "admin", true); err != nil {
		t.Fatal(err)
	}
	if _, err := devices.SaveDevice(ctx, domain.DeviceConfig{Device: domain.Device{ID: "sw1", Address: "192.0.2.1", ProfileName: "cisco"}, CredentialGroupID: "login", EnableCredentialID: "legacy", Active: true}, nil); err != nil {
		t.Fatal(err)
	}
	target, err := devices.Target(ctx, "sw1")
	if err != nil {
		t.Fatal(err)
	}
	if len(target.EnablePasswords) != 2 || target.EnablePasswords[0] != "bad" || target.EnablePasswords[1] != "profile-secret" {
		t.Fatalf("profile credential did not replace legacy assignment: %#v", target.EnablePasswords)
	}
}

func TestEnableCredentialReferencedByProfileCannotBeDeleted(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "file:enable_profile_in_use?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repo := NewInventorySourceRepository(db, cipher)
	if _, err := repo.SaveEnableCredential(ctx, domain.EnableCredential{ID: "used", Name: "Used"}, testEnableSecrets("secret")); err != nil {
		t.Fatal(err)
	}
	yaml := "name: Cisco\nenable:\n  enabled: true\n  credential_id: used\ncommands_per_session: 0\nmax_batches: 1\ncommands:\n  - id: config\n    command: show run\n    output: config.txt\n"
	if _, err := NewProfileRepository(db).SaveProfile(ctx, "cisco", yaml, "admin", true); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteEnableCredentials(ctx, []string{"used"}); !errors.Is(err, ErrRecordInUse) {
		t.Fatalf("expected profile reference to prevent deletion, got %v", err)
	}
}

func testEnableSecrets(values ...string) *EnableSecretUpdate {
	return &EnableSecretUpdate{Secrets: &values}
}

func TestEnableCredentialLegacySecretAndEdits(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "file:enable_legacy_edits?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	ciphertext, err := cipher.Encrypt([]byte("legacy"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&EnableCredentialModel{ID: "legacy", Name: "Legacy", SecretCiphertext: ciphertext}).Error; err != nil {
		t.Fatal(err)
	}
	repo := NewInventorySourceRepository(db, cipher)
	items, err := repo.ListEnableCredentials(ctx)
	if err != nil || len(items) != 1 || items[0].SecretCount != 1 {
		t.Fatalf("legacy list: %#v %v", items, err)
	}
	values, err := decodeEnableSecrets(cipher, ciphertext)
	if err != nil || len(values) != 1 || values[0] != "legacy" {
		t.Fatalf("legacy decode: %#v %v", values, err)
	}
	saved, err := repo.SaveEnableCredential(ctx, domain.EnableCredential{ID: "legacy", Name: "Legacy"}, &EnableSecretUpdate{AddSecrets: []string{"new"}, RemoveSecretIndexes: []int{0}})
	if err != nil || saved.SecretCount != 1 {
		t.Fatalf("edit: %#v %v", saved, err)
	}
	values, err = decodeEnableSecrets(cipher, ciphertext)
	if err == nil && len(values) == 1 && values[0] == "new" {
		t.Fatal("test read stale ciphertext")
	}
	var model EnableCredentialModel
	if err := db.First(&model, "id = ?", "legacy").Error; err != nil {
		t.Fatal(err)
	}
	values, err = decodeEnableSecrets(cipher, model.SecretCiphertext)
	if err != nil || len(values) != 1 || values[0] != "new" {
		t.Fatalf("edited decode: %#v %v", values, err)
	}
}

func TestEnableCredentialRejectsInvalidLists(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, "file:enable_invalid_lists?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repo := NewInventorySourceRepository(db, cipher)
	for _, values := range [][]string{{}, {""}, {"same", "same"}} {
		if _, err := repo.SaveEnableCredential(ctx, domain.EnableCredential{ID: "invalid", Name: "Invalid"}, testEnableSecrets(values...)); err == nil {
			t.Fatalf("accepted invalid list: %#v", values)
		}
	}
	if _, err := repo.SaveEnableCredential(ctx, domain.EnableCredential{ID: "valid", Name: "Valid"}, testEnableSecrets("one")); err != nil {
		t.Fatal(err)
	}
	for _, indexes := range [][]int{{-1}, {0, 0}, {1}} {
		if _, err := repo.SaveEnableCredential(ctx, domain.EnableCredential{ID: "valid", Name: "Valid"}, &EnableSecretUpdate{RemoveSecretIndexes: indexes, AddSecrets: []string{"two"}}); err == nil {
			t.Fatalf("accepted indexes: %#v", indexes)
		}
	}
	items, _ := repo.ListEnableCredentials(ctx)
	if len(items) != 1 || items[0].SecretCount != 1 {
		t.Fatalf("invalid edit changed record: %#v", items)
	}
}

func TestEnableCredentialCreateRequiresSecrets(t *testing.T) {
	db, err := Open(context.Background(), "file:enable_create_requires_secrets?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repo := NewInventorySourceRepository(db, cipher)
	if _, err := repo.SaveEnableCredential(context.Background(), domain.EnableCredential{ID: "empty", Name: "Empty"}, nil); !errors.Is(err, ErrInvalidEnableSecrets) {
		t.Fatalf("expected validation error, got %v", err)
	}
}
