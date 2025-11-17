package repository

import (
	"context"
	"errors"
	"time"
	"user-svc/internal/domain"

	"gorm.io/gorm"
)

type RevokedTokenRepository interface {
	IsRevoked(ctx context.Context, jti string) (bool, error)
	Revoke(ctx context.Context, token domain.RevokedToken) error
}

type revokedTokenRepository struct {
	DB *gorm.DB
}

func NewRevokedTokenRepository(db *gorm.DB) RevokedTokenRepository {
	return &revokedTokenRepository{
		DB: db,
	}
}

func (r *revokedTokenRepository) IsRevoked(ctx context.Context, jti string) (bool, error) {
	var revokedToken domain.RevokedToken
	err := r.DB.WithContext(ctx).Find(&revokedToken, "jti = ?", jti).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, nil
	}
	if time.Now().After(revokedToken.ExpiresAt) {
		_ = r.DB.WithContext(ctx).Delete(&revokedToken).Error
		return false, nil
	}
	return true, nil
}

func (r *revokedTokenRepository) Revoke(ctx context.Context, token domain.RevokedToken) error {
	return r.DB.WithContext(ctx).Create(&token).Error
}
