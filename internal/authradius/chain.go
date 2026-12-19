package authradius

import "context"

type Authenticator interface {
	Authenticate(context.Context, string, string) (RadiusIdentity, string, error)
}

type Chain struct{ Servers []Authenticator }

func (c Chain) Authenticate(ctx context.Context, username, password string) (RadiusIdentity, string, error) {
	var lastProvider string
	for _, server := range c.Servers {
		identity, provider, err := server.Authenticate(ctx, username, password)
		lastProvider = provider
		if err == nil {
			return identity, provider, nil
		}
	}
	return RadiusIdentity{}, lastProvider, ErrInvalidCredentials
}
