package converter

import (
	"github.com/rifkyrizkita/taskteam-api/internal/dto"
	"github.com/rifkyrizkita/taskteam-api/internal/entity"
)

func ToUserEntity(req dto.RegisterRequest) *entity.User {
	return &entity.User{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	}
}

func ToUserResponse(user *entity.User) dto.UserResponse {
	return dto.UserResponse{
		ID:        user.ID.String(),
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
