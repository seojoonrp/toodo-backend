// internal/domain/routine.go

package domain

import (
  "context"
  "time"
)

type RoutineRepository interface {
  Create(ctx context.Context, userID string, req CreateRoutineParams) (*Routine, error)
  GetByID(ctx context.Context, id string, userID string) (*Routine, error)
  ListByUser(ctx context.Context, userID string) ([]*Routine, error)
  ListByDateRange(ctx context.Context, userID string, startDate time.Time, endDate time.Time) ([]*Routine, error)
  ListByType(ctx context.Context, userID string, routineType string, startDate time.Time, endDate time.Time) ([]*Routine, error)
  Update(ctx context.Context, id string, userID string, req UpdateRoutineParams) (*Routine, error)
  Delete(ctx context.Context, id string, userID string) error
}

type Routine struct {
  ID           string     `json:"id"`
  UserID       string     `json:"userId"`
  CategoryID   *string    `json:"categoryId,omitempty" extensions:"x-nullable"`
  Type         string     `json:"type"`
  Title        string     `json:"title"`
  Time         *string    `json:"time,omitempty" extensions:"x-nullable"`
  StartTime    *string    `json:"startTime,omitempty" extensions:"x-nullable"`
  EndTime      *string    `json:"endTime,omitempty" extensions:"x-nullable"`
  RepeatStart  time.Time  `json:"repeatStart"`
  RepeatEnd    *time.Time `json:"repeatEnd,omitempty" extensions:"x-nullable"`
  RepeatFreq   string     `json:"repeatFreq"`
  RepeatDays   []int16    `json:"repeatDays"`
  IsOnCalendar *bool      `json:"isOnCalendar,omitempty" extensions:"x-nullable"`
  IsSecret     bool       `json:"isSecret"`
}

type CreateRoutineParams struct {
  CategoryID   *string    `json:"categoryId,omitempty"`
  Type         string     `json:"type"`
  Title        string     `json:"title"`
  Time         *string    `json:"time,omitempty"`
  StartTime    *string    `json:"startTime,omitempty"`
  EndTime      *string    `json:"endTime,omitempty"`
  RepeatStart  time.Time  `json:"repeatStart"`
  RepeatEnd    *time.Time `json:"repeatEnd,omitempty"`
  RepeatFreq   string     `json:"repeatFreq"`
  RepeatDays   []int16    `json:"repeatDays"`
  IsOnCalendar *bool      `json:"isOnCalendar,omitempty"`
  IsSecret     bool       `json:"isSecret"`
}

type UpdateRoutineParams struct {
  CategoryID   *string    `json:"categoryId,omitempty"`
  Title        string     `json:"title"`
  Time         *string    `json:"time,omitempty"`
  StartTime    *string    `json:"startTime,omitempty"`
  EndTime      *string    `json:"endTime,omitempty"`
  RepeatStart  time.Time  `json:"repeatStart"`
  RepeatEnd    *time.Time `json:"repeatEnd,omitempty"`
  RepeatFreq   string     `json:"repeatFreq"`
  RepeatDays   []int16    `json:"repeatDays"`
  IsOnCalendar *bool      `json:"isOnCalendar,omitempty"`
  IsSecret     bool       `json:"isSecret"`
}
