package store

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"netconfig/internal/domain"
	"netconfig/internal/secret"
)

func newJumpHostTestRepository(t *testing.T) (*gorm.DB, *JumpHostRepository, *secret.Cipher) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&JumpHostModel{}, &AssignmentRuleModel{}); err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.NewCipher(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	return db, NewJumpHostRepository(db, cipher), cipher
}

func validJumpHost(id string) domain.JumpHost {
	return domain.JumpHost{ID: id, Name: "Lab jump", Address: "jump.example.test", Port: 22, Username: "jump", AuthMethod: "password", HostKeyPolicy: "insecure", TimeoutSeconds: 20}
}

func testPrivateKey(t *testing.T) string {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKeyWithPassphrase(key, "", []byte("key-secret"))
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(block))
}

func TestJumpHostRepositoryPreservesPassword(t *testing.T) {
	_, repo, cipher := newJumpHostTestRepository(t)
	password := "jump-secret"
	saved, err := repo.SaveJumpHost(t.Context(), validJumpHost("lab-jump"), JumpHostSecrets{Password: &password})
	if err != nil {
		t.Fatal(err)
	}
	if !saved.PasswordSet || saved.PrivateKeySet || saved.PassphraseSet {
		t.Fatalf("unexpected secret flags: %+v", saved)
	}
	body, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), password) {
		t.Fatal("plaintext password leaked")
	}
	updated := saved
	updated.Name = "Renamed"
	saved, err = repo.SaveJumpHost(t.Context(), updated, JumpHostSecrets{})
	if err != nil || saved.Name != "Renamed" || !saved.PasswordSet {
		t.Fatalf("saved=%+v err=%v", saved, err)
	}
	var model JumpHostModel
	if err := repo.db.First(&model, "id = ?", "lab-jump").Error; err != nil {
		t.Fatal(err)
	}
	plain, err := cipher.Decrypt(model.PasswordCiphertext)
	if err != nil || string(plain) != password {
		t.Fatalf("plain=%q err=%v", plain, err)
	}
	items, err := repo.ListJumpHosts(t.Context())
	if err != nil || len(items) != 1 || items[0].ID != "lab-jump" {
		t.Fatalf("items=%+v err=%v", items, err)
	}
}

func TestJumpHostRepositorySwitchAuthClearsInactiveSecrets(t *testing.T) {
	_, repo, _ := newJumpHostTestRepository(t)
	password := "jump-secret"
	if _, err := repo.SaveJumpHost(t.Context(), validJumpHost("lab-jump"), JumpHostSecrets{Password: &password}); err != nil {
		t.Fatal(err)
	}
	key, passphrase := testPrivateKey(t), "key-secret"
	config := validJumpHost("lab-jump")
	config.AuthMethod = "key"
	saved, err := repo.SaveJumpHost(t.Context(), config, JumpHostSecrets{PrivateKey: &key, Passphrase: &passphrase})
	if err != nil || saved.PasswordSet || !saved.PrivateKeySet || !saved.PassphraseSet {
		t.Fatalf("saved=%+v err=%v", saved, err)
	}
	var model JumpHostModel
	if err := repo.db.First(&model, "id = ?", "lab-jump").Error; err != nil {
		t.Fatal(err)
	}
	if len(model.PasswordCiphertext) != 0 {
		t.Fatal("inactive password ciphertext was retained")
	}
	config.AuthMethod = "password"
	password = "new-password"
	if _, err := repo.SaveJumpHost(t.Context(), config, JumpHostSecrets{Password: &password}); err != nil {
		t.Fatal(err)
	}
	if err := repo.db.First(&model, "id = ?", "lab-jump").Error; err != nil {
		t.Fatal(err)
	}
	if len(model.PrivateKeyCiphertext) != 0 || len(model.PassphraseCiphertext) != 0 {
		t.Fatal("inactive key ciphertext was retained")
	}
}

func TestJumpHostRepositoryRejectsInvalidConfig(t *testing.T) {
	_, repo, _ := newJumpHostTestRepository(t)
	password := "secret"
	tests := []struct {
		name   string
		change func(*domain.JumpHost)
	}{
		{name: "id", change: func(v *domain.JumpHost) { v.ID = "bad id" }},
		{name: "name", change: func(v *domain.JumpHost) { v.Name = " " }},
		{name: "address", change: func(v *domain.JumpHost) { v.Address = "" }},
		{name: "port", change: func(v *domain.JumpHost) { v.Port = 65536 }},
		{name: "timeout", change: func(v *domain.JumpHost) { v.TimeoutSeconds = 0 }},
		{name: "username", change: func(v *domain.JumpHost) { v.Username = "" }},
		{name: "auth", change: func(v *domain.JumpHost) { v.AuthMethod = "unknown" }},
		{name: "host key", change: func(v *domain.JumpHost) { v.HostKeyPolicy = "" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config := validJumpHost("lab-jump")
			test.change(&config)
			if _, err := repo.SaveJumpHost(t.Context(), config, JumpHostSecrets{Password: &password}); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
	if _, err := repo.SaveJumpHost(t.Context(), validJumpHost("lab-jump"), JumpHostSecrets{}); err == nil {
		t.Fatal("expected missing password error")
	}
	keyConfig := validJumpHost("lab-jump")
	keyConfig.AuthMethod = "key"
	invalid := "not a private key"
	if _, err := repo.SaveJumpHost(t.Context(), keyConfig, JumpHostSecrets{PrivateKey: &invalid}); err == nil {
		t.Fatal("expected invalid key error")
	}
}

func TestJumpHostRepositoryRejectsDeleteInUse(t *testing.T) {
	db, repo, _ := newJumpHostTestRepository(t)
	password := "jump-secret"
	if _, err := repo.SaveJumpHost(t.Context(), validJumpHost("lab-jump"), JumpHostSecrets{Password: &password}); err != nil {
		t.Fatal(err)
	}
	methods := `[{"transport":"ssh-jump","port":22,"jump_host_id":"lab-jump"}]`
	if err := db.Create(&AssignmentRuleModel{ID: "rule", MethodsJSON: methods}).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteJumpHost(t.Context(), "lab-jump"); !errors.Is(err, ErrRecordInUse) {
		t.Fatalf("err=%v", err)
	}
	if err := db.Where("id = ?", "rule").Delete(&AssignmentRuleModel{}).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteJumpHost(t.Context(), "lab-jump"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.GetJumpHost(t.Context(), "lab-jump"); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("err=%v", err)
	}
}
