package authldap

import (
	"context"
	"errors"
	"testing"

	"netconfig/internal/domain"
)

type authenticatorFunc func(context.Context, string, string) (LDAPIdentity, error)

func (f authenticatorFunc) Authenticate(ctx context.Context, username, password string) (LDAPIdentity, error) {
	return f(ctx, username, password)
}

func TestChainTriesServersInOrder(t *testing.T) {
	var calls []string
	chain := Chain{Servers: []Authenticator{
		authenticatorFunc(func(context.Context, string, string) (LDAPIdentity, error) {
			calls = append(calls, "plain")
			return LDAPIdentity{}, errors.New("unavailable")
		}),
		authenticatorFunc(func(context.Context, string, string) (LDAPIdentity, error) {
			calls = append(calls, "tls")
			return LDAPIdentity{ExternalID: "uid=user,dc=test", Username: "user", Role: domain.RoleAdmin}, nil
		}),
		authenticatorFunc(func(context.Context, string, string) (LDAPIdentity, error) {
			calls = append(calls, "unused")
			return LDAPIdentity{}, nil
		}),
	}}
	identity, err := chain.Authenticate(context.Background(), "user", "password")
	if err != nil || identity.Username != "user" {
		t.Fatalf("identity = %+v, err = %v", identity, err)
	}
	if len(calls) != 2 || calls[0] != "plain" || calls[1] != "tls" {
		t.Fatalf("calls = %v", calls)
	}
}

func TestChainRejectsAfterAllServersFail(t *testing.T) {
	chain := Chain{Servers: []Authenticator{authenticatorFunc(func(context.Context, string, string) (LDAPIdentity, error) {
		return LDAPIdentity{}, errors.New("unavailable")
	})}}
	if _, err := chain.Authenticate(context.Background(), "user", "bad"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("error = %v", err)
	}
}
