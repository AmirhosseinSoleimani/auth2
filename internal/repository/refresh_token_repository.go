package repository

import (
	"context"
	"errors"
	"time"
	"user-svc/internal/domain"

	"gorm.io/gorm"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, token domain.RefreshToken) error
	GetBYJTI(ctx context.Context, jti string) (domain.RefreshToken, error)
	Revoke(ctx context.Context, jti string) error
	RevokeAllForUser(ctx context.Context, userID string) error
}

type refreshTokenRepository struct {
	DB *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) RefreshTokenRepository {
	return &refreshTokenRepository{DB: db}
}

func (r *refreshTokenRepository) Create(ctx context.Context, token domain.RefreshToken) error {
	return r.DB.WithContext(ctx).Create(&token).Error
}

func (r *refreshTokenRepository) GetBYJTI(ctx context.Context, jti string) (domain.RefreshToken, error) {
	var refreshToken domain.RefreshToken
	err := r.DB.WithContext(ctx).First(&refreshToken, "jti = ?", jti).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.RefreshToken{}, domain.ErrNotFound
		}
		return domain.RefreshToken{}, err
	}
	return refreshToken, nil
}

func (r *refreshTokenRepository) Revoke(ctx context.Context, jti string) error {
	now := time.Now()
	return r.DB.WithContext(ctx).Model(&domain.RevokedToken{}).Where("jti = ? AND revoked_at is NULL", jti).Update("revoked_at", now).Error
}

func (r *refreshTokenRepository) RevokeAllForUser(ctx context.Context, userID string) error {
	now := time.Now()
	return r.DB.WithContext(ctx).Model(&domain.RefreshToken{}).Where("user_id = ? AND revoked_at IS NULL", userID).Update("revoked_at", now).Error
}
