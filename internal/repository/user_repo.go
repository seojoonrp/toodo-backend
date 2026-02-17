// internal/repository/user_repo.go

package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/seojoonrp/toodo-backend/internal/db/sqlc"
	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/pkg/utils"
)

type userRepo struct {
	queries *sqlc.Queries
}

func NewUserRepository(conn *sql.DB) domain.UserRepository {
	return &userRepo{
		queries: sqlc.New(conn),
	}
}

func (r *userRepo) Create(ctx context.Context, email string, provider string, socialID string) (*domain.User, error) {
	arg := sqlc.CreateUserParams{
		Email:    utils.StringToNullString(email),
		Provider: provider,
		SocialID: socialID,
	}
	dbUser, err := r.queries.CreateUser(ctx, arg)
	if err != nil {
		return nil, err
	}
	return toDomainUser(dbUser), nil
}

func (r *userRepo) AgreeToTerms(ctx context.Context, id string) (*domain.User, error) {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return nil, domain.ErrInvalidUUID
	}

	dbUser, err := r.queries.AgreeToTerms(ctx, parsedID)
	if err != nil {
		return nil, err
	}
	return toDomainUser(dbUser), nil
}

func (r *userRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return nil, domain.ErrInvalidUUID
	}

	dbUser, err := r.queries.GetUserByID(ctx, parsedID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toDomainUser(dbUser), nil
}

func (r *userRepo) GetBySocial(ctx context.Context, provider string, socialID string) (*domain.User, error) {
	arg := sqlc.GetUserBySocialIDParams{
		Provider: provider,
		SocialID: socialID,
	}

	dbUser, err := r.queries.GetUserBySocialID(ctx, arg)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toDomainUser(dbUser), nil
}

func (r *userRepo) SetProfile(ctx context.Context, id string, nickname string, profileColor string) (*domain.User, error) {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return nil, domain.ErrInvalidUUID
	}

	arg := sqlc.SetUserProfileParams{
		ID:           parsedID,
		Nickname:     utils.StringToNullString(nickname),
		ProfileColor: utils.StringToNullString(profileColor),
	}

	dbUser, err := r.queries.SetUserProfile(ctx, arg)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toDomainUser(dbUser), nil
}

func (r *userRepo) UpdateAppleRefreshToken(ctx context.Context, id string, token string) error {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return domain.ErrInvalidUUID
	}

	arg := sqlc.UpdateAppleRefreshTokenParams{
		ID:                parsedID,
		AppleRefreshToken: utils.StringToNullString(token),
	}

	return r.queries.UpdateAppleRefreshToken(ctx, arg) // 서비스 로직상 세분화 안해도 됨
}

func (r *userRepo) Delete(ctx context.Context, id string) error {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return domain.ErrInvalidUUID
	}

	err = r.queries.DeleteUser(ctx, parsedID)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.ErrNotFound
		}
		return err
	}
	return nil
}

func toDomainUser(dbUser sqlc.User) *domain.User {
	return &domain.User{
		ID:           dbUser.ID.String(),
		Email:        utils.NullStringToPtr(dbUser.Email),
		Nickname:     utils.NullStringToPtr(dbUser.Nickname),
		ProfileColor: utils.NullStringToPtr(dbUser.ProfileColor),
		Provider:     dbUser.Provider,
		SocialID:     dbUser.SocialID,
		IsAgreed:     dbUser.IsAgreed,
		AgreedAt:     utils.NullTimeToPtr(dbUser.AgreedAt),
		CreatedAt:    dbUser.CreatedAt,
		UpdatedAt:    dbUser.UpdatedAt,
	}
}
