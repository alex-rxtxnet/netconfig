package authradius

import (
	"context"
	"crypto/hmac"
	"crypto/md5" //nolint:gosec -- RADIUS Message-Authenticator mandates HMAC-MD5.
	"errors"
	"fmt"
	"time"

	"layeh.com/radius"
	"layeh.com/radius/rfc2865"
	"layeh.com/radius/rfc2869"
	"netconfig/internal/domain"
)

var (
	ErrReject               = errors.New("RADIUS access rejected")
	ErrInvalidCredentials   = ErrReject
	ErrChallengeUnsupported = errors.New("RADIUS Access-Challenge is unsupported")
)

type RadiusIdentity struct {
	Username string
	Role     domain.Role
}

type Client struct {
	server   domain.RadiusServer
	exchange func(context.Context, *radius.Packet, string, string) (*radius.Packet, error)
}

func NewClient(server domain.RadiusServer) *Client {
	client := &Client{server: server}
	client.exchange = func(ctx context.Context, packet *radius.Packet, address, secret string) (*radius.Packet, error) {
		packet.Secret = []byte(secret)
		return radius.Exchange(ctx, packet, address)
	}
	return client
}

func (c *Client) Authenticate(ctx context.Context, username, password string) (RadiusIdentity, string, error) {
	if username == "" || password == "" || c.server.Secret == "" {
		return RadiusIdentity{}, c.server.ID, ErrReject
	}
	if c.server.DefaultRole == "" {
		c.server.DefaultRole = domain.RoleViewer
	}
	timeout := c.server.TimeoutSeconds
	if timeout <= 0 {
		timeout = 5
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()
	packet := radius.New(radius.CodeAccessRequest, []byte(c.server.Secret))
	if err := rfc2865.UserName_SetString(packet, username); err != nil {
		return RadiusIdentity{}, c.server.ID, err
	}
	if err := rfc2865.UserPassword_SetString(packet, password); err != nil {
		return RadiusIdentity{}, c.server.ID, err
	}
	if err := rfc2869.MessageAuthenticator_Set(packet, make([]byte, 16)); err != nil {
		return RadiusIdentity{}, c.server.ID, err
	}
	unsigned, err := packet.MarshalBinary()
	if err != nil {
		return RadiusIdentity{}, c.server.ID, err
	}
	mac := hmac.New(md5.New, []byte(c.server.Secret))
	_, _ = mac.Write(unsigned)
	if err := rfc2869.MessageAuthenticator_Set(packet, mac.Sum(nil)); err != nil {
		return RadiusIdentity{}, c.server.ID, err
	}
	response, err := c.exchange(ctx, packet, c.server.Address, c.server.Secret)
	if err != nil {
		return RadiusIdentity{}, c.server.ID, fmt.Errorf("RADIUS exchange: %w", err)
	}
	switch response.Code {
	case radius.CodeAccessReject:
		return RadiusIdentity{}, c.server.ID, ErrReject
	case radius.CodeAccessChallenge:
		return RadiusIdentity{}, c.server.ID, ErrChallengeUnsupported
	case radius.CodeAccessAccept:
		class, err := rfc2865.Class_GetStrings(response)
		if err != nil {
			return RadiusIdentity{}, c.server.ID, fmt.Errorf("RADIUS Class: %w", err)
		}
		filters, err := rfc2865.FilterID_GetStrings(response)
		if err != nil {
			return RadiusIdentity{}, c.server.ID, fmt.Errorf("RADIUS Filter-Id: %w", err)
		}
		return RadiusIdentity{Username: username, Role: roleFromAttributes(class, filters, c.server)}, c.server.ID, nil
	default:
		return RadiusIdentity{}, c.server.ID, fmt.Errorf("unexpected RADIUS response code %s", response.Code)
	}
}

func roleFromAttributes(class, filters []string, server domain.RadiusServer) domain.Role {
	role := server.DefaultRole
	if role == "" {
		role = domain.RoleViewer
	}
	for _, values := range [][]string{class, filters} {
		for _, value := range values {
			if candidate, ok := server.RoleMap[value]; ok {
				return candidate
			}
		}
	}
	return role
}
