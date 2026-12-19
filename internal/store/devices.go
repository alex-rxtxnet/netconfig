package store

import (
	"context"
	"encoding/json"
	"errors"
	"netconfig/internal/domain"
	"netconfig/internal/profile"
	"netconfig/internal/secret"
	"netconfig/internal/transport"
	"time"

	"gorm.io/gorm"
)

type DeviceModel struct {
	ID                 string `gorm:"primaryKey"`
	Hostname           string
	Address            string
	Vendor             string
	Model              string
	ProfileName        string
	Transport          string
	Port               int
	MethodsJSON        string
	Username           string
	PasswordCiphertext []byte
	HostKeyPolicy      string
	Active             bool `gorm:"index"`
	Origin             string
	SourceID           string `gorm:"uniqueIndex:idx_device_source_external"`
	ExternalID         string `gorm:"uniqueIndex:idx_device_source_external"`
	Missing            bool
	SyncProtected      bool
	OverridesJSON      string
	DisabledReason     string
	CredentialGroupID  string
	EnableCredentialID string
	UpdatedBy          string
	UpdatedAt          time.Time
}

type DeviceRepository struct {
	db        *gorm.DB
	cipher    *secret.Cipher
	jumpHosts *JumpHostRepository
}

func NewDeviceRepository(db *gorm.DB, cipher *secret.Cipher) *DeviceRepository {
	return &DeviceRepository{db: db, cipher: cipher}
}

func (r *DeviceRepository) SetJumpHostRepository(repository *JumpHostRepository) {
	r.jumpHosts = repository
}

func deviceConfigFromModel(m DeviceModel) domain.DeviceConfig {
	origin := m.Origin
	if origin == "" {
		origin = "manual"
	}
	var overrides []string
	_ = json.Unmarshal([]byte(m.OverridesJSON), &overrides)
	if overrides == nil {
		overrides = []string{}
	}
	var methods []domain.ConnectionMethod
	_ = json.Unmarshal([]byte(m.MethodsJSON), &methods)
	methods = domain.NormalizeMethods(methods, m.Transport, m.Port)
	return domain.DeviceConfig{
		Device:    domain.Device{ID: m.ID, Hostname: m.Hostname, Address: m.Address, Vendor: m.Vendor, Model: m.Model, ProfileName: m.ProfileName},
		Transport: m.Transport, Port: m.Port, Methods: methods, Username: m.Username, HostKeyPolicy: m.HostKeyPolicy,
		PasswordSet: len(m.PasswordCiphertext) > 0, Active: m.Active, Origin: origin, SourceID: m.SourceID,
		ExternalID: m.ExternalID, Missing: m.Missing, SyncProtected: m.SyncProtected, Overrides: overrides,
		DisabledReason: m.DisabledReason, CredentialGroupID: m.CredentialGroupID, EnableCredentialID: m.EnableCredentialID, UpdatedBy: m.UpdatedBy, UpdatedAt: m.UpdatedAt,
	}
}

func (r *DeviceRepository) ListDevices(ctx context.Context, activeOnly bool) ([]domain.DeviceConfig, error) {
	query := r.db.WithContext(ctx).Model(&DeviceModel{})
	if activeOnly {
		query = query.Where("active = ?", true)
	}
	var models []DeviceModel
	if err := query.Order("hostname, id").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.DeviceConfig, len(models))
	for i, model := range models {
		items[i] = deviceConfigFromModel(model)
	}
	return items, nil
}

func (r *DeviceRepository) ListSourceDevices(ctx context.Context, activeOnly bool) ([]domain.DeviceConfig, error) {
	query := r.db.WithContext(ctx).Model(&DeviceModel{}).
		Joins("JOIN inventory_source_models ON inventory_source_models.id = device_models.source_id").
		Where("device_models.origin = ? AND inventory_source_models.active = ?", "source", true)
	if activeOnly {
		query = query.Where("device_models.active = ?", true)
	}
	var models []DeviceModel
	if err := query.Order("device_models.hostname, device_models.id").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.DeviceConfig, len(models))
	for i, model := range models {
		items[i] = deviceConfigFromModel(model)
	}
	return items, nil
}

