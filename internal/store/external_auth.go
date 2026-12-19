package store

import (
	"context"
	"encoding/json"
	"errors"
	"netconfig/internal/domain"
	"netconfig/internal/secret"
	"time"

	"gorm.io/gorm"
)

type LDAPConfigModel struct {
	ID                     string `gorm:"primaryKey"`
	Name                   string
	Enabled                bool
	Priority               int
	URL                    string
	BaseDN                 string
	BindDN                 string
	BindPasswordCiphertext []byte
	UserFilter             string
	UsernameAttribute      string
	GroupRoleMapJSON       string
	DefaultRole            string
	SyncIntervalSeconds    int
	TimeoutSeconds         int
	InsecureSkipVerify     bool
	UpdatedAt              time.Time
}

type RadiusServerModel struct {
	ID               string `gorm:"primaryKey"`
	Name             string
	Enabled          bool
	Address          string
	Priority         int
	SecretCiphertext []byte
	TimeoutSeconds   int
	RoleMapJSON      string
	DefaultRole      string
	UpdatedAt        time.Time
}

type AuthPolicyModel struct {
	ID            string `gorm:"primaryKey"`
	LocalEnabled  bool
	LDAPEnabled   bool
	RADIUSEnabled bool
	LocalTOTP     bool
	LDAPTOTP      bool
	RADIUSTOTP    bool
	OrderJSON     string
	UpdatedAt     time.Time
}

type ExternalIdentityModel struct {
	ID                   string `gorm:"primaryKey"`
	ProviderID           string `gorm:"uniqueIndex:idx_external_provider_user"`
	Username             string `gorm:"uniqueIndex:idx_external_provider_user;index"`
	Source               string
	Role                 string
	TOTPSecretCiphertext []byte
	TOTPEnrolled         bool
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type TOTPChallengeModel struct {
	ID         string `gorm:"primaryKey"`
	TokenHash  string `gorm:"uniqueIndex"`
	IdentityID string `gorm:"index"`
	Source     string
	Username   string
	Role       string
	Attempts   int
	ExpiresAt  time.Time `gorm:"index"`
	ConsumedAt *time.Time
	CreatedAt  time.Time
}

type ExternalAuthRepository struct {
	db     *gorm.DB
	cipher *secret.Cipher
}

func NewExternalAuthRepository(db *gorm.DB, cipher *secret.Cipher) *ExternalAuthRepository {
	return &ExternalAuthRepository{db: db, cipher: cipher}
}

func roleMapJSON(values map[string]domain.Role) string {
	data, _ := json.Marshal(values)
	return string(data)
}

func parseRoleMap(value string) map[string]domain.Role {
	result := map[string]domain.Role{}
	_ = json.Unmarshal([]byte(value), &result)
	return result
}

func (r *ExternalAuthRepository) SaveLDAP(ctx context.Context, cfg domain.LDAPConfig) error {
	if cfg.ID == "" {
		cfg.ID = "default"
	}
	var old LDAPConfigModel
	err := r.db.WithContext(ctx).First(&old, "id = ?", cfg.ID).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	ciphertext := old.BindPasswordCiphertext
	if cfg.BindPassword != "" {
		ciphertext, err = r.cipher.Encrypt([]byte(cfg.BindPassword))
		if err != nil {
			return err
		}
	}
	model := LDAPConfigModel{ID: cfg.ID, Name: cfg.Name, Enabled: cfg.Enabled, Priority: cfg.Priority, URL: cfg.URL, BaseDN: cfg.BaseDN, BindDN: cfg.BindDN, BindPasswordCiphertext: ciphertext, UserFilter: cfg.UserFilter, UsernameAttribute: cfg.UsernameAttribute, GroupRoleMapJSON: roleMapJSON(cfg.GroupRoleMap), DefaultRole: string(cfg.DefaultRole), SyncIntervalSeconds: cfg.SyncIntervalSeconds, TimeoutSeconds: cfg.TimeoutSeconds, InsecureSkipVerify: cfg.InsecureSkipVerify, UpdatedAt: time.Now().UTC()}
	return r.db.WithContext(ctx).Save(&model).Error
}

func (r *ExternalAuthRepository) ldapFromModel(ctx context.Context, model LDAPConfigModel, reveal bool) (domain.LDAPConfig, error) {
	cfg := domain.LDAPConfig{ID: model.ID, Name: model.Name, Enabled: model.Enabled, Priority: model.Priority, URL: model.URL, BaseDN: model.BaseDN, BindDN: model.BindDN, BindPasswordSet: len(model.BindPasswordCiphertext) > 0, UserFilter: model.UserFilter, UsernameAttribute: model.UsernameAttribute, GroupRoleMap: parseRoleMap(model.GroupRoleMapJSON), DefaultRole: domain.Role(model.DefaultRole), SyncIntervalSeconds: model.SyncIntervalSeconds, TimeoutSeconds: model.TimeoutSeconds, InsecureSkipVerify: model.InsecureSkipVerify}
	if reveal && len(model.BindPasswordCiphertext) > 0 {
		plain, err := r.cipher.Decrypt(model.BindPasswordCiphertext)
		if err != nil {
			return domain.LDAPConfig{}, err
		}
		cfg.BindPassword = string(plain)
	}
	return cfg, nil
}

func (r *ExternalAuthRepository) LoadLDAP(ctx context.Context, reveal bool) (domain.LDAPConfig, error) {
	var model LDAPConfigModel
	err := r.db.WithContext(ctx).First(&model, "id = ?", "default").Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.LDAPConfig{ID: "default", UserFilter: "(objectClass=inetOrgPerson)", UsernameAttribute: "uid", DefaultRole: domain.RoleViewer, SyncIntervalSeconds: 300, TimeoutSeconds: 10}, nil
	}
	if err != nil {
		return domain.LDAPConfig{}, err
	}
	return r.ldapFromModel(ctx, model, reveal)
}

