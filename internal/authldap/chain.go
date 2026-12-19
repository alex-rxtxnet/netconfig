package authldap

import "context"

type Authenticator interface {
	Authenticate(context.Context, string, string) (LDAPIdentity, error)
}

type Chain struct{ Servers []Authenticator }

func (c Chain) Authenticate(ctx context.Context, username, password string) (LDAPIdentity, error) {
	for _, server := range c.Servers {
		identity, err := server.Authenticate(ctx, username, password)
		if err == nil {
			return identity, nil
		}
	}
	return LDAPIdentity{}, ErrInvalidCredentials
}
