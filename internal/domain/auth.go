package domain

import "time"

type Role string

const (
	RoleViewer   Role = "viewer"
	RoleOperator Role = "operator"
	RoleAdmin    Role = "admin"
)

func (r Role) Valid() bool { return r == RoleViewer || r == RoleOperator || r == RoleAdmin }

type User struct {
	ID           string     `json:"id"`
	Username     string     `json:"username"`
	Role         Role       `json:"role"`
	Active       bool       `json:"active"`
	CreatedAt    time.Time  `json:"created_at"`
	Source       AuthSource `json:"source"`
	ExternalID   string     `json:"external_id,omitempty"`
	LastSyncedAt *time.Time `json:"last_synced_at,omitempty"`
	PasswordHash string     `json:"-"`
}

type Session struct {
	ID        string
	TokenHash string
	UserID    string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}
