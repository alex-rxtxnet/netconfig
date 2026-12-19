package authldap

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"netconfig/internal/domain"
	"netconfig/internal/store"
)

type fakeDirectory struct {
	users []LDAPIdentity
	err   error
}

func (f fakeDirectory) ListUsers(context.Context) ([]LDAPIdentity, error) { return f.users, f.err }

type syncAudit struct{ events []domain.LogEvent }

func (a *syncAudit) AddLog(_ context.Context, event domain.LogEvent) error {
	a.events = append(a.events, event)
	return nil
}

func openSyncRepo(t *testing.T) *store.AuthRepository {
	t.Helper()
	db, err := store.Open(context.Background(), fmt.Sprintf("file:ldap-sync-%s?mode=memory&cache=shared", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	return store.NewAuthRepository(db)
}

func TestSyncRecreatesLocalDeletionAndRemovesLDAPDeletion(t *testing.T) {
	users := openSyncRepo(t)
	directory := &fakeDirectory{users: []LDAPIdentity{{ExternalID: "uid=one,dc=test", Username: "one", Role: domain.RoleViewer}}}
	audit := &syncAudit{}
	sync := NewSynchronizer(directory, users, audit)
	if _, err := sync.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	created, err := users.UserByUsername(context.Background(), "one")
	if err != nil {
		t.Fatal(err)
	}
	if err := users.CreateSession(context.Background(), domain.Session{ID: "s1", TokenHash: "hash", UserID: created.ID, ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := users.DeleteUser(context.Background(), created.ID); err != nil {
		t.Fatal(err)
	}
	directory.users[0].Role = domain.RoleOperator
	if _, err := sync.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	recreated, err := users.UserByUsername(context.Background(), "one")
	if err != nil || recreated.Role != domain.RoleOperator {
		t.Fatalf("LDAP user was not recreated: %+v %v", recreated, err)
	}
	directory.users = nil
	if _, err := sync.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := users.UserByUsername(context.Background(), "one"); !store.IsNotFound(err) {
		t.Fatalf("deleted LDAP user remains: %v", err)
	}
	if len(audit.events) != 3 {
		t.Fatalf("audit events = %d", len(audit.events))
	}
}

func TestMultiDirectoryCombinesOnlyCompleteSnapshots(t *testing.T) {
	first := fakeDirectory{users: []LDAPIdentity{{ExternalID: "uid=one,dc=one", Username: "one"}}}
	second := fakeDirectory{users: []LDAPIdentity{{ExternalID: "uid=two,dc=two", Username: "two"}}}
	directory := MultiDirectory{Directories: []Directory{first, second}}
	users, err := directory.ListUsers(context.Background())
	if err != nil || len(users) != 2 {
		t.Fatalf("users = %+v, err = %v", users, err)
	}
	second.err = errors.New("TLS failed")
	directory.Directories[1] = second
	if _, err := directory.ListUsers(context.Background()); err == nil {
		t.Fatal("partial snapshot accepted")
	}
}

func TestSyncFailureAndLocalUsersAreSafe(t *testing.T) {
	users := openSyncRepo(t)
	local := domain.User{ID: "local", Username: "local", Role: domain.RoleAdmin, Active: true}
	if err := users.CreateUser(context.Background(), local); err != nil {
		t.Fatal(err)
	}
	directory := &fakeDirectory{users: []LDAPIdentity{{ExternalID: "uid=one,dc=test", Username: "one", Role: domain.RoleViewer}}}
	sync := NewSynchronizer(directory, users, &syncAudit{})
	if _, err := sync.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	directory.err = errors.New("incomplete LDAP response")
	if _, err := sync.Sync(context.Background()); err == nil {
		t.Fatal("expected sync error")
	}
	if _, err := users.UserByUsername(context.Background(), "one"); err != nil {
		t.Fatal("incomplete response deleted LDAP user")
	}
	if _, err := users.UserByUsername(context.Background(), "local"); err != nil {
		t.Fatal("local user was removed")
	}
}
