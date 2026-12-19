package authradius

import (
	"context"
	"errors"
	"testing"

	"layeh.com/radius"
	"layeh.com/radius/rfc2865"
	"netconfig/internal/domain"
)

func TestClientRejectsAccessChallenge(t *testing.T) {
	client := NewClient(domain.RadiusServer{ID: "one", Secret: "response-secret"})
	client.exchange = func(context.Context, *radius.Packet, string, string) (*radius.Packet, error) {
		return radius.New(radius.CodeAccessChallenge, []byte("response-secret")), nil
	}
	if _, _, err := client.Authenticate(context.Background(), "user", "password"); !errors.Is(err, ErrChallengeUnsupported) {
		t.Fatalf("error = %v", err)
	}
}

func TestClientMapsAcceptedAttributes(t *testing.T) {
	client := NewClient(domain.RadiusServer{ID: "one", Secret: "response-secret", RoleMap: map[string]domain.Role{"netconfig-admin": domain.RoleAdmin}, DefaultRole: domain.RoleViewer})
	client.exchange = func(_ context.Context, request *radius.Packet, _, _ string) (*radius.Packet, error) {
		if got := rfc2865.UserName_GetString(request); got != "user" {
			t.Fatalf("username = %q", got)
		}
		response := radius.New(radius.CodeAccessAccept, []byte("response-secret"))
		if err := rfc2865.Class_SetString(response, "netconfig-admin"); err != nil {
			t.Fatal(err)
		}
		return response, nil
	}
	identity, provider, err := client.Authenticate(context.Background(), "user", "password")
	if err != nil || identity.Role != domain.RoleAdmin || provider != "one" {
		t.Fatalf("result = %+v %q %v", identity, provider, err)
	}
}
