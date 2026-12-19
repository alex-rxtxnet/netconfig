package authflow

import (
	"context"
	"errors"
	"fmt"
	"testing"

	authpkg "netconfig/internal/auth"
	"netconfig/internal/authldap"
	"netconfig/internal/authradius"
	"netconfig/internal/authtotp"
	"netconfig/internal/domain"
	"netconfig/internal/secret"
	"netconfig/internal/store"
)

type ldapReject struct{}

func (ldapReject) Authenticate(context.Context, string, string) (authldap.LDAPIdentity, error) {
	return authldap.LDAPIdentity{}, authldap.ErrInvalidCredentials
}

type radiusAccept struct{ role domain.Role }

func (r radiusAccept) Authenticate(context.Context, string, string) (authradius.RadiusIdentity, string, error) {
	return authradius.RadiusIdentity{Username: "radius-user", Role: r.role}, "radius-one", nil
}

func TestLoginUsesFallbackAndDefersSessionUntilTOTP(t *testing.T) {
	db, err := store.Open(context.Background(), fmt.Sprintf("file:authflow-%s?mode=memory&cache=shared", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	external := store.NewExternalAuthRepository(db, cipher)
	if err := external.SavePolicy(context.Background(), domain.AuthPolicy{LocalEnabled: true, LDAPEnabled: true, RADIUSEnabled: true, RADIUSTOTP: true}); err != nil {
		t.Fatal(err)
	}
	service := NewService(store.NewAuthRepository(db), external, authtotp.NewService(external, cipher, nil))
	service.LDAP = ldapReject{}
	service.RADIUS = radiusAccept{role: domain.RoleOperator}
	result, err := service.Login(context.Background(), "radius-user", "password")
	if err != nil || !result.TOTPRequired || result.ChallengeToken == "" {
		t.Fatalf("expected TOTP: %+v %v", result, err)
	}
	users, err := service.users.ListUsers(context.Background())
	if err != nil || len(users) != 0 {
		t.Fatalf("RADIUS user exposed: %+v %v", users, err)
	}
	identity, err := external.IdentityByProviderUsername(context.Background(), "radius-one", "radius-user", false)
	if err != nil || identity.Role != domain.RoleOperator {
		t.Fatalf("hidden identity: %+v %v", identity, err)
	}
}

func TestLoginRejectsEmptyPassword(t *testing.T) {
	service := &Service{}
	if _, err := service.Login(context.Background(), "user", ""); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("error = %v", err)
	}
}

func TestLoginUsesConfiguredMethodOrder(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, fmt.Sprintf("file:authflow-%s?mode=memory&cache=shared", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	external := store.NewExternalAuthRepository(db, cipher)
	users := store.NewAuthRepository(db)
	hash, err := authpkg.HashPassword("password-secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := users.CreateUser(ctx, domain.User{ID: "local-id", Username: "radius-user", Role: domain.RoleAdmin, Active: true, Source: domain.AuthSourceLocal, PasswordHash: hash}); err != nil {
		t.Fatal(err)
	}
	if err := external.SavePolicy(ctx, domain.AuthPolicy{LocalEnabled: true, RADIUSEnabled: true, Order: []string{"radius", "local"}}); err != nil {
		t.Fatal(err)
	}
	service := NewService(users, external, authtotp.NewService(external, cipher, nil))
	service.RADIUS = radiusAccept{role: domain.RoleOperator}
	result, err := service.Login(ctx, "radius-user", "password-secret")
	if err != nil {
		t.Fatal(err)
	}
	if result.Principal.Source != domain.AuthSourceRADIUS {
		t.Fatalf("source = %q, want RADIUS", result.Principal.Source)
	}
}
