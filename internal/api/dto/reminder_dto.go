// internal/api/dto/reminder_dto.go

package dto

import "github.com/seojoonrp/toodo-backend/internal/domain"

// Request DTOs

type CreateReminderRequest struct {
	Title string `json:"title" validate:"required"`
	Date  string `json:"date" validate:"required"` // YYYY-MM-DD
}

type UpdateReminderRequest struct {
	Title string `json:"title" validate:"required"`
	Date  string `json:"date" validate:"required"` // YYYY-MM-DD
}

// Response DTOs

type ReminderResponse struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Date  string `json:"date"` // YYYY-MM-DD
}

func NewReminderResponse(r *domain.Reminder) ReminderResponse {
	return ReminderResponse{
		ID:    r.ID,
		Title: r.Title,
		Date:  r.Date.Format("2006-01-02"),
	}
}

func NewReminderListResponse(reminders []*domain.Reminder) []ReminderResponse {
	result := make([]ReminderResponse, len(reminders))
	for i, r := range reminders {
		result[i] = NewReminderResponse(r)
	}
	return result
}
