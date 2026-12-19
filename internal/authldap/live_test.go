package authldap

import (
	"context"
	"os"
	"testing"

	"netconfig/internal/domain"
)

func TestLiveLDAP(t *testing.T) {
	if os.Getenv("NETCONFIG_TEST_LDAP") == "" {
		t.Skip("set NETCONFIG_TEST_LDAP to run the isolated lab check")
	}
	client := NewClient(domain.LDAPConfig{URL: os.Getenv("NETCONFIG_TEST_LDAP"), BaseDN: "dc=netconfig,dc=test", BindDN: "cn=admin,dc=netconfig,dc=test", BindPassword: os.Getenv("NETCONFIG_TEST_LDAP_PASSWORD"), UsernameAttribute: "uid", UserFilter: "(objectClass=inetOrgPerson)", InsecureSkipVerify: os.Getenv("NETCONFIG_TEST_LDAP_INSECURE") == "1", GroupRoleMap: map[string]domain.Role{"netconfig-admins": domain.RoleAdmin}})
	users, err := client.ListUsers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(users) == 0 {
		t.Fatal("LDAP returned no users")
	}
	if password := os.Getenv("NETCONFIG_TEST_LDAP_USER_PASSWORD"); password != "" {
		identity, err := client.Authenticate(context.Background(), "ldap-admin", password)
		if err != nil {
			t.Fatal(err)
		}
		if identity.Role != domain.RoleAdmin {
			t.Fatalf("role = %q", identity.Role)
		}
	}
}