func (r *DeviceRepository) SaveDevice(ctx context.Context, config domain.DeviceConfig, password *string) (domain.DeviceConfig, error) {
	var model DeviceModel
	err := r.db.WithContext(ctx).First(&model, "id = ?", config.ID).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.DeviceConfig{}, err
	}
	ciphertext := model.PasswordCiphertext
	if password != nil {
		ciphertext, err = r.cipher.Encrypt([]byte(*password))
		if err != nil {
			return domain.DeviceConfig{}, err
		}
	}
	origin := config.Origin
	if origin == "" {
		origin = "manual"
	}
	overrides, err := json.Marshal(config.Overrides)
	if err != nil {
		return domain.DeviceConfig{}, err
	}
	config.Methods = domain.NormalizeMethods(config.Methods, config.Transport, config.Port)
	if len(config.Methods) > 0 {
		config.Transport, config.Port = config.Methods[0].Transport, config.Methods[0].Port
	}
	methods, err := json.Marshal(config.Methods)
	if err != nil {
		return domain.DeviceConfig{}, err
	}
	model = DeviceModel{
		ID: config.ID, Hostname: config.Hostname, Address: config.Address, Vendor: config.Vendor, Model: config.Model,
		ProfileName: config.ProfileName, Transport: config.Transport, Port: config.Port, MethodsJSON: string(methods), Username: config.Username,
		PasswordCiphertext: ciphertext, HostKeyPolicy: config.HostKeyPolicy, Active: config.Active,
		Origin: origin, SourceID: config.SourceID, ExternalID: config.ExternalID, Missing: config.Missing,
		SyncProtected: config.SyncProtected, OverridesJSON: string(overrides), DisabledReason: config.DisabledReason,
		CredentialGroupID: config.CredentialGroupID, EnableCredentialID: config.EnableCredentialID, UpdatedBy: config.UpdatedBy, UpdatedAt: config.UpdatedAt,
	}
	if err = r.db.WithContext(ctx).Save(&model).Error; err != nil {
		return domain.DeviceConfig{}, err
	}
	return deviceConfigFromModel(model), nil
}

func (r *DeviceRepository) Target(ctx context.Context, id string) (transport.Target, error) {
	var model DeviceModel
	if err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error; err != nil {
		return transport.Target{}, err
	}
	var selected *domain.Profile
	if model.ProfileName != "" {
		var stored ProfileModel
		err := r.db.WithContext(ctx).First(&stored, "id = ? AND active = ?", model.ProfileName, true).Error
		if err == nil {
			parsed, parseErr := profile.Parse([]byte(stored.YAML))
			if parseErr != nil {
				return transport.Target{}, parseErr
			}
			selected = &parsed
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return transport.Target{}, err
		}
	}
	return r.target(ctx, model, selected)
}

func (r *DeviceRepository) TargetForProfile(ctx context.Context, id string, selected domain.Profile) (transport.Target, error) {
	var model DeviceModel
	if err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error; err != nil {
		return transport.Target{}, err
	}
	return r.target(ctx, model, &selected)
}

func (r *DeviceRepository) target(ctx context.Context, model DeviceModel, selected *domain.Profile) (transport.Target, error) {
	ciphertext := model.PasswordCiphertext
	username := model.Username
	var enablePasswords []string
	if model.CredentialGroupID != "" {
		var group CredentialGroupModel
		if err := r.db.WithContext(ctx).First(&group, "id = ?", model.CredentialGroupID).Error; err != nil {
			return transport.Target{}, err
		}
		ciphertext = group.SecretCiphertext
		username = group.Username
	}
	enableCredentialID := model.EnableCredentialID
	if selected != nil && selected.Enable.Enabled && selected.Enable.CredentialID != "" {
		enableCredentialID = selected.Enable.CredentialID
	}
	if enableCredentialID != "" {
		var enable EnableCredentialModel
		if err := r.db.WithContext(ctx).First(&enable, "id = ?", enableCredentialID).Error; err != nil {
			return transport.Target{}, err
		}
		if len(enable.SecretCiphertext) > 0 {
			decoded, err := decodeEnableSecrets(r.cipher, enable.SecretCiphertext)
			if err != nil {
				return transport.Target{}, err
			}
			enablePasswords = decoded
		}
	}
	if len(ciphertext) == 0 {
		return transport.Target{}, errors.New("device password is not set")
	}
	password, err := r.cipher.Decrypt(ciphertext)
	if err != nil {
		return transport.Target{}, err
	}
	base := transport.Target{Address: model.Address, Username: username, Password: string(password), EnablePasswords: enablePasswords, HostKey: model.HostKeyPolicy}
	var methods []domain.ConnectionMethod
	_ = json.Unmarshal([]byte(model.MethodsJSON), &methods)
	methods = domain.NormalizeMethods(methods, model.Transport, model.Port)
	for index, method := range methods {
		target := base
		target.Method, target.Port = method.Transport, method.Port
		target.Alternatives = nil
		target.JumpHost = nil
		if method.Transport == "ssh-jump" {
			if r.jumpHosts == nil || method.JumpHostID == "" {
				return transport.Target{}, errors.New("jump host is required for ssh-jump")
			}
			jumpHost, err := r.jumpHosts.JumpHostTarget(ctx, method.JumpHostID)
			if err != nil {
				return transport.Target{}, err
			}
			target.JumpHost = &jumpHost
		}
		if index == 0 {
			base = target
		} else {
			base.Alternatives = append(base.Alternatives, target)
		}
	}
	if base.Method == "" {
		base.Method, base.Port = model.Transport, model.Port
	}
	return base, nil
}
