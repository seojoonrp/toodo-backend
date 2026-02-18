// internal/repository/todo_repo.go

package repository

import (
  "context"
  "database/sql"
  "time"

  "github.com/google/uuid"
  "github.com/seojoonrp/toodo-backend/internal/db/sqlc"
  "github.com/seojoonrp/toodo-backend/internal/domain"
  "github.com/seojoonrp/toodo-backend/pkg/utils"
)

type todoRepo struct {
  queries *sqlc.Queries
}

func NewTodoRepository(conn *sql.DB) domain.TodoRepository {
  return &todoRepo{
    queries: sqlc.New(conn),
  }
}

func (r *todoRepo) Create(ctx context.Context, userID string, req domain.CreateTodoParams) (*domain.Todo, error) {
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  categoryID, err := utils.PtrToNullUUID(req.CategoryID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  routineID, err := utils.PtrToNullUUID(req.RoutineID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  arg := sqlc.CreateTodoParams{
    UserID:       parsedUserID,
    CategoryID:   categoryID,
    RoutineID:    routineID,
    Title:        req.Title,
    Date:         req.Date,
    Time:         utils.TimeStrToNullTime(req.Time),
    IsOnCalendar: req.IsOnCalendar,
    IsSecret:     req.IsSecret,
    IsCompleted:  req.IsCompleted,
    IsDeleted:    req.IsDeleted,
  }

  dbTodo, err := r.queries.CreateTodo(ctx, arg)
  if err != nil {
    return nil, err
  }
  return toDomainTodo(dbTodo), nil
}

func (r *todoRepo) GetByID(ctx context.Context, id string, userID string) (*domain.Todo, error) {
  parsedID, err := uuid.Parse(id)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  arg := sqlc.GetTodoParams{
    ID:     parsedID,
    UserID: parsedUserID,
  }

  dbTodo, err := r.queries.GetTodo(ctx, arg)
  if err != nil {
    if err == sql.ErrNoRows {
      return nil, domain.ErrNotFound
    }
    return nil, err
  }
  return toDomainTodo(dbTodo), nil
}

func (r *todoRepo) ListByDateRange(ctx context.Context, userID string, startDate time.Time, endDate time.Time) ([]*domain.Todo, error) {
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  arg := sqlc.ListTodosByDateRangeParams{
    UserID: parsedUserID,
    Date:   startDate,
    Date_2: endDate,
  }

  dbTodos, err := r.queries.ListTodosByDateRange(ctx, arg)
  if err != nil {
    return nil, err
  }

  todos := make([]*domain.Todo, len(dbTodos))
  for i, dbTodo := range dbTodos {
    todos[i] = toDomainTodo(dbTodo)
  }
  return todos, nil
}

func (r *todoRepo) Update(ctx context.Context, id string, userID string, req domain.UpdateTodoParams) (*domain.Todo, error) {
  parsedID, err := uuid.Parse(id)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  categoryID, err := utils.PtrToNullUUID(req.CategoryID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  arg := sqlc.UpdateTodoParams{
    ID:           parsedID,
    UserID:       parsedUserID,
    CategoryID:   categoryID,
    Title:        req.Title,
    Date:         req.Date,
    Time:         utils.TimeStrToNullTime(req.Time),
    IsOnCalendar: req.IsOnCalendar,
    IsSecret:     req.IsSecret,
    IsCompleted:  req.IsCompleted,
  }

  dbTodo, err := r.queries.UpdateTodo(ctx, arg)
  if err != nil {
    if err == sql.ErrNoRows {
      return nil, domain.ErrNotFound
    }
    return nil, err
  }
  return toDomainTodo(dbTodo), nil
}

func (r *todoRepo) Delete(ctx context.Context, id string, userID string) error {
  parsedID, err := uuid.Parse(id)
  if err != nil {
    return domain.ErrInvalidUUID
  }
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return domain.ErrInvalidUUID
  }

  arg := sqlc.DeleteTodoParams{
    ID:     parsedID,
    UserID: parsedUserID,
  }

  return r.queries.DeleteTodo(ctx, arg)
}

func (r *todoRepo) SoftDelete(ctx context.Context, id string, userID string) (*domain.Todo, error) {
  parsedID, err := uuid.Parse(id)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  arg := sqlc.SoftDeleteTodoParams{
    ID:     parsedID,
    UserID: parsedUserID,
  }

  dbTodo, err := r.queries.SoftDeleteTodo(ctx, arg)
  if err != nil {
    if err == sql.ErrNoRows {
      return nil, domain.ErrNotFound
    }
    return nil, err
  }
  return toDomainTodo(dbTodo), nil
}

func (r *todoRepo) DeleteByRoutineID(ctx context.Context, routineID string, userID string) error {
  parsedRoutineID, err := uuid.Parse(routineID)
  if err != nil {
    return domain.ErrInvalidUUID
  }
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return domain.ErrInvalidUUID
  }

  arg := sqlc.DeleteTodosByRoutineIDParams{
    RoutineID: uuid.NullUUID{UUID: parsedRoutineID, Valid: true},
    UserID:    parsedUserID,
  }

  return r.queries.DeleteTodosByRoutineID(ctx, arg)
}

func toDomainTodo(dbTodo sqlc.Todo) *domain.Todo {
  return &domain.Todo{
    ID:           dbTodo.ID.String(),
    UserID:       dbTodo.UserID.String(),
    CategoryID:   utils.NullUUIDToPtr(dbTodo.CategoryID),
    RoutineID:    utils.NullUUIDToPtr(dbTodo.RoutineID),
    Title:        dbTodo.Title,
    Date:         dbTodo.Date,
    Time:         utils.NullTimeToTimeStr(dbTodo.Time),
    IsOnCalendar: dbTodo.IsOnCalendar,
    IsSecret:     dbTodo.IsSecret,
    IsCompleted:  dbTodo.IsCompleted,
    IsDeleted:    dbTodo.IsDeleted,
  }
}
