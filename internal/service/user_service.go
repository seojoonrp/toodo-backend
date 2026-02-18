// internal/service/user_service.go

package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/seojoonrp/toodo-backend/internal/api/httputil"
	"github.com/seojoonrp/toodo-backend/internal/db/sqlc"
	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/internal/utils"
)

type userService struct {
	queries *sqlc.Queries
}

func NewUserService(queries *sqlc.Queries) domain.UserService {
	return &userService{queries: queries}
}

func (s *userService) AgreeToTerms(ctx context.Context, userID string) (*domain.User, error) {
	parsedID, err := uuid.Parse(userID)
	if err != nil {
		return nil, httputil.BadRequest(err, "INVALID_USER_ID")
	}

	dbUser, err := s.queries.AgreeToTerms(ctx, parsedID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, httputil.NotFound(err, "USER_NOT_FOUND")
		}
		return nil, httputil.Internal(err, "DB_ERROR")
	}
	return toDomainUser(dbUser), nil
}

func (s *userService) SetProfile(ctx context.Context, userID string, nickname string, profileColor string) (*domain.User, error) {
	parsedID, err := uuid.Parse(userID)
	if err != nil {
		return nil, httputil.BadRequest(err, "INVALID_USER_ID")
	}

	dbUser, err := s.queries.SetUserProfile(ctx, sqlc.SetUserProfileParams{
		ID:           parsedID,
		Nickname:     utils.StringToPtr(nickname),
		ProfileColor: utils.StringToPtr(profileColor),
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, httputil.NotFound(err, "USER_NOT_FOUND")
		}
		return nil, httputil.Internal(err, "DB_ERROR")
	}
	return toDomainUser(dbUser), nil
}

func (s *userService) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	parsedID, err := uuid.Parse(userID)
	if err != nil {
		return nil, httputil.BadRequest(err, "INVALID_USER_ID")
	}

	dbUser, err := s.queries.GetUserByID(ctx, parsedID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, httputil.NotFound(err, "USER_NOT_FOUND")
		}
		return nil, httputil.Internal(err, "DB_ERROR")
	}
	return toDomainUser(dbUser), nil
}

func (s *userService) Delete(ctx context.Context, userID string) error {
	parsedID, err := uuid.Parse(userID)
	if err != nil {
		return httputil.BadRequest(err, "INVALID_USER_ID")
	}

	if err := s.queries.DeleteUser(ctx, parsedID); err != nil {
		if err == pgx.ErrNoRows {
			return httputil.NotFound(err, "USER_NOT_FOUND")
		}
		return httputil.Internal(err, "DB_ERROR")
	}
	return nil
}
