package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/crypto/ssh"
	"gorm.io/gorm"

	"netconfig/internal/domain"
	"netconfig/internal/secret"
)

var jumpHostID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,63}$`)

type JumpHostModel struct {
	ID                   string `gorm:"primaryKey"`
	Name                 string
	Address              string
	Port                 int
	Username             string
	AuthMethod           string
	HostKeyPolicy        string
	TimeoutSeconds       int
	PasswordCiphertext   []byte
	PrivateKeyCiphertext []byte
	PassphraseCiphertext []byte
}

type JumpHostSecrets struct {
	Password   *string
	PrivateKey *string
	Passphrase *string
}

type JumpHostRepository struct {
	db     *gorm.DB
	cipher *secret.Cipher
}

func NewJumpHostRepository(db *gorm.DB, cipher *secret.Cipher) *JumpHostRepository {
	return &JumpHostRepository{db: db, cipher: cipher}
}

func jumpHostFromModel(model JumpHostModel) domain.JumpHost {
	return domain.JumpHost{
		ID: model.ID, Name: model.Name, Address: model.Address, Port: model.Port,
		Username: model.Username, AuthMethod: model.AuthMethod, HostKeyPolicy: model.HostKeyPolicy,
		TimeoutSeconds: model.TimeoutSeconds, PasswordSet: len(model.PasswordCiphertext) > 0,
		PrivateKeySet: len(model.PrivateKeyCiphertext) > 0, PassphraseSet: len(model.PassphraseCiphertext) > 0,
	}
}

func validateJumpHost(config domain.JumpHost) error {
	if !jumpHostID.MatchString(config.ID) || strings.TrimSpace(config.Name) == "" || strings.TrimSpace(config.Address) == "" {
		return errors.New("invalid jump host identity or address")
	}
	if config.Port < 1 || config.Port > 65535 || config.TimeoutSeconds < 1 || config.TimeoutSeconds > 300 {
		return errors.New("invalid jump host port or timeout")
	}
	if strings.TrimSpace(config.Username) == "" || (config.AuthMethod != "password" && config.AuthMethod != "key") {
		return errors.New("invalid jump host authentication")
	}
	if config.HostKeyPolicy == "" {
		return errors.New("jump host key policy is required")
	}
	return nil
}

func nonEmpty(value *string) bool {
	return value != nil && *value != ""
}

func (r *JumpHostRepository) encrypt(value *string) ([]byte, error) {
	if !nonEmpty(value) {
		return nil, nil
	}
	return r.cipher.Encrypt([]byte(*value))
}

func validatePrivateKey(privateKey, passphrase []byte) error {
	var err error
	if len(passphrase) > 0 {
		_, err = ssh.ParsePrivateKeyWithPassphrase(privateKey, passphrase)
	} else {
		_, err = ssh.ParsePrivateKey(privateKey)
	}
	if err != nil {
		return errors.New("invalid jump host private key or passphrase")
	}
	return nil
}

func (r *JumpHostRepository) SaveJumpHost(ctx context.Context, config domain.JumpHost, secrets JumpHostSecrets) (domain.JumpHost, error) {
	if err := validateJumpHost(config); err != nil {
		return domain.JumpHost{}, err
	}
	var existing JumpHostModel
	err := r.db.WithContext(ctx).First(&existing, "id = ?", config.ID).Error
	exists := err == nil
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.JumpHost{}, err
	}
	if config.AuthMethod == "password" && nonEmpty(secrets.Passphrase) {
		return domain.JumpHost{}, errors.New("passphrase requires key authentication")
	}
	if !exists && ((config.AuthMethod == "password" && !nonEmpty(secrets.Password)) || (config.AuthMethod == "key" && !nonEmpty(secrets.PrivateKey))) {
		return domain.JumpHost{}, errors.New("jump host authentication secret is required")
	}
	model := existing
	model.ID, model.Name, model.Address, model.Port = config.ID, config.Name, config.Address, config.Port
	model.Username, model.AuthMethod, model.HostKeyPolicy, model.TimeoutSeconds = config.Username, config.AuthMethod, config.HostKeyPolicy, config.TimeoutSeconds
	if nonEmpty(secrets.Password) {
		model.PasswordCiphertext, err = r.encrypt(secrets.Password)
		if err != nil {
			return domain.JumpHost{}, err
		}
	}
	if nonEmpty(secrets.PrivateKey) {
		model.PrivateKeyCiphertext, err = r.encrypt(secrets.PrivateKey)
		if err != nil {
			return domain.JumpHost{}, err
		}
	}
	if nonEmpty(secrets.Passphrase) {
		model.PassphraseCiphertext, err = r.encrypt(secrets.Passphrase)
		if err != nil {
			return domain.JumpHost{}, err
		}
	}
	if config.AuthMethod == "key" {
		privateKey, err := r.cipher.Decrypt(model.PrivateKeyCiphertext)
		if err != nil {
			return domain.JumpHost{}, errors.New("jump host private key is required")
		}
		var passphrase []byte
		if len(model.PassphraseCiphertext) > 0 {
			passphrase, err = r.cipher.Decrypt(model.PassphraseCiphertext)
			if err != nil {
				return domain.JumpHost{}, err
			}
		}
		if err := validatePrivateKey(privateKey, passphrase); err != nil {
			return domain.JumpHost{}, err
		}
		model.PasswordCiphertext = nil
	} else {
		model.PrivateKeyCiphertext, model.PassphraseCiphertext = nil, nil
	}
	if err := r.db.WithContext(ctx).Save(&model).Error; err != nil {
		return domain.JumpHost{}, err
	}
	return jumpHostFromModel(model), nil
}

func (r *JumpHostRepository) GetJumpHost(ctx context.Context, id string) (domain.JumpHost, error) {
	var model JumpHostModel
	if err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error; err != nil {
		return domain.JumpHost{}, err
	}
	return jumpHostFromModel(model), nil
}

func (r *JumpHostRepository) ListJumpHosts(ctx context.Context) ([]domain.JumpHost, error) {
	var models []JumpHostModel
	if err := r.db.WithContext(ctx).Order("name, id").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.JumpHost, 0, len(models))
	for _, model := range models {
		items = append(items, jumpHostFromModel(model))
	}
	return items, nil
}

func (r *JumpHostRepository) DeleteJumpHost(ctx context.Context, id string) error {
	var rules []AssignmentRuleModel
	if err := r.db.WithContext(ctx).Find(&rules).Error; err != nil {
		return err
	}
	for _, rule := range rules {
		var methods []domain.ConnectionMethod
		if err := json.Unmarshal([]byte(rule.MethodsJSON), &methods); err != nil {
			return fmt.Errorf("decode assignment rule %s: %w", rule.ID, err)
		}
		for _, method := range methods {
			if method.Transport == "ssh-jump" && method.JumpHostID == id {
				return fmt.Errorf("%w: jump host is referenced by assignment rule %s", ErrRecordInUse, rule.ID)
			}
		}
	}
	result := r.db.WithContext(ctx).Delete(&JumpHostModel{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
