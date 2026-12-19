package store

import (
	"context"
	"errors"
	"netconfig/internal/domain"
	"time"

	"gorm.io/gorm"
)

type UserModel struct {
	ID           string `gorm:"primaryKey"`
	Username     string `gorm:"uniqueIndex;not null"`
	Role         string `gorm:"not null"`
	Active       bool   `gorm:"not null"`
	PasswordHash string `gorm:"not null"`
	CreatedAt    time.Time
	Source       string `gorm:"default:local;index"`
	ExternalID   string
	LastSyncedAt *time.Time
}

type SessionModel struct {
	ID        string    `gorm:"primaryKey"`
	TokenHash string    `gorm:"uniqueIndex;not null"`
	UserID    string    `gorm:"index;not null"`
	ExpiresAt time.Time `gorm:"index;not null"`
	RevokedAt *time.Time
	CreatedAt time.Time
}

type AuthRepository struct{ db *gorm.DB }

func NewAuthRepository(db *gorm.DB) *AuthRepository { return &AuthRepository{db: db} }

func userFromModel(m UserModel) domain.User {
	source := domain.AuthSource(m.Source)
	if source == "" {
		source = domain.AuthSourceLocal
	}
	return domain.User{ID: m.ID, Username: m.Username, Role: domain.Role(m.Role), Active: m.Active, PasswordHash: m.PasswordHash, CreatedAt: m.CreatedAt, Source: source, ExternalID: m.ExternalID, LastSyncedAt: m.LastSyncedAt}
}
func userToModel(u domain.User) UserModel {
	source := u.Source
	if source == "" {
		source = domain.AuthSourceLocal
	}
	return UserModel{ID: u.ID, Username: u.Username, Role: string(u.Role), Active: u.Active, PasswordHash: u.PasswordHash, CreatedAt: u.CreatedAt, Source: string(source), ExternalID: u.ExternalID, LastSyncedAt: u.LastSyncedAt}
}

func (r *AuthRepository) CountUsers(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&UserModel{}).Count(&count).Error
	return count, err
}
func (r *AuthRepository) CreateUser(ctx context.Context, user domain.User) error {
	model := userToModel(user)
	return r.db.WithContext(ctx).Create(&model).Error
}
func (r *AuthRepository) UserByUsername(ctx context.Context, username string) (domain.User, error) {
	var m UserModel
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&m).Error
	return userFromModel(m), err
}
func (r *AuthRepository) UserByID(ctx context.Context, id string) (domain.User, error) {
	var m UserModel
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	return userFromModel(m), err
}
func (r *AuthRepository) ListUsers(ctx context.Context) ([]domain.User, error) {
	var models []UserModel
	if err := r.db.WithContext(ctx).Order("username").Find(&models).Error; err != nil {
		return nil, err
	}
	users := make([]domain.User, len(models))
	for i, m := range models {
		users[i] = userFromModel(m)
	}
	return users, nil
}
func (r *AuthRepository) UpdateUser(ctx context.Context, user domain.User) error {
	return r.db.WithContext(ctx).Model(&UserModel{ID: user.ID}).Updates(map[string]any{"role": string(user.Role), "active": user.Active, "password_hash": user.PasswordHash}).Error
}
func (r *AuthRepository) DeleteUser(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", id).Delete(&SessionModel{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&UserModel{}).Error
	})
}
func (r *AuthRepository) ActiveAdmins(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&UserModel{}).Where("role = ? AND active = ?", string(domain.RoleAdmin), true).Count(&count).Error
	return count, err
}
func (r *AuthRepository) CreateSession(ctx context.Context, session domain.Session) error {
	return r.db.WithContext(ctx).Create(&SessionModel{ID: session.ID, TokenHash: session.TokenHash, UserID: session.UserID, ExpiresAt: session.ExpiresAt, CreatedAt: session.CreatedAt}).Error
}
func (r *AuthRepository) SessionByToken(ctx context.Context, hash string) (domain.Session, error) {
	var m SessionModel
	err := r.db.WithContext(ctx).First(&m, "token_hash = ?", hash).Error
	return domain.Session{ID: m.ID, TokenHash: m.TokenHash, UserID: m.UserID, ExpiresAt: m.ExpiresAt, RevokedAt: m.RevokedAt, CreatedAt: m.CreatedAt}, err
}
func (r *AuthRepository) RevokeSession(ctx context.Context, id string, at time.Time) error {
	return r.db.WithContext(ctx).Model(&SessionModel{ID: id}).Update("revoked_at", at).Error
}
func (r *AuthRepository) RevokeUserSessions(ctx context.Context, userID string, at time.Time) error {
	return r.db.WithContext(ctx).Model(&SessionModel{}).Where("user_id = ? AND revoked_at IS NULL", userID).Update("revoked_at", at).Error
}
func IsNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }
