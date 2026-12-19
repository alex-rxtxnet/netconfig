package store

import (
	"context"
	"testing"

	"netconfig/internal/domain"
	"netconfig/internal/secret"
)

func TestExternalSettingsEncryptSecretsAndPreserveThem(t *testing.T) {
	db, err := Open(context.Background(), "file:external-auth-settings?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	repo := NewExternalAuthRepository(db, cipher)
	cfg := domain.LDAPConfig{ID: "default", Enabled: true, URL: "ldap://ldap.example.com", BaseDN: "dc=netconfig,dc=test", BindPassword: "secret", DefaultRole: domain.RoleViewer}
	if err := repo.SaveLDAP(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	var row LDAPConfigModel
	if err := db.First(&row, "id = ?", "default").Error; err != nil {
		t.Fatal(err)
	}
	if string(row.BindPasswordCiphertext) == "secret" || len(row.BindPasswordCiphertext) == 0 {
		t.Fatal("secret is not encrypted")
	}
	loaded, err := repo.LoadLDAP(context.Background(), true)
	if err != nil || loaded.BindPassword != "secret" {
		t.Fatalf("secret round trip failed: %+v %v", loaded, err)
	}
	cfg.BindPassword = ""
	if err := repo.SaveLDAP(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err = repo.LoadLDAP(context.Background(), true)
	if err != nil || loaded.BindPassword != "secret" {
		t.Fatalf("blank password replaced secret: %+v %v", loaded, err)
	}
}

func TestLDAPServersListByPriorityAndKeepIndependentSecrets(t *testing.T) {
	db, err := Open(context.Background(), "file:external-auth-ldap-list?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repo := NewExternalAuthRepository(db, cipher)
	for _, cfg := range []domain.LDAPConfig{
		{ID: "default", Name: "OpenLDAP", Enabled: true, URL: "ldap://ldap.example.com", BaseDN: "dc=test", BindPassword: "first", Priority: 20, DefaultRole: domain.RoleViewer},
		{ID: "secure", Name: "LDAPS", Enabled: true, URL: "ldaps://ldap.example", BaseDN: "dc=example", BindPassword: "second", Priority: 10, DefaultRole: domain.RoleViewer},
	} {
		if err := repo.SaveLDAP(context.Background(), cfg); err != nil {
			t.Fatal(err)
		}
	}
	servers, err := repo.ListLDAP(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(servers) != 2 || servers[0].ID != "secure" || servers[1].ID != "default" {
		t.Fatalf("unexpected order: %+v", servers)
	}
	if servers[0].BindPassword != "second" || servers[1].BindPassword != "first" {
		t.Fatalf("secrets mixed: %+v", servers)
	}
	servers[1].BindPassword = ""
	if err := repo.SaveLDAP(context.Background(), servers[1]); err != nil {
		t.Fatal(err)
	}
	servers, err = repo.ListLDAP(context.Background(), true)
	if err != nil || servers[1].BindPassword != "first" {
		t.Fatalf("password not preserved: %+v %v", servers, err)
	}
	if err := repo.DeleteLDAP(context.Background(), "secure"); err != nil {
		t.Fatal(err)
	}
	servers, err = repo.ListLDAP(context.Background(), false)
	if err != nil || len(servers) != 1 || servers[0].ID != "default" || servers[0].BindPassword != "" || !servers[0].BindPasswordSet {
		t.Fatalf("unexpected remaining server: %+v %v", servers, err)
	}
}

func TestExistingUsersDefaultToLocalSource(t *testing.T) {
	db, err := Open(context.Background(), "file:external-auth-users?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	repo := NewAuthRepository(db)
	user := domain.User{ID: "local-1", Username: "admin", Role: domain.RoleAdmin, Active: true}
	if err := repo.CreateUser(context.Background(), user); err != nil {
		t.Fatal(err)
	}
	loaded, err := repo.UserByID(context.Background(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Source != domain.AuthSourceLocal {
		t.Fatalf("source = %q", loaded.Source)
	}
}