func (r *ExternalAuthRepository) ListLDAP(ctx context.Context, reveal bool) ([]domain.LDAPConfig, error) {
	var models []LDAPConfigModel
	if err := r.db.WithContext(ctx).Order("priority ASC, name ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	result := make([]domain.LDAPConfig, 0, len(models))
	for _, model := range models {
		cfg, err := r.ldapFromModel(ctx, model, reveal)
		if err != nil {
			return nil, err
		}
		result = append(result, cfg)
	}
	return result, nil
}

func (r *ExternalAuthRepository) DeleteLDAP(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&LDAPConfigModel{ID: id}).Error
}

func (r *ExternalAuthRepository) SaveRADIUS(ctx context.Context, server domain.RadiusServer) error {
	var old RadiusServerModel
	err := r.db.WithContext(ctx).First(&old, "id = ?", server.ID).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	ciphertext := old.SecretCiphertext
	if server.Secret != "" {
		ciphertext, err = r.cipher.Encrypt([]byte(server.Secret))
		if err != nil {
			return err
		}
	}
	model := RadiusServerModel{ID: server.ID, Name: server.Name, Enabled: server.Enabled, Address: server.Address, Priority: server.Priority, SecretCiphertext: ciphertext, TimeoutSeconds: server.TimeoutSeconds, RoleMapJSON: roleMapJSON(server.RoleMap), DefaultRole: string(server.DefaultRole), UpdatedAt: time.Now().UTC()}
	return r.db.WithContext(ctx).Save(&model).Error
}

func (r *ExternalAuthRepository) ListRADIUS(ctx context.Context, reveal bool) ([]domain.RadiusServer, error) {
	var models []RadiusServerModel
	if err := r.db.WithContext(ctx).Order("priority ASC, name ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	result := make([]domain.RadiusServer, 0, len(models))
	for _, model := range models {
		item := domain.RadiusServer{ID: model.ID, Name: model.Name, Enabled: model.Enabled, Address: model.Address, Priority: model.Priority, SecretSet: len(model.SecretCiphertext) > 0, TimeoutSeconds: model.TimeoutSeconds, RoleMap: parseRoleMap(model.RoleMapJSON), DefaultRole: domain.Role(model.DefaultRole)}
		if reveal && len(model.SecretCiphertext) > 0 {
			plain, err := r.cipher.Decrypt(model.SecretCiphertext)
			if err != nil {
				return nil, err
			}
			item.Secret = string(plain)
		}
		result = append(result, item)
	}
	return result, nil
}

func (r *ExternalAuthRepository) DeleteRADIUS(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&RadiusServerModel{ID: id}).Error
}

func (r *ExternalAuthRepository) SavePolicy(ctx context.Context, policy domain.AuthPolicy) error {
	order, _ := json.Marshal(policy.MethodOrder())
	model := AuthPolicyModel{ID: "default", LocalEnabled: policy.LocalEnabled, LDAPEnabled: policy.LDAPEnabled, RADIUSEnabled: policy.RADIUSEnabled, LocalTOTP: policy.LocalTOTP, LDAPTOTP: policy.LDAPTOTP, RADIUSTOTP: policy.RADIUSTOTP, OrderJSON: string(order), UpdatedAt: time.Now().UTC()}
	return r.db.WithContext(ctx).Save(&model).Error
}

func (r *ExternalAuthRepository) LoadPolicy(ctx context.Context) (domain.AuthPolicy, error) {
	var model AuthPolicyModel
	err := r.db.WithContext(ctx).First(&model, "id = ?", "default").Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.AuthPolicy{LocalEnabled: true, Order: []string{"local", "ldap", "radius"}}, nil
	}
	var order []string
	_ = json.Unmarshal([]byte(model.OrderJSON), &order)
	return domain.AuthPolicy{LocalEnabled: model.LocalEnabled, LDAPEnabled: model.LDAPEnabled, RADIUSEnabled: model.RADIUSEnabled, LocalTOTP: model.LocalTOTP, LDAPTOTP: model.LDAPTOTP, RADIUSTOTP: model.RADIUSTOTP, Order: domain.AuthPolicy{Order: order}.MethodOrder()}, err
}
