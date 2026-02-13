// internal/repository/user_repo.go

package repository

import (
	"context"
	"database/sql"

	"github.com/seojoonrp/toodo-backend/internal/db"
	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/pkg/utils"
)

type userRepo struct {
	queries *db.Queries
}

func NewUserRepository(conn *sql.DB) domain.UserRepository {
	return &userRepo{
		queries: db.New(conn),
	}
}

func (r *userRepo) CreateUser(ctx context.Context, arg db.CreateUserParams) (*domain.User, error) {
	dbUser, err := r.queries.CreateUser(ctx, arg)
	if err != nil {
		return nil, err
	}

	return toDomainUser(dbUser), nil
}

func toDomainUser(dbUser db.User) *domain.User {
	return &domain.User{
		ID:        dbUser.ID.String(),
		Email:     utils.NullStringToPtr(dbUser.Email),
		Nickname:  dbUser.Nickname,
		Provider:  dbUser.Provider,
		SocialID:  dbUser.SocialID,
		IsAgreed:  dbUser.IsAgreed,
		AgreedAt:  utils.NullTimeToPtr(dbUser.AgreedAt),
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
	}
}
