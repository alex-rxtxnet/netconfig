package domain

import "time"

type AuthSource string

const (
	AuthSourceLocal  AuthSource = "local"
	AuthSourceLDAP   AuthSource = "ldap"
	AuthSourceRADIUS AuthSource = "radius"
)

type LDAPConfig struct {
	ID                  string          `json:"id"`
	Name                string          `json:"name"`
	Enabled             bool            `json:"enabled"`
	Priority            int             `json:"priority"`
	URL                 string          `json:"url"`
	BaseDN              string          `json:"base_dn"`
	BindDN              string          `json:"bind_dn"`
	BindPassword        string          `json:"-"`
	BindPasswordSet     bool            `json:"bind_password_set"`
	UserFilter          string          `json:"user_filter"`
	UsernameAttribute   string          `json:"username_attribute"`
	GroupRoleMap        map[string]Role `json:"group_role_map"`
	DefaultRole         Role            `json:"default_role"`
	SyncIntervalSeconds int             `json:"sync_interval_seconds"`
	TimeoutSeconds      int             `json:"timeout_seconds"`
	InsecureSkipVerify  bool            `json:"insecure_skip_verify"`
}

type RadiusServer struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	Enabled        bool            `json:"enabled"`
	Address        string          `json:"address"`
	Priority       int             `json:"priority"`
	Secret         string          `json:"-"`
	SecretSet      bool            `json:"secret_set"`
	TimeoutSeconds int             `json:"timeout_seconds"`
	RoleMap        map[string]Role `json:"role_map"`
	DefaultRole    Role            `json:"default_role"`
}

type AuthPolicy struct {
	LocalEnabled  bool     `json:"local_enabled"`
	LDAPEnabled   bool     `json:"ldap_enabled"`
	RADIUSEnabled bool     `json:"radius_enabled"`
	LocalTOTP     bool     `json:"local_totp"`
	LDAPTOTP      bool     `json:"ldap_totp"`
	RADIUSTOTP    bool     `json:"radius_totp"`
	Order         []string `json:"order"`
}

func (p AuthPolicy) MethodOrder() []string {
	if len(p.Order) == 0 {
		return []string{"local", "ldap", "radius"}
	}
	return p.Order
}

func ValidAuthMethodOrder(order []string) bool {
	if len(order) == 0 {
		return true
	}
	if len(order) != 3 {
		return false
	}
	seen := map[string]bool{}
	for _, method := range order {
		if seen[method] || (method != "local" && method != "ldap" && method != "radius") {
			return false
		}
		seen[method] = true
	}
	return true
}

type ExternalIdentity struct {
	ID           string
	ProviderID   string
	Username     string
	Source       AuthSource
	Role         Role
	TOTPSecret   string
	TOTPEnrolled bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type TOTPChallenge struct {
	ID         string
	TokenHash  string
	IdentityID string
	Source     AuthSource
	Username   string
	Role       Role
	Attempts   int
	ExpiresAt  time.Time
	ConsumedAt *time.Time
	CreatedAt  time.Time
}
