// internal/service/reminder_service.go

package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/seojoonrp/toodo-backend/internal/api/httputil"
	"github.com/seojoonrp/toodo-backend/internal/db/sqlc"
	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/internal/utils"
)

type reminderService struct {
	queries *sqlc.Queries
}

func NewReminderService(queries *sqlc.Queries) domain.ReminderService {
	return &reminderService{queries: queries}
}

func (s *reminderService) Create(ctx context.Context, userID string, title string, date string) (*domain.Reminder, error) {
	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		return nil, httputil.BadRequest(err, "INVALID_USER_ID")
	}

	parsedDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, httputil.BadRequest(err, "INVALID_DATE_FORMAT")
	}

	dbReminder, err := s.queries.CreateReminder(ctx, sqlc.CreateReminderParams{
		UserID: parsedUserID,
		Title:  title,
		Date:   timeToPgDate(parsedDate),
	})
	if err != nil {
		return nil, httputil.Internal(err, "DB_ERROR")
	}
	return toDomainReminder(dbReminder), nil
}

func (s *reminderService) GetByID(ctx context.Context, id string, userID string) (*domain.Reminder, error) {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return nil, httputil.BadRequest(err, "INVALID_ID")
	}
	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		return nil, httputil.BadRequest(err, "INVALID_USER_ID")
	}

	dbReminder, err := s.queries.GetReminder(ctx, sqlc.GetReminderParams{
		ID:     parsedID,
		UserID: parsedUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, httputil.NotFound(err, "REMINDER_NOT_FOUND")
		}
		return nil, httputil.Internal(err, "DB_ERROR")
	}
	return toDomainReminder(dbReminder), nil
}

func (s *reminderService) ListByMonth(ctx context.Context, userID string, startDate string, endDate string) ([]*domain.Reminder, error) {
	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		return nil, httputil.BadRequest(err, "INVALID_USER_ID")
	}

	parsedStart, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, httputil.BadRequest(err, "INVALID_START_DATE_FORMAT")
	}
	parsedEnd, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, httputil.BadRequest(err, "INVALID_END_DATE_FORMAT")
	}

	if err := utils.ValidateDateRange(parsedStart, parsedEnd); err != nil {
		return nil, httputil.BadRequest(err, "INVALID_DATE_RANGE")
	}

	dbReminders, err := s.queries.ListRemindersByMonth(ctx, sqlc.ListRemindersByMonthParams{
		UserID: parsedUserID,
		Date:   timeToPgDate(parsedStart),
		Date_2: timeToPgDate(parsedEnd),
	})
	if err != nil {
		return nil, httputil.Internal(err, "DB_ERROR")
	}

	reminders := make([]*domain.Reminder, len(dbReminders))
	for i, dbReminder := range dbReminders {
		reminders[i] = toDomainReminder(dbReminder)
	}
	return reminders, nil
}

func (s *reminderService) Update(ctx context.Context, id string, userID string, title string, date string) (*domain.Reminder, error) {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return nil, httputil.BadRequest(err, "INVALID_ID")
	}
	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		return nil, httputil.BadRequest(err, "INVALID_USER_ID")
	}

	parsedDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, httputil.BadRequest(err, "INVALID_DATE_FORMAT")
	}

	dbReminder, err := s.queries.UpdateReminder(ctx, sqlc.UpdateReminderParams{
		ID:     parsedID,
		UserID: parsedUserID,
		Title:  title,
		Date:   timeToPgDate(parsedDate),
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, httputil.NotFound(err, "REMINDER_NOT_FOUND")
		}
		return nil, httputil.Internal(err, "DB_ERROR")
	}
	return toDomainReminder(dbReminder), nil
}

func (s *reminderService) Delete(ctx context.Context, id string, userID string) error {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return httputil.BadRequest(err, "INVALID_ID")
	}
	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		return httputil.BadRequest(err, "INVALID_USER_ID")
	}

	if err := s.queries.DeleteReminder(ctx, sqlc.DeleteReminderParams{
		ID:     parsedID,
		UserID: parsedUserID,
	}); err != nil {
		if err == pgx.ErrNoRows {
			return httputil.NotFound(err, "REMINDER_NOT_FOUND")
		}
		return httputil.Internal(err, "DB_ERROR")
	}
	return nil
}
