// internal/domain/todo.go

package domain

import (
  "context"
  "time"
)

type TodoRepository interface {
  Create(ctx context.Context, userID string, req CreateTodoParams) (*Todo, error)
  GetByID(ctx context.Context, id string, userID string) (*Todo, error)
  ListByDateRange(ctx context.Context, userID string, startDate time.Time, endDate time.Time) ([]*Todo, error)
  Update(ctx context.Context, id string, userID string, req UpdateTodoParams) (*Todo, error)
  Delete(ctx context.Context, id string, userID string) error
  SoftDelete(ctx context.Context, id string, userID string) (*Todo, error)
  DeleteByRoutineID(ctx context.Context, routineID string, userID string) error
}

type Todo struct {
  ID           string    `json:"id"`
  UserID       string    `json:"userId"`
  CategoryID   *string   `json:"categoryId,omitempty" extensions:"x-nullable"`
  RoutineID    *string   `json:"routineId,omitempty" extensions:"x-nullable"`
  Title        string    `json:"title"`
  Date         time.Time `json:"date"`
  Time         *string   `json:"time,omitempty" extensions:"x-nullable"`
  IsOnCalendar bool      `json:"isOnCalendar"`
  IsSecret     bool      `json:"isSecret"`
  IsCompleted  bool      `json:"isCompleted"`
  IsDeleted    bool      `json:"isDeleted"`
}

type CreateTodoParams struct {
  CategoryID   *string   `json:"categoryId,omitempty"`
  RoutineID    *string   `json:"routineId,omitempty"`
  Title        string    `json:"title"`
  Date         time.Time `json:"date"`
  Time         *string   `json:"time,omitempty"`
  IsOnCalendar bool      `json:"isOnCalendar"`
  IsSecret     bool      `json:"isSecret"`
  IsCompleted  bool      `json:"isCompleted"`
  IsDeleted    bool      `json:"isDeleted"`
}

type UpdateTodoParams struct {
  CategoryID   *string   `json:"categoryId,omitempty"`
  Title        string    `json:"title"`
  Date         time.Time `json:"date"`
  Time         *string   `json:"time,omitempty"`
  IsOnCalendar bool      `json:"isOnCalendar"`
  IsSecret     bool      `json:"isSecret"`
  IsCompleted  bool      `json:"isCompleted"`
}
