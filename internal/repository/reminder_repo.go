// internal/repository/reminder_repo.go

package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/seojoonrp/toodo-backend/internal/db/sqlc"
	"github.com/seojoonrp/toodo-backend/internal/domain"
)

type reminderRepo struct {
	queries *sqlc.Queries
}

func NewReminderRepository(conn *sql.DB) domain.ReminderRepository {
	return &reminderRepo{
		queries: sqlc.New(conn),
	}
}

func (r *reminderRepo) Create(ctx context.Context, userID string, title string, date time.Time) (*domain.Reminder, error) {
	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		return nil, domain.ErrInvalidUUID
	}

	arg := sqlc.CreateReminderParams{
		UserID: parsedUserID,
		Title:  title,
		Date:   date,
	}

	dbReminder, err := r.queries.CreateReminder(ctx, arg)
	if err != nil {
		return nil, err
	}
	return toDomainReminder(dbReminder), nil
}

func (r *reminderRepo) GetByID(ctx context.Context, id string, userID string) (*domain.Reminder, error) {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return nil, domain.ErrInvalidUUID
	}
	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		return nil, domain.ErrInvalidUUID
	}

	arg := sqlc.GetReminderParams{
		ID:     parsedID,
		UserID: parsedUserID,
	}

	dbReminder, err := r.queries.GetReminder(ctx, arg)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toDomainReminder(dbReminder), nil
}

func (r *reminderRepo) ListByMonth(ctx context.Context, userID string, startDate time.Time, endDate time.Time) ([]*domain.Reminder, error) {
	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		return nil, domain.ErrInvalidUUID
	}

	arg := sqlc.ListRemindersByMonthParams{
		UserID: parsedUserID,
		Date:   startDate,
		Date_2: endDate,
	}

	dbReminders, err := r.queries.ListRemindersByMonth(ctx, arg)
	if err != nil {
		return nil, err
	}

	reminders := make([]*domain.Reminder, len(dbReminders))
	for i, dbReminder := range dbReminders {
		reminders[i] = toDomainReminder(dbReminder)
	}
	return reminders, nil
}

func (r *reminderRepo) Update(ctx context.Context, id string, userID string, title string, date time.Time) (*domain.Reminder, error) {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return nil, domain.ErrInvalidUUID
	}
	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		return nil, domain.ErrInvalidUUID
	}

	arg := sqlc.UpdateReminderParams{
		ID:     parsedID,
		UserID: parsedUserID,
		Title:  title,
		Date:   date,
	}

	dbReminder, err := r.queries.UpdateReminder(ctx, arg)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toDomainReminder(dbReminder), nil
}

func (r *reminderRepo) Delete(ctx context.Context, id string, userID string) error {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return domain.ErrInvalidUUID
	}
	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		return domain.ErrInvalidUUID
	}

	arg := sqlc.DeleteReminderParams{
		ID:     parsedID,
		UserID: parsedUserID,
	}

	err = r.queries.DeleteReminder(ctx, arg)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.ErrNotFound
		}
		return err
	}
	return nil
}

func toDomainReminder(dbReminder sqlc.Reminder) *domain.Reminder {
	return &domain.Reminder{
		ID:     dbReminder.ID.String(),
		UserID: dbReminder.UserID.String(),
		Title:  dbReminder.Title,
		Date:   dbReminder.Date,
	}
}
