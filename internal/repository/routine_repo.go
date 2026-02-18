// internal/repository/routine_repo.go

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

type routineRepo struct {
  queries *sqlc.Queries
}

func NewRoutineRepository(conn *sql.DB) domain.RoutineRepository {
  return &routineRepo{
    queries: sqlc.New(conn),
  }
}

func (r *routineRepo) Create(ctx context.Context, userID string, req domain.CreateRoutineParams) (*domain.Routine, error) {
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  categoryID, err := utils.PtrToNullUUID(req.CategoryID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  arg := sqlc.CreateRoutineParams{
    UserID:       parsedUserID,
    CategoryID:   categoryID,
    Type:         req.Type,
    Title:        req.Title,
    Time:         utils.TimeStrToNullTime(req.Time),
    StartTime:    utils.TimeStrToNullTime(req.StartTime),
    EndTime:      utils.TimeStrToNullTime(req.EndTime),
    RepeatStart:  req.RepeatStart,
    RepeatEnd:    utils.PtrToNullTime(req.RepeatEnd),
    RepeatFreq:   req.RepeatFreq,
    RepeatDays:   req.RepeatDays,
    IsOnCalendar: utils.PtrToNullBool(req.IsOnCalendar),
    IsSecret:     req.IsSecret,
  }

  dbRoutine, err := r.queries.CreateRoutine(ctx, arg)
  if err != nil {
    return nil, err
  }
  return toDomainRoutine(dbRoutine), nil
}

func (r *routineRepo) GetByID(ctx context.Context, id string, userID string) (*domain.Routine, error) {
  parsedID, err := uuid.Parse(id)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  arg := sqlc.GetRoutineParams{
    ID:     parsedID,
    UserID: parsedUserID,
  }

  dbRoutine, err := r.queries.GetRoutine(ctx, arg)
  if err != nil {
    if err == sql.ErrNoRows {
      return nil, domain.ErrNotFound
    }
    return nil, err
  }
  return toDomainRoutine(dbRoutine), nil
}

func (r *routineRepo) ListByUser(ctx context.Context, userID string) ([]*domain.Routine, error) {
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  dbRoutines, err := r.queries.ListRoutinesByUser(ctx, parsedUserID)
  if err != nil {
    return nil, err
  }

  routines := make([]*domain.Routine, len(dbRoutines))
  for i, dbRoutine := range dbRoutines {
    routines[i] = toDomainRoutine(dbRoutine)
  }
  return routines, nil
}

func (r *routineRepo) ListByDateRange(ctx context.Context, userID string, startDate time.Time, endDate time.Time) ([]*domain.Routine, error) {
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  // $2 = repeat_end >= startDate, $3 = repeat_start <= endDate
  arg := sqlc.ListRoutinesByDateRangeParams{
    UserID:      parsedUserID,
    RepeatEnd:   sql.NullTime{Time: startDate, Valid: true},
    RepeatStart: endDate,
  }

  dbRoutines, err := r.queries.ListRoutinesByDateRange(ctx, arg)
  if err != nil {
    return nil, err
  }

  routines := make([]*domain.Routine, len(dbRoutines))
  for i, dbRoutine := range dbRoutines {
    routines[i] = toDomainRoutine(dbRoutine)
  }
  return routines, nil
}

func (r *routineRepo) ListByType(ctx context.Context, userID string, routineType string, startDate time.Time, endDate time.Time) ([]*domain.Routine, error) {
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return nil, domain.ErrInvalidUUID
  }

  // $3 = repeat_end >= startDate, $4 = repeat_start <= endDate
  arg := sqlc.ListRoutinesByTypeParams{
    UserID:      parsedUserID,
    Type:        routineType,
    RepeatEnd:   sql.NullTime{Time: startDate, Valid: true},
    RepeatStart: endDate,
  }

  dbRoutines, err := r.queries.ListRoutinesByType(ctx, arg)
  if err != nil {
    return nil, err
  }

  routines := make([]*domain.Routine, len(dbRoutines))
  for i, dbRoutine := range dbRoutines {
    routines[i] = toDomainRoutine(dbRoutine)
  }
  return routines, nil
}

func (r *routineRepo) Update(ctx context.Context, id string, userID string, req domain.UpdateRoutineParams) (*domain.Routine, error) {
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

  arg := sqlc.UpdateRoutineParams{
    ID:           parsedID,
    UserID:       parsedUserID,
    CategoryID:   categoryID,
    Title:        req.Title,
    Time:         utils.TimeStrToNullTime(req.Time),
    StartTime:    utils.TimeStrToNullTime(req.StartTime),
    EndTime:      utils.TimeStrToNullTime(req.EndTime),
    RepeatStart:  req.RepeatStart,
    RepeatEnd:    utils.PtrToNullTime(req.RepeatEnd),
    RepeatFreq:   req.RepeatFreq,
    RepeatDays:   req.RepeatDays,
    IsOnCalendar: utils.PtrToNullBool(req.IsOnCalendar),
    IsSecret:     req.IsSecret,
  }

  dbRoutine, err := r.queries.UpdateRoutine(ctx, arg)
  if err != nil {
    if err == sql.ErrNoRows {
      return nil, domain.ErrNotFound
    }
    return nil, err
  }
  return toDomainRoutine(dbRoutine), nil
}

func (r *routineRepo) Delete(ctx context.Context, id string, userID string) error {
  parsedID, err := uuid.Parse(id)
  if err != nil {
    return domain.ErrInvalidUUID
  }
  parsedUserID, err := uuid.Parse(userID)
  if err != nil {
    return domain.ErrInvalidUUID
  }

  arg := sqlc.DeleteRoutineParams{
    ID:     parsedID,
    UserID: parsedUserID,
  }

  return r.queries.DeleteRoutine(ctx, arg)
}

func toDomainRoutine(dbRoutine sqlc.Routine) *domain.Routine {
  return &domain.Routine{
    ID:           dbRoutine.ID.String(),
    UserID:       dbRoutine.UserID.String(),
    CategoryID:   utils.NullUUIDToPtr(dbRoutine.CategoryID),
    Type:         dbRoutine.Type,
    Title:        dbRoutine.Title,
    Time:         utils.NullTimeToTimeStr(dbRoutine.Time),
    StartTime:    utils.NullTimeToTimeStr(dbRoutine.StartTime),
    EndTime:      utils.NullTimeToTimeStr(dbRoutine.EndTime),
    RepeatStart:  dbRoutine.RepeatStart,
    RepeatEnd:    utils.NullTimeToPtr(dbRoutine.RepeatEnd),
    RepeatFreq:   dbRoutine.RepeatFreq,
    RepeatDays:   dbRoutine.RepeatDays,
    IsOnCalendar: utils.NullBoolToPtr(dbRoutine.IsOnCalendar),
    IsSecret:     dbRoutine.IsSecret,
  }
}
