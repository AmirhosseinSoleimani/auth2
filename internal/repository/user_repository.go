package repository

import (
	"context"
	"errors"
	"user-svc/internal/domain"

	_ "github.com/jackc/pgx/v5/stdlib"
	"gorm.io/gorm"
)

type UserRepository interface {
	Create(ctx context.Context, user domain.User) (domain.User, error)
	Update(ctx context.Context, user domain.User) (domain.User, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]domain.User, error)
	Get(ctx context.Context, id string) (domain.User, error)
	GetByEmail(ctx context.Context, email string) (domain.User, error)
	GetByUserName(ctx context.Context, username string) (domain.User, error)
}

type userRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{DB: db}
}

func (r *userRepository) Create(ctx context.Context, user domain.User) (domain.User, error) {
	return user, r.DB.WithContext(ctx).Create(&user).Error
}

func (r *userRepository) Get(ctx context.Context, id string) (domain.User, error) {
	var user domain.User
	err := r.DB.WithContext(ctx).First(&user, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.User{}, domain.ErrNotFound
	}
	return user, nil
}

func (r *userRepository) Update(ctx context.Context, user domain.User) (domain.User, error) {
	res := r.DB.WithContext(ctx).Model(&domain.User{}).Where("id = ?", user.ID).Updates(user)
	if res.Error != nil {
		return domain.User{}, res.Error
	}
	if res.RowsAffected == 0 {
		return domain.User{}, domain.ErrNotFound
	}
	return user, nil
}

func (r *userRepository) Delete(ctx context.Context, id string) error {
	res := r.DB.WithContext(ctx).Delete(&domain.User{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *userRepository) List(ctx context.Context) ([]domain.User, error) {
	var users []domain.User
	return users, r.DB.WithContext(ctx).Order("created_at DESC").Find(&users).Error
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	var user domain.User
	if err := r.DB.WithContext(ctx).First(&user, "email = ?", email).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.User{}, domain.ErrNotFound
		}
		return domain.User{}, err
	}
	return user, nil
}

func (r *userRepository) GetByUserName(ctx context.Context, username string) (domain.User, error) {
	var user domain.User
	if err := r.DB.WithContext(ctx).First(&user, "username = ?", username).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.User{}, domain.ErrNotFound
		}
		return domain.User{}, err
	}
	return user, nil
}
