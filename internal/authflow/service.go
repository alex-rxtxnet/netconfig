package authflow

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	authpkg "netconfig/internal/auth"
	"netconfig/internal/authldap"
	"netconfig/internal/authradius"
	"netconfig/internal/authtotp"
	"netconfig/internal/domain"
	"netconfig/internal/store"
)

var ErrInvalidCredentials = errors.New("invalid username or password")

type LDAPAuthenticator interface {
	Authenticate(context.Context, string, string) (authldap.LDAPIdentity, error)
}
type RADIUSAuthenticator interface {
	Authenticate(context.Context, string, string) (authradius.RadiusIdentity, string, error)
}

type LoginResult struct {
	Principal          authtotp.Principal
	TOTPRequired       bool
	ChallengeToken     string
	EnrollmentRequired bool
	Secret             string
	ProvisioningURI    string
	QRCode             string
}

type Service struct {
	users    *store.AuthRepository
	external *store.ExternalAuthRepository
	totp     *authtotp.Service
	LDAP     LDAPAuthenticator
	RADIUS   RADIUSAuthenticator
}

func NewService(users *store.AuthRepository, external *store.ExternalAuthRepository, totp *authtotp.Service) *Service {
	return &Service{users: users, external: external, totp: totp}
}

func (s *Service) Login(ctx context.Context, username, password string) (LoginResult, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return LoginResult{}, ErrInvalidCredentials
	}
	policy, err := s.external.LoadPolicy(ctx)
	if err != nil {
		return LoginResult{}, err
	}
	var principal authtotp.Principal
	authenticated := false
	for _, method := range policy.MethodOrder() {
		if authenticated {
			break
		}
		switch method {
		case "local":
			if policy.LocalEnabled {
				if user, localErr := s.users.UserByUsername(ctx, username); localErr == nil && (user.Source == "" || user.Source == domain.AuthSourceLocal) && user.Active && authpkg.VerifyPassword(user.PasswordHash, password) == nil {
					principal = authtotp.Principal{ID: user.ID, Username: user.Username, Role: user.Role, Source: domain.AuthSourceLocal}
					authenticated = true
				}
			}
		case "ldap":
			if policy.LDAPEnabled {
				configs, configErr := s.external.ListLDAP(ctx, true)
				if configErr != nil {
					return LoginResult{}, configErr
				}
				ldapEnabled := false
				for _, config := range configs {
					ldapEnabled = ldapEnabled || config.Enabled
				}
				if ldapEnabled && s.LDAP != nil {
					if identity, ldapErr := s.LDAP.Authenticate(ctx, username, password); ldapErr == nil {
						user, userErr := s.users.UserByUsername(ctx, identity.Username)
						now := time.Now().UTC()
						if store.IsNotFound(userErr) {
							user = domain.User{ID: uuid.NewString(), Username: identity.Username, Role: identity.Role, Active: true, Source: domain.AuthSourceLDAP, ExternalID: identity.ExternalID, CreatedAt: now, LastSyncedAt: &now}
							userErr = s.users.CreateUser(ctx, user)
						} else if userErr == nil && user.Source == domain.AuthSourceLDAP && user.Active {
							user.Role = identity.Role
							userErr = s.users.UpdateUser(ctx, user)
						} else if userErr == nil {
							userErr = ErrInvalidCredentials
						}
						if userErr != nil {
							return LoginResult{}, userErr
						}
						principal = authtotp.Principal{ID: user.ID, Username: user.Username, Role: user.Role, Source: domain.AuthSourceLDAP}
						authenticated = true
					}
				}
			}
		case "radius":
			if policy.RADIUSEnabled && s.RADIUS != nil {
				if identity, provider, radiusErr := s.RADIUS.Authenticate(ctx, username, password); radiusErr == nil {
					stored, identityErr := s.external.IdentityByProviderUsername(ctx, provider, username, false)
					if store.IsNotFound(identityErr) {
						stored = domain.ExternalIdentity{ID: uuid.NewString(), ProviderID: provider, Username: username, Source: domain.AuthSourceRADIUS, CreatedAt: time.Now().UTC()}
					} else if identityErr != nil {
						return LoginResult{}, identityErr
					}
					stored.ProviderID = provider
					stored.Username = username
					stored.Source = domain.AuthSourceRADIUS
					stored.Role = identity.Role
					if err := s.external.SaveIdentity(ctx, stored); err != nil {
						return LoginResult{}, err
					}
					principal = authtotp.Principal{ID: stored.ID, Username: username, Role: identity.Role, Source: domain.AuthSourceRADIUS}
					authenticated = true
				}
			}
		}
	}
	if !authenticated {
		return LoginResult{}, ErrInvalidCredentials
	}
	required := (principal.Source == domain.AuthSourceLocal && policy.LocalTOTP) || (principal.Source == domain.AuthSourceLDAP && policy.LDAPTOTP) || (principal.Source == domain.AuthSourceRADIUS && policy.RADIUSTOTP)
	if !required {
		return LoginResult{Principal: principal}, nil
	}
	challenge, err := s.totp.Begin(ctx, principal)
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Principal: principal, TOTPRequired: true, ChallengeToken: challenge.Token, EnrollmentRequired: challenge.EnrollmentRequired, Secret: challenge.Secret, ProvisioningURI: challenge.ProvisioningURI, QRCode: challenge.QRCode}, nil
}
