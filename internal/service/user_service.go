package service

import (
	"context"

	"github.com/rifkyrizkita/taskteam-api/internal/dto"
	"github.com/rifkyrizkita/taskteam-api/internal/dto/converter"
	"github.com/rifkyrizkita/taskteam-api/internal/repository"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService interface {
	Register(ctx context.Context, req dto.RegisterRequest) (*dto.UserResponse, error)
}

type userService struct {
	UserRepopsitory *repository.UserRepository
	Log             *logrus.Logger
	DB              *gorm.DB
}

func NewUserService(userRepository *repository.UserRepository, log *logrus.Logger, db *gorm.DB) UserService {
	return &userService{
		UserRepopsitory: userRepository,
		Log:             log,
		DB:              db,
	}
}

func (s *userService) Register(ctx context.Context, req dto.RegisterRequest) (*dto.UserResponse, error) {
	tx := s.DB.Begin()
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		tx.Rollback()
		s.Log.Errorf("Error hashing password: %v", err)
		return nil, err
	}

	user := converter.ToUserEntity(req)
	user.Password = string(hashedPassword)

	err = s.UserRepopsitory.Create(ctx, tx, user)
	if err != nil {
		tx.Rollback()
		s.Log.Errorf("Error creating user: %v", err)
		return nil, err
	}

	res := converter.ToUserResponse(user)

	if err := tx.Commit().Error; err != nil {
		s.Log.Errorf("Error committing transaction: %v", err)
		return nil, err
	}

	return &res, nil
}
