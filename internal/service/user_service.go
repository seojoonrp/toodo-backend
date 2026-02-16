// internal/service/user_service.go

package service

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/seojoonrp/toodo-backend/internal/db/sqlc"
	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/pkg/apperr"
)

type userService struct {
	repo domain.UserRepository
}

func NewUserService(repo domain.UserRepository) domain.UserService {
	return &userService{repo: repo}
}

func (s *userService) CreateBasicUser(ctx context.Context, req domain.CreateUserRequest) (*domain.User, error) {
	arg := sqlc.CreateUserParams{
		Email:             sql.NullString{String: req.Email, Valid: req.Email != ""},
		Provider:          req.Provider,
		SocialID:          req.SocialID,
		AppleRefreshToken: apperr.PtrToNullString(req.AppleRefreshToken),
	}

	user, err := s.repo.CreateUser(ctx, arg)
	if err != nil {
		return nil, apperr.Internal(err, "DB_ERROR")
	}
	return user, nil
}

func (s *userService) AgreeToTerms(ctx context.Context, userID string) (*domain.User, error) {
	parsedID, err := uuid.Parse(userID)
	if err != nil {
		return nil, apperr.BadRequest(err, "INVALID_UUID")
	}

	user, err := s.repo.AgreeToTerms(ctx, parsedID)
	if err != nil {
		return nil, apperr.Internal(err, "DB_ERROR")
	}
	return user, nil
}

func (s *userService) SetProfile(ctx context.Context, userID string, req domain.SetProfileRequest) (*domain.User, error) {
	parsedID, err := uuid.Parse(userID)
	if err != nil {
		return nil, apperr.BadRequest(err, "INVALID_UUID")
	}

	arg := sqlc.SetUserProfileParams{
		ID:           parsedID,
		Nickname:     sql.NullString{String: req.Nickname, Valid: req.Nickname != ""},
		ProfileColor: req.ProfileColor,
	}

	user, err := s.repo.SetUserProfile(ctx, arg)
	if err != nil {
		return nil, apperr.Internal(err, "DB_ERROR")
	}
	return user, nil
}

func (s *userService) GetUserByID(ctx context.Context, userID string) (*domain.User, error) {
	parsedID, err := uuid.Parse(userID)
	if err != nil {
		return nil, apperr.BadRequest(err, "INVALID_UUID")
	}

	user, err := s.repo.GetUserByID(ctx, parsedID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperr.NotFound(err, "USER_NOT_FOUND")
		}
		return nil, apperr.Internal(err, "DB_ERROR")
	}
	return user, nil
}

func (s *userService) DeleteUser(ctx context.Context, userID string) error {
	parsedID, err := uuid.Parse(userID)
	if err != nil {
		return apperr.BadRequest(err, "INVALID_UUID")
	}

	err = s.repo.DeleteUser(ctx, parsedID)
	if err != nil {
		return apperr.Internal(err, "DB_ERROR")
	}
	return nil
}
