package authldap

import (
	"context"
	"errors"
	"testing"

	"github.com/go-ldap/ldap/v3"
	"netconfig/internal/domain"
)

type fakeConn struct {
	binds         [][2]string
	searches      []*ldap.SearchRequest
	searchResults []*ldap.SearchResult
	searchErr     error
	operations    []string
}

func (f *fakeConn) Bind(username, password string) error {
	f.binds = append(f.binds, [2]string{username, password})
	f.operations = append(f.operations, "bind:"+username)
	return nil
}
func (f *fakeConn) Search(req *ldap.SearchRequest) (*ldap.SearchResult, error) {
	f.searches = append(f.searches, req)
	f.operations = append(f.operations, "search")
	if f.searchErr != nil {
		return nil, f.searchErr
	}
	if len(f.searchResults) == 0 {
		return &ldap.SearchResult{}, nil
	}
	result := f.searchResults[0]
	f.searchResults = f.searchResults[1:]
	return result, nil
}
func (f *fakeConn) Close() error { return nil }

func TestClientEscapesUsernameAndBindsFoundUser(t *testing.T) {
	conn := &fakeConn{searchResults: []*ldap.SearchResult{
		{Entries: []*ldap.Entry{{DN: "uid=user,dc=test", Attributes: []*ldap.EntryAttribute{{Name: "uid", Values: []string{"user"}}}}}},
		{Entries: []*ldap.Entry{{DN: "cn=admins,dc=test", Attributes: []*ldap.EntryAttribute{{Name: "cn", Values: []string{"admins"}}}}}},
	}}
	client := NewClient(domain.LDAPConfig{BindDN: "cn=service,dc=test", BindPassword: "service-secret", BaseDN: "dc=test", UsernameAttribute: "uid", GroupRoleMap: map[string]domain.Role{"admins": domain.RoleAdmin}, DefaultRole: domain.RoleViewer})
	client.dial = func(context.Context, domain.LDAPConfig) (ldapConnection, error) { return conn, nil }
	identity, err := client.Authenticate(context.Background(), "u*)(uid=*", "user-secret")
	if err != nil {
		t.Fatal(err)
	}
	if identity.ExternalID != "uid=user,dc=test" || identity.Role != domain.RoleAdmin {
		t.Fatalf("identity = %+v", identity)
	}
	if got := conn.searches[0].Filter; got != "(uid=u\\2a\\29\\28uid=\\2a)" {
		t.Fatalf("unsafe filter %q", got)
	}
	if len(conn.binds) != 2 || conn.binds[1] != [2]string{"uid=user,dc=test", "user-secret"} {
		t.Fatalf("binds = %+v", conn.binds)
	}
	expected := []string{"bind:cn=service,dc=test", "search", "search", "bind:uid=user,dc=test"}
	if len(conn.operations) != len(expected) {
		t.Fatalf("operations = %v", conn.operations)
	}
	for i := range expected {
		if conn.operations[i] != expected[i] {
			t.Fatalf("operations = %v", conn.operations)
		}
	}
}

func TestClientRejectsEmptyPasswordAndSearchFailure(t *testing.T) {
	client := NewClient(domain.LDAPConfig{})
	if _, err := client.Authenticate(context.Background(), "user", ""); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("empty password: %v", err)
	}
	conn := &fakeConn{searchErr: errors.New("connection lost")}
	client = NewClient(domain.LDAPConfig{BaseDN: "dc=test", UsernameAttribute: "uid"})
	client.dial = func(context.Context, domain.LDAPConfig) (ldapConnection, error) { return conn, nil }
	if _, err := client.Authenticate(context.Background(), "user", "password"); err == nil {
		t.Fatal("expected search error")
	}
}
