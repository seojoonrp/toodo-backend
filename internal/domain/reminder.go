// internal/domain/reminder.go

package domain

import (
	"context"
	"time"
)

type ReminderService interface {
	Create(ctx context.Context, userID string, title string, date string) (*Reminder, error)
	GetByID(ctx context.Context, id string, userID string) (*Reminder, error)
	ListByMonth(ctx context.Context, userID string, startDate string, endDate string) ([]*Reminder, error)
	Update(ctx context.Context, id string, userID string, title string, date string) (*Reminder, error)
	Delete(ctx context.Context, id string, userID string) error
}

type Reminder struct {
	ID     string    `json:"id"`
	UserID string    `json:"userId"`
	Title  string    `json:"title"`
	Date   time.Time `json:"date"`
}
