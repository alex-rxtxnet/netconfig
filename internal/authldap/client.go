package authldap

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-ldap/ldap/v3"
	"netconfig/internal/domain"
)

var ErrInvalidCredentials = errors.New("invalid LDAP credentials")

type LDAPIdentity struct {
	ExternalID string
	Username   string
	Role       domain.Role
}

type ldapConnection interface {
	Bind(username, password string) error
	Search(request *ldap.SearchRequest) (*ldap.SearchResult, error)
	Close() error
}

type Client struct {
	config domain.LDAPConfig
	dial   func(context.Context, domain.LDAPConfig) (ldapConnection, error)
}

func NewClient(config domain.LDAPConfig) *Client {
	client := &Client{config: normalizedConfig(config)}
	client.dial = dialLDAP
	return client
}

func normalizedConfig(config domain.LDAPConfig) domain.LDAPConfig {
	if config.UsernameAttribute == "" {
		config.UsernameAttribute = "uid"
	}
	if config.TimeoutSeconds <= 0 {
		config.TimeoutSeconds = 10
	}
	if config.DefaultRole == "" {
		config.DefaultRole = domain.RoleViewer
	}
	return config
}

func dialLDAP(ctx context.Context, config domain.LDAPConfig) (ldapConnection, error) {
	config = normalizedConfig(config)
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(config.TimeoutSeconds)*time.Second)
		defer cancel()
	}
	conn, err := ldap.DialURL(config.URL, ldap.DialWithTLSConfig(&tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: config.InsecureSkipVerify})) //nolint:gosec -- explicitly configured for test/self-signed LDAP.
	if err != nil {
		return nil, fmt.Errorf("LDAP connect: %w", err)
	}
	conn.SetTimeout(time.Duration(config.TimeoutSeconds) * time.Second)
	return conn, nil
}

func (c *Client) connect(ctx context.Context) (ldapConnection, error) {
	conn, err := c.dial(ctx, c.config)
	if err != nil {
		return nil, err
	}
	if c.config.BindDN != "" {
		if err := conn.Bind(c.config.BindDN, c.config.BindPassword); err != nil {
			conn.Close()
			return nil, fmt.Errorf("LDAP service bind: %w", err)
		}
	}
	return conn, nil
}

func userFilter(config domain.LDAPConfig, username string) string {
	if config.UserFilter == "" {
		return fmt.Sprintf("(%s=%s)", config.UsernameAttribute, ldap.EscapeFilter(username))
	}
	if strings.Contains(config.UserFilter, "%s") {
		return fmt.Sprintf(config.UserFilter, ldap.EscapeFilter(username))
	}
	return fmt.Sprintf("(&%s(%s=%s))", config.UserFilter, config.UsernameAttribute, ldap.EscapeFilter(username))
}

func (c *Client) Authenticate(ctx context.Context, username, password string) (LDAPIdentity, error) {
	if username == "" || password == "" {
		return LDAPIdentity{}, ErrInvalidCredentials
	}
	conn, err := c.connect(ctx)
	if err != nil {
		return LDAPIdentity{}, err
	}
	defer conn.Close()
	result, err := conn.Search(ldap.NewSearchRequest(c.config.BaseDN, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 2, int(c.config.TimeoutSeconds), false, userFilter(c.config, username), []string{c.config.UsernameAttribute, "memberOf"}, nil))
	if err != nil {
		return LDAPIdentity{}, fmt.Errorf("LDAP user search: %w", err)
	}
	if len(result.Entries) != 1 {
		return LDAPIdentity{}, ErrInvalidCredentials
	}
	entry := result.Entries[0]
	name := entry.GetAttributeValue(c.config.UsernameAttribute)
	if name == "" {
		name = username
	}
	groups := entry.GetAttributeValues("memberOf")
	if len(groups) == 0 {
		groupResult, searchErr := conn.Search(ldap.NewSearchRequest(c.config.BaseDN, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, int(c.config.TimeoutSeconds), false, fmt.Sprintf("(member=%s)", ldap.EscapeFilter(entry.DN)), []string{"cn"}, nil))
		if searchErr != nil {
			return LDAPIdentity{}, fmt.Errorf("LDAP group search: %w", searchErr)
		}
		for _, group := range groupResult.Entries {
			groups = append(groups, group.DN, group.GetAttributeValue("cn"))
		}
	}
	if err := conn.Bind(entry.DN, password); err != nil {
		if ldap.IsErrorWithCode(err, ldap.LDAPResultInvalidCredentials) {
			return LDAPIdentity{}, ErrInvalidCredentials
		}
		return LDAPIdentity{}, fmt.Errorf("LDAP user bind: %w", err)
	}
	return LDAPIdentity{ExternalID: entry.DN, Username: name, Role: roleForGroups(groups, c.config)}, nil
}

func (c *Client) ListUsers(ctx context.Context) ([]LDAPIdentity, error) {
	conn, err := c.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	filter := c.config.UserFilter
	if filter == "" {
		filter = "(objectClass=inetOrgPerson)"
	}
	if strings.Contains(filter, "%s") {
		filter = fmt.Sprintf(filter, "*")
	}
	result, err := conn.Search(ldap.NewSearchRequest(c.config.BaseDN, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, int(c.config.TimeoutSeconds), false, filter, []string{c.config.UsernameAttribute, "memberOf"}, nil))
	if err != nil {
		return nil, fmt.Errorf("LDAP user list: %w", err)
	}
	users := make([]LDAPIdentity, 0, len(result.Entries))
	for _, entry := range result.Entries {
		username := entry.GetAttributeValue(c.config.UsernameAttribute)
		if entry.DN == "" || username == "" {
			return nil, errors.New("LDAP response contains incomplete user")
		}
		groups := entry.GetAttributeValues("memberOf")
		if len(groups) == 0 {
			groupResult, searchErr := conn.Search(ldap.NewSearchRequest(c.config.BaseDN, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, int(c.config.TimeoutSeconds), false, fmt.Sprintf("(member=%s)", ldap.EscapeFilter(entry.DN)), []string{"cn"}, nil))
			if searchErr != nil {
				return nil, fmt.Errorf("LDAP group list: %w", searchErr)
			}
			for _, group := range groupResult.Entries {
				groups = append(groups, group.DN, group.GetAttributeValue("cn"))
			}
		}
		users = append(users, LDAPIdentity{ExternalID: entry.DN, Username: username, Role: roleForGroups(groups, c.config)})
	}
	return users, nil
}

func roleForGroups(groups []string, config domain.LDAPConfig) domain.Role {
	role := config.DefaultRole
	for _, group := range groups {
		candidate, ok := config.GroupRoleMap[group]
		if !ok {
			continue
		}
		if roleRank(candidate) > roleRank(role) {
			role = candidate
		}
	}
	return role
}
func roleRank(role domain.Role) int {
	switch role {
	case domain.RoleAdmin:
		return 3
	case domain.RoleOperator:
		return 2
	case domain.RoleViewer:
		return 1
	default:
		return 0
	}
}
