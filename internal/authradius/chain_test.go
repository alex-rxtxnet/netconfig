package authradius

import (
	"context"
	"errors"
	"testing"

	"netconfig/internal/domain"
)

type fakeRadius struct {
	id       string
	identity RadiusIdentity
	err      error
	calls    int
}

func (f *fakeRadius) Authenticate(context.Context, string, string) (RadiusIdentity, string, error) {
	f.calls++
	return f.identity, f.id, f.err
}

func TestChainFallsBackInPriorityOrder(t *testing.T) {
	first := &fakeRadius{id: "first", err: ErrReject}
	second := &fakeRadius{id: "second", identity: RadiusIdentity{Role: domain.RoleAdmin}}
	chain := Chain{Servers: []Authenticator{first, second}}
	got, provider, err := chain.Authenticate(context.Background(), "user", "password")
	if err != nil || got.Role != domain.RoleAdmin || provider != "second" {
		t.Fatalf("unexpected result: %+v %q %v", got, provider, err)
	}
	if first.calls != 1 || second.calls != 1 {
		t.Fatalf("calls = %d, %d", first.calls, second.calls)
	}
}

func TestChainReturnsGenericErrorAfterAllFailures(t *testing.T) {
	chain := Chain{Servers: []Authenticator{&fakeRadius{id: "first", err: errors.New("timeout")}, &fakeRadius{id: "second", err: ErrReject}}}
	if _, _, err := chain.Authenticate(context.Background(), "user", "bad"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("error = %v", err)
	}
}

func TestRoleMappingUsesClassAndFilterID(t *testing.T) {
	server := domain.RadiusServer{RoleMap: map[string]domain.Role{"netconfig-admin": domain.RoleAdmin, "netconfig-operator": domain.RoleOperator}, DefaultRole: domain.RoleViewer}
	if role := roleFromAttributes([]string{"unrelated", "netconfig-operator"}, []string{"netconfig-admin"}, server); role != domain.RoleOperator {
		t.Fatalf("role = %q", role)
	}
	if role := roleFromAttributes(nil, nil, server); role != domain.RoleViewer {
		t.Fatalf("default role = %q", role)
	}
}
