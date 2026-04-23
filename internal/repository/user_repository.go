package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/rifkyrizkita/taskteam-api/internal/entity"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type UserRepository struct {
	Log *logrus.Logger
}

func NewUserRepository(log *logrus.Logger) *UserRepository {
	return &UserRepository{
		Log: log,
	}
}

func (r *UserRepository) Create(ctx context.Context, db *gorm.DB, user *entity.User) error {
	err := db.WithContext(ctx).Create(user).Error
	if err != nil {
		r.Log.Errorf("Error creating user: %v", err)
		return err
	}
	return nil
}

func (r *UserRepository) FindById(ctx context.Context, db *gorm.DB, id uuid.UUID) (*entity.User, error) {
	var user entity.User
	err := db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		r.Log.Errorf("Error finding user by ID: %v", err)
		return nil, err
	}
	return &user, nil
}
