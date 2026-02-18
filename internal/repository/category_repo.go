// internal/repository/category_repo.go

package repository

import (
  "context"
  "database/sql"

  "github.com/google/uuid"
  "github.com/seojoonrp/toodo-backend/internal/db/sqlc"
  "github.com/seojoonrp/toodo-backend/internal/domain"
)

type categoryRepo struct {
  queries *sqlc.Queries
}

func NewCategoryRepository(conn *sql.DB) domain.CategoryRepository {
  return &categoryRepo{
    queries: sqlc.New(conn),
  }
}

func (r *categoryRepo) Create(ctx context.Context, userID string, req domain.CreateCategoryParams) (*domain.Category, error) {
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  arg := sqlc.CreateCategoryParams{
    UserID:    parsedUserID,
    Name:      req.Name,
    ColorCode: req.ColorCode,
  }

  dbCategory, err := r.queries.CreateCategory(ctx, arg)
  if err != nil {
    return nil, err
  }
  return toDomainCategory(dbCategory), nil
}

func (r *categoryRepo) GetByID(ctx context.Context, id string, userID string) (*domain.Category, error) {
  parsedID, err := uuid.Parse(id)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  arg := sqlc.GetCategoryParams{
    ID:     parsedID,
    UserID: parsedUserID,
  }

  dbCategory, err := r.queries.GetCategory(ctx, arg)
  if err != nil {
    if err == sql.ErrNoRows {
      return nil, domain.ErrNotFound
    }
    return nil, err
  }
  return toDomainCategory(dbCategory), nil
}

func (r *categoryRepo) ListByUser(ctx context.Context, userID string) ([]*domain.Category, error) {
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  dbCategories, err := r.queries.ListCategoriesByUser(ctx, parsedUserID)
  if err != nil {
    return nil, err
  }

  categories := make([]*domain.Category, len(dbCategories))
  for i, dbCategory := range dbCategories {
    categories[i] = toDomainCategory(dbCategory)
  }
  return categories, nil
}

func (r *categoryRepo) Update(ctx context.Context, id string, userID string, req domain.UpdateCategoryParams) (*domain.Category, error) {
  parsedID, err := uuid.Parse(id)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  arg := sqlc.UpdateCategoryParams{
    ID:        parsedID,
    UserID:    parsedUserID,
    Name:      req.Name,
    ColorCode: req.ColorCode,
  }

  dbCategory, err := r.queries.UpdateCategory(ctx, arg)
  if err != nil {
    if err == sql.ErrNoRows {
      return nil, domain.ErrNotFound
    }
    return nil, err
  }
  return toDomainCategory(dbCategory), nil
}

func (r *categoryRepo) Delete(ctx context.Context, id string, userID string) error {
  parsedID, err := uuid.Parse(id)
  if err != nil {
    return domain.ErrInvalidUUID
  }
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return domain.ErrInvalidUUID
  }

  arg := sqlc.DeleteCategoryParams{
    ID:     parsedID,
    UserID: parsedUserID,
  }

  return r.queries.DeleteCategory(ctx, arg)
}

func toDomainCategory(dbCategory sqlc.Category) *domain.Category {
  return &domain.Category{
    ID:        dbCategory.ID.String(),
    UserID:    dbCategory.UserID.String(),
    Name:      dbCategory.Name,
    ColorCode: dbCategory.ColorCode,
  }
}
