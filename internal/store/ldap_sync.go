package store

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"netconfig/internal/domain"
)

type LDAPSyncResult struct{ Created, Updated, Deleted int }

// SyncLDAPUsers applies one complete LDAP snapshot. It deliberately accepts no
// partial results: callers must not invoke it when directory enumeration fails.
func (r *AuthRepository) SyncLDAPUsers(ctx context.Context, remote []domain.User, now time.Time) (LDAPSyncResult, error) {
	var result LDAPSyncResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current []UserModel
		if err := tx.Where("source = ?", string(domain.AuthSourceLDAP)).Find(&current).Error; err != nil {
			return err
		}
		byExternalID := make(map[string]UserModel, len(current))
		for _, user := range current {
			byExternalID[user.ExternalID] = user
		}
		seen := make(map[string]bool, len(remote))
		for _, user := range remote {
			if user.ExternalID == "" || user.Username == "" {
				return fmt.Errorf("LDAP identity is incomplete")
			}
			if seen[user.ExternalID] {
				return fmt.Errorf("duplicate LDAP external ID %q", user.ExternalID)
			}
			seen[user.ExternalID] = true
			if existing, ok := byExternalID[user.ExternalID]; ok {
				if err := tx.Model(&UserModel{ID: existing.ID}).Updates(map[string]any{"username": user.Username, "role": string(user.Role), "active": true, "last_synced_at": now}).Error; err != nil {
					return err
				}
				result.Updated++
				continue
			}
			var collision UserModel
			err := tx.Where("username = ?", user.Username).First(&collision).Error
			if err == nil {
				return fmt.Errorf("LDAP username %q conflicts with an existing account", user.Username)
			}
			if err != gorm.ErrRecordNotFound {
				return err
			}
			model := userToModel(user)
			model.Source = string(domain.AuthSourceLDAP)
			model.Active = true
			model.LastSyncedAt = &now
			if err := tx.Create(&model).Error; err != nil {
				return err
			}
			result.Created++
		}
		for _, existing := range current {
			if seen[existing.ExternalID] {
				continue
			}
			if err := tx.Where("user_id = ?", existing.ID).Delete(&SessionModel{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id = ? AND source = ?", existing.ID, string(domain.AuthSourceLDAP)).Delete(&UserModel{}).Error; err != nil {
				return err
			}
			result.Deleted++
		}
		return nil
	})
	return result, err
}
