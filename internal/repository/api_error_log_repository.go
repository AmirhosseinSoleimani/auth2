package repository

import (
	"context"
	"user-svc/internal/domain"

	"gorm.io/gorm"
)

type ApiErrorLogRepository interface {
	Create(ctx context.Context, log domain.ApiErrorLog) error
}

type apiErrorLogRepository struct {
	DB *gorm.DB
}

func NewApiErrorLogRepository(db *gorm.DB) ApiErrorLogRepository {
	return &apiErrorLogRepository{
		DB: db,
	}
}

func (r *apiErrorLogRepository) Create(ctx context.Context, log domain.ApiErrorLog) error {
	return r.DB.WithContext(ctx).Create(&log).Error
}
