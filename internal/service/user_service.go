// internal/service/user_service.go

package service

import (
	"context"
	"database/sql"

	"github.com/seojoonrp/toodo-backend/internal/db"
	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/pkg/utils"
)

type userService struct {
	repo domain.UserRepository
}

func NewUserService(repo domain.UserRepository) domain.UserService {
	return &userService{repo: repo}
}

func (s *userService) Register(ctx context.Context, req domain.RegisterRequest) (*domain.User, error) {
	arg := db.CreateUserParams{
		Email:    sql.NullString{String: req.Email, Valid: req.Email != ""},
		Nickname: req.Nickname,
		Provider: req.Provider,
		SocialID: req.SocialID,
	}

	user, err := s.repo.CreateUser(ctx, arg)
	if err != nil {
		return nil, utils.Internal(err, "DB_ERROR")
	}
	return user, nil
}
