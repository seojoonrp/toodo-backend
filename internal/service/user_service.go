// internal/service/user_service.go

package service

import (
	"context"
	"errors"

	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/pkg/utils"
)

type userService struct {
	repo domain.UserRepository
}

func NewUserService(repo domain.UserRepository) domain.UserService {
	return &userService{repo: repo}
}

func (s *userService) AgreeToTerms(ctx context.Context, userID string) (*domain.User, error) {
	user, err := s.repo.AgreeToTerms(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidUUID) {
			return nil, utils.BadRequest(err, "INVALID_USER_ID")
		}
		if errors.Is(err, domain.ErrNotFound) {
			return nil, utils.NotFound(err, "USER_NOT_FOUND")
		}
		return nil, utils.Internal(err, "DB_ERROR")
	}
	return user, nil
}

func (s *userService) SetProfile(ctx context.Context, userID string, req domain.SetProfileRequest) (*domain.User, error) {
	user, err := s.repo.SetUserProfile(ctx, userID, req.Nickname, req.ProfileColor)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidUUID) {
			return nil, utils.BadRequest(err, "INVALID_USER_ID")
		}
		if errors.Is(err, domain.ErrNotFound) {
			return nil, utils.NotFound(err, "USER_NOT_FOUND")
		}
		return nil, utils.Internal(err, "DB_ERROR")
	}
	return user, nil
}

func (s *userService) GetUserByID(ctx context.Context, userID string) (*domain.User, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidUUID) {
			return nil, utils.BadRequest(err, "INVALID_USER_ID")
		}
		if errors.Is(err, domain.ErrNotFound) {
			return nil, utils.NotFound(err, "USER_NOT_FOUND")
		}
		return nil, utils.Internal(err, "DB_ERROR")
	}
	return user, nil
}

func (s *userService) DeleteUser(ctx context.Context, userID string) error {
	err := s.repo.DeleteUser(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidUUID) {
			return utils.BadRequest(err, "INVALID_USER_ID")
		}
		if errors.Is(err, domain.ErrNotFound) {
			return utils.NotFound(err, "USER_NOT_FOUND")
		}
		return utils.Internal(err, "DB_ERROR")
	}
	return nil
}
