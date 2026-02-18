// internal/domain/category.go

package domain

import "context"

type CategoryRepository interface {
  Create(ctx context.Context, userID string, req CreateCategoryParams) (*Category, error)
  GetByID(ctx context.Context, id string, userID string) (*Category, error)
  ListByUser(ctx context.Context, userID string) ([]*Category, error)
  Update(ctx context.Context, id string, userID string, req UpdateCategoryParams) (*Category, error)
  Delete(ctx context.Context, id string, userID string) error
}

type Category struct {
  ID        string `json:"id"`
  UserID    string `json:"userId"`
  Name      string `json:"name"`
  ColorCode string `json:"colorCode"`
}

type CreateCategoryParams struct {
  Name      string `json:"name"`
  ColorCode string `json:"colorCode"`
}

type UpdateCategoryParams struct {
  Name      string `json:"name"`
  ColorCode string `json:"colorCode"`
}
