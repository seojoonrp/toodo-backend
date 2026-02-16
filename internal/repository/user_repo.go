// internal/repository/user_repo.go

package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/seojoonrp/toodo-backend/internal/db/sqlc"
	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/pkg/apperr"
)

type userRepo struct {
	queries *sqlc.Queries
}

func NewUserRepository(conn *sql.DB) domain.UserRepository {
	return &userRepo{
		queries: sqlc.New(conn),
	}
}

func (r *userRepo) CreateUser(ctx context.Context, arg sqlc.CreateUserParams) (*domain.User, error) {
	dbUser, err := r.queries.CreateUser(ctx, arg)
	if err != nil {
		return nil, err
	}
	return toDomainUser(dbUser), nil
}

func (r *userRepo) AgreeToTerms(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	dbUser, err := r.queries.AgreeToTerms(ctx, id)
	if err != nil {
		return nil, err
	}
	return toDomainUser(dbUser), nil
}

func (r *userRepo) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	dbUser, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toDomainUser(dbUser), nil
}

func (r *userRepo) GetUserBySocialID(ctx context.Context, arg sqlc.GetUserBySocialIDParams) (*domain.User, error) {
	dbUser, err := r.queries.GetUserBySocialID(ctx, arg)
	if err != nil {
		return nil, err
	}
	return toDomainUser(dbUser), nil
}

func (r *userRepo) SetUserProfile(ctx context.Context, arg sqlc.SetUserProfileParams) (*domain.User, error) {
	dbUser, err := r.queries.SetUserProfile(ctx, arg)
	if err != nil {
		return nil, err
	}
	return toDomainUser(dbUser), nil
}

func (r *userRepo) UpdateAppleRefreshToken(ctx context.Context, arg sqlc.UpdateAppleRefreshTokenParams) error {
	return r.queries.UpdateAppleRefreshToken(ctx, arg)
}

func (r *userRepo) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return r.queries.DeleteUser(ctx, id)
}

func toDomainUser(dbUser sqlc.User) *domain.User {
	return &domain.User{
		ID:           dbUser.ID.String(),
		Email:        apperr.NullStringToPtr(dbUser.Email),
		Nickname:     apperr.NullStringToPtr(dbUser.Nickname),
		ProfileColor: dbUser.ProfileColor,
		Provider:     dbUser.Provider,
		SocialID:     dbUser.SocialID,
		IsAgreed:     dbUser.IsAgreed,
		AgreedAt:     apperr.NullTimeToPtr(dbUser.AgreedAt),
		CreatedAt:    dbUser.CreatedAt,
		UpdatedAt:    dbUser.UpdatedAt,
	}
}
