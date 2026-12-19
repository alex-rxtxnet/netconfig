package store

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"netconfig/internal/domain"
)

var (
	ErrChallengeNotFound = errors.New("TOTP challenge not found")
	ErrChallengeConsumed = errors.New("TOTP challenge consumed")
	ErrChallengeExpired  = errors.New("TOTP challenge expired")
	ErrInvalidTOTPCode   = errors.New("invalid TOTP code")
)

func identityFromModel(model ExternalIdentityModel) domain.ExternalIdentity {
	return domain.ExternalIdentity{ID: model.ID, ProviderID: model.ProviderID, Username: model.Username, Source: domain.AuthSource(model.Source), Role: domain.Role(model.Role), TOTPEnrolled: model.TOTPEnrolled, CreatedAt: model.CreatedAt, UpdatedAt: model.UpdatedAt}
}

func (r *ExternalAuthRepository) SaveIdentity(ctx context.Context, identity domain.ExternalIdentity) error {
	var old ExternalIdentityModel
	err := r.db.WithContext(ctx).First(&old, "id = ?", identity.ID).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	ciphertext := old.TOTPSecretCiphertext
	if identity.TOTPSecret != "" {
		ciphertext, err = r.cipher.Encrypt([]byte(identity.TOTPSecret))
		if err != nil {
			return err
		}
	}
	created := identity.CreatedAt
	if !old.CreatedAt.IsZero() {
		created = old.CreatedAt
	}
	model := ExternalIdentityModel{ID: identity.ID, ProviderID: identity.ProviderID, Username: identity.Username, Source: string(identity.Source), Role: string(identity.Role), TOTPSecretCiphertext: ciphertext, TOTPEnrolled: identity.TOTPEnrolled, CreatedAt: created, UpdatedAt: time.Now().UTC()}
	return r.db.WithContext(ctx).Save(&model).Error
}

func (r *ExternalAuthRepository) IdentityByID(ctx context.Context, id string, reveal bool) (domain.ExternalIdentity, error) {
	var model ExternalIdentityModel
	err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error
	identity := identityFromModel(model)
	if reveal && len(model.TOTPSecretCiphertext) > 0 {
		plain, decryptErr := r.cipher.Decrypt(model.TOTPSecretCiphertext)
		if decryptErr != nil {
			return domain.ExternalIdentity{}, decryptErr
		}
		identity.TOTPSecret = string(plain)
	}
	return identity, err
}

func (r *ExternalAuthRepository) IdentityByProviderUsername(ctx context.Context, provider, username string, reveal bool) (domain.ExternalIdentity, error) {
	var model ExternalIdentityModel
	err := r.db.WithContext(ctx).First(&model, "provider_id = ? AND username = ?", provider, username).Error
	identity := identityFromModel(model)
	if reveal && len(model.TOTPSecretCiphertext) > 0 {
		plain, decryptErr := r.cipher.Decrypt(model.TOTPSecretCiphertext)
		if decryptErr != nil {
			return domain.ExternalIdentity{}, decryptErr
		}
		identity.TOTPSecret = string(plain)
	}
	return identity, err
}

func (r *ExternalAuthRepository) CreateChallenge(ctx context.Context, challenge domain.TOTPChallenge) error {
	return r.db.WithContext(ctx).Create(&TOTPChallengeModel{ID: challenge.ID, TokenHash: challenge.TokenHash, IdentityID: challenge.IdentityID, Source: string(challenge.Source), Username: challenge.Username, Role: string(challenge.Role), ExpiresAt: challenge.ExpiresAt, CreatedAt: challenge.CreatedAt}).Error
}

// ConsumeTOTPChallenge serializes verification and consumption in one transaction.
func (r *ExternalAuthRepository) ConsumeTOTPChallenge(ctx context.Context, tokenHash string, now time.Time, validate func(domain.ExternalIdentity) bool) (domain.TOTPChallenge, error) {
	var result domain.TOTPChallenge
	var outcome error
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var model TOTPChallengeModel
		if err := tx.First(&model, "token_hash = ?", tokenHash).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				outcome = ErrChallengeNotFound
				return nil
			}
			return err
		}
		result = domain.TOTPChallenge{ID: model.ID, TokenHash: model.TokenHash, IdentityID: model.IdentityID, Source: domain.AuthSource(model.Source), Username: model.Username, Role: domain.Role(model.Role), Attempts: model.Attempts, ExpiresAt: model.ExpiresAt, ConsumedAt: model.ConsumedAt, CreatedAt: model.CreatedAt}
		if model.ConsumedAt != nil || model.Attempts >= 5 {
			if model.ConsumedAt == nil {
				if err := tx.Model(&TOTPChallengeModel{ID: model.ID}).Update("consumed_at", now).Error; err != nil {
					return err
				}
			}
			outcome = ErrChallengeConsumed
			return nil
		}
		if !now.Before(model.ExpiresAt) {
			outcome = ErrChallengeExpired
			return nil
		}
		var identityModel ExternalIdentityModel
		if err := tx.First(&identityModel, "id = ?", model.IdentityID).Error; err != nil {
			return err
		}
		identity := identityFromModel(identityModel)
		if len(identityModel.TOTPSecretCiphertext) == 0 {
			outcome = ErrInvalidTOTPCode
			return nil
		}
		plain, err := r.cipher.Decrypt(identityModel.TOTPSecretCiphertext)
		if err != nil {
			return err
		}
		identity.TOTPSecret = string(plain)
		if !validate(identity) {
			if err := tx.Model(&TOTPChallengeModel{ID: model.ID}).Update("attempts", model.Attempts+1).Error; err != nil {
				return err
			}
			outcome = ErrInvalidTOTPCode
			return nil
		}
		if err := tx.Model(&TOTPChallengeModel{ID: model.ID}).Updates(map[string]any{"consumed_at": now, "attempts": model.Attempts + 1}).Error; err != nil {
			return err
		}
		return tx.Model(&ExternalIdentityModel{ID: identity.ID}).Update("totp_enrolled", true).Error
	})
	if err != nil {
		return result, err
	}
	return result, outcome
}

func (r *ExternalAuthRepository) ResetTOTP(ctx context.Context, identityID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&ExternalIdentityModel{ID: identityID}).Updates(map[string]any{"totp_secret_ciphertext": []byte{}, "totp_enrolled": false}).Error; err != nil {
			return err
		}
		return tx.Where("identity_id = ? AND consumed_at IS NULL", identityID).Delete(&TOTPChallengeModel{}).Error
	})
}
