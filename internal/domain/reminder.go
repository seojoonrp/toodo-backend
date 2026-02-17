// internal/domain/reminder.go

package domain

import (
	"context"
	"time"
)

type ReminderRepository interface {
	Create(ctx context.Context, userID string, title string, date time.Time) (*Reminder, error)
	GetByID(ctx context.Context, id string, userID string) (*Reminder, error)
	ListByMonth(ctx context.Context, userID string, startDate time.Time, endDate time.Time) ([]*Reminder, error)
	Update(ctx context.Context, id string, userID string, title string, date time.Time) (*Reminder, error)
	Delete(ctx context.Context, id string, userID string) error
}

type ReminderService interface {
	Create(ctx context.Context, userID string, req CreateReminderRequest) (*Reminder, error)
	GetByID(ctx context.Context, id string, userID string) (*Reminder, error)
	ListByMonth(ctx context.Context, userID string, startDate string, endDate string) ([]*Reminder, error)
	Update(ctx context.Context, id string, userID string, req UpdateReminderRequest) (*Reminder, error)
	Delete(ctx context.Context, id string, userID string) error
}

type Reminder struct {
	ID     string    `json:"id"`
	UserID string    `json:"user_id"`
	Title  string    `json:"title"`
	Date   time.Time `json:"date"`
}

type CreateReminderRequest struct {
	Title string `json:"title" binding:"required"`
	Date  string `json:"date" binding:"required"` // YYYY-MM-DD
}

type UpdateReminderRequest struct {
	Title string `json:"title" binding:"required"`
	Date  string `json:"date" binding:"required"` // YYYY-MM-DD
}
