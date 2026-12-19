package authldap

import (
	"context"
	"time"

	"github.com/google/uuid"
	"netconfig/internal/domain"
	"netconfig/internal/store"
)

type Directory interface {
	ListUsers(context.Context) ([]LDAPIdentity, error)
}

type MultiDirectory struct{ Directories []Directory }

func (d MultiDirectory) ListUsers(ctx context.Context) ([]LDAPIdentity, error) {
	var users []LDAPIdentity
	for _, directory := range d.Directories {
		items, err := directory.ListUsers(ctx)
		if err != nil {
			return nil, err
		}
		users = append(users, items...)
	}
	return users, nil
}

type Audit interface {
	AddLog(context.Context, domain.LogEvent) error
}

type SyncResult struct{ Created, Updated, Deleted int }

type Synchronizer struct {
	directory Directory
	users     *store.AuthRepository
	audit     Audit
	now       func() time.Time
}

func NewSynchronizer(directory Directory, users *store.AuthRepository, audit Audit) *Synchronizer {
	return &Synchronizer{directory: directory, users: users, audit: audit, now: time.Now}
}

func (s *Synchronizer) Sync(ctx context.Context) (SyncResult, error) {
	remote, err := s.directory.ListUsers(ctx)
	if err != nil {
		return SyncResult{}, err
	}
	now := s.now().UTC()
	users := make([]domain.User, 0, len(remote))
	for _, identity := range remote {
		users = append(users, domain.User{ID: uuid.NewString(), Username: identity.Username, Role: identity.Role, Active: true, Source: domain.AuthSourceLDAP, ExternalID: identity.ExternalID, CreatedAt: now, LastSyncedAt: &now})
	}
	result, err := s.users.SyncLDAPUsers(ctx, users, now)
	if err != nil {
		return SyncResult{}, err
	}
	if s.audit != nil {
		_ = s.audit.AddLog(ctx, domain.LogEvent{ID: uuid.NewString(), Time: now, Category: "audit", Action: "auth.ldap.sync", Result: "success", Subject: "ldap", Details: "LDAP users synchronized"})
	}
	return SyncResult(result), nil
}
