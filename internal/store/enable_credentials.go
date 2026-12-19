package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"netconfig/internal/domain"
	"netconfig/internal/profile"
	"netconfig/internal/secret"

	"gorm.io/gorm"
)

var ErrInvalidEnableSecrets = errors.New("invalid enable secrets")

type EnableCredentialModel struct {
	ID               string `gorm:"primaryKey"`
	Name             string
	SecretCiphertext []byte
}

type EnableSecretUpdate struct {
	Secrets             *[]string
	AddSecrets          []string
	RemoveSecretIndexes []int
}

func enableCredentialFromModel(model EnableCredentialModel, count int) domain.EnableCredential {
	return domain.EnableCredential{ID: model.ID, Name: model.Name, SecretSet: count > 0, SecretCount: count}
}

func validateEnableSecrets(values []string) error {
	if len(values) == 0 {
		return fmt.Errorf("%w: at least one secret is required", ErrInvalidEnableSecrets)
	}
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%w: empty secret", ErrInvalidEnableSecrets)
		}
		if _, exists := seen[value]; exists {
			return fmt.Errorf("%w: duplicate secret", ErrInvalidEnableSecrets)
		}
		seen[value] = struct{}{}
	}
	return nil
}

func encodeEnableSecrets(cipher *secret.Cipher, values []string) ([]byte, error) {
	if err := validateEnableSecrets(values); err != nil {
		return nil, err
	}
	plaintext, err := json.Marshal(values)
	if err != nil {
		return nil, err
	}
	return cipher.Encrypt(plaintext)
}

func decodeEnableSecrets(cipher *secret.Cipher, ciphertext []byte) ([]string, error) {
	if len(ciphertext) == 0 {
		return nil, nil
	}
	plaintext, err := cipher.Decrypt(ciphertext)
	if err != nil {
		return nil, err
	}
	var values []string
	if err := json.Unmarshal(plaintext, &values); err != nil {
		return []string{string(plaintext)}, nil
	}
	return values, nil
}

func (r *InventorySourceRepository) SaveEnableCredential(ctx context.Context, config domain.EnableCredential, update *EnableSecretUpdate) (domain.EnableCredential, error) {
	var existing EnableCredentialModel
	err := r.db.WithContext(ctx).First(&existing, "id = ?", config.ID).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.EnableCredential{}, err
	}
	values, err := decodeEnableSecrets(r.cipher, existing.SecretCiphertext)
	if err != nil {
		return domain.EnableCredential{}, err
	}
	if update == nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || len(values) == 0 {
			return domain.EnableCredential{}, fmt.Errorf("%w: at least one secret is required", ErrInvalidEnableSecrets)
		}
	} else if update.Secrets != nil {
		values = *update.Secrets
	} else {
		remove := make(map[int]struct{}, len(update.RemoveSecretIndexes))
		for _, index := range update.RemoveSecretIndexes {
			if index < 0 || index >= len(values) {
				return domain.EnableCredential{}, fmt.Errorf("%w: invalid secret index", ErrInvalidEnableSecrets)
			}
			if _, exists := remove[index]; exists {
				return domain.EnableCredential{}, fmt.Errorf("%w: duplicate secret index", ErrInvalidEnableSecrets)
			}
			remove[index] = struct{}{}
		}
		kept := make([]string, 0, len(values)-len(remove)+len(update.AddSecrets))
		for index, value := range values {
			if _, deleted := remove[index]; !deleted {
				kept = append(kept, value)
			}
		}
		values = append(kept, update.AddSecrets...)
	}
	ciphertext, err := encodeEnableSecrets(r.cipher, values)
	if err != nil {
		return domain.EnableCredential{}, err
	}
	model := EnableCredentialModel{ID: config.ID, Name: config.Name, SecretCiphertext: ciphertext}
	if err := r.db.WithContext(ctx).Save(&model).Error; err != nil {
		return domain.EnableCredential{}, err
	}
	return enableCredentialFromModel(model, len(values)), nil
}

func (r *InventorySourceRepository) ListEnableCredentials(ctx context.Context) ([]domain.EnableCredential, error) {
	var models []EnableCredentialModel
	if err := r.db.WithContext(ctx).Order("name, id").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.EnableCredential, len(models))
	for index, model := range models {
		values, err := decodeEnableSecrets(r.cipher, model.SecretCiphertext)
		if err != nil {
			return nil, err
		}
		items[index] = enableCredentialFromModel(model, len(values))
	}
	return items, nil
}

func (r *InventorySourceRepository) DeleteEnableCredentials(ctx context.Context, ids []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&AssignmentRuleModel{}).Where("enable_credential_id IN ?", ids).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return fmt.Errorf("%w: enable credential is referenced by assignment rules", ErrRecordInUse)
		}
		if err := tx.Model(&DeviceModel{}).Where("enable_credential_id IN ?", ids).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return fmt.Errorf("%w: enable credential is assigned to devices", ErrRecordInUse)
		}
		requested := make(map[string]bool, len(ids))
		for _, id := range ids {
			requested[id] = true
		}
		var profiles []ProfileModel
		if err := tx.Where("active = ?", true).Find(&profiles).Error; err != nil {
			return err
		}
		for _, stored := range profiles {
			parsed, err := profile.Parse([]byte(stored.YAML))
			if err != nil {
				return err
			}
			if parsed.Enable.Enabled && requested[parsed.Enable.CredentialID] {
				return fmt.Errorf("%w: enable credential is referenced by profile %s", ErrRecordInUse, stored.ID)
			}
		}
		result := tx.Where("id IN ?", ids).Delete(&EnableCredentialModel{})
		if result.Error != nil {
			return result.Error
		}
		if int(result.RowsAffected) != len(ids) {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
