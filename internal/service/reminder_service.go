// internal/service/reminder_service.go

package service

import (
	"context"
	"errors"
	"time"

	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/pkg/utils"
)

type reminderService struct {
	repo domain.ReminderRepository
}

func NewReminderService(repo domain.ReminderRepository) domain.ReminderService {
	return &reminderService{repo: repo}
}

func (s *reminderService) Create(ctx context.Context, userID string, req domain.CreateReminderRequest) (*domain.Reminder, error) {
	parsedDate, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, utils.BadRequest(err, "INVALID_DATE_FORMAT")
	}

	reminder, err := s.repo.Create(ctx, userID, req.Title, parsedDate)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidUUID) {
			return nil, utils.BadRequest(err, "INVALID_USER_ID")
		}
		return nil, utils.Internal(err, "DB_ERROR")
	}
	return reminder, nil
}

func (s *reminderService) GetByID(ctx context.Context, id string, userID string) (*domain.Reminder, error) {
	reminder, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidUUID) {
			return nil, utils.BadRequest(err, "INVALID_ID")
		}
		if errors.Is(err, domain.ErrNotFound) {
			return nil, utils.NotFound(err, "REMINDER_NOT_FOUND")
		}
		return nil, utils.Internal(err, "DB_ERROR")
	}
	return reminder, nil
}

func (s *reminderService) ListByMonth(ctx context.Context, userID string, startDate string, endDate string) ([]*domain.Reminder, error) {
	parsedStart, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, utils.BadRequest(err, "INVALID_START_DATE_FORMAT")
	}
	parsedEnd, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, utils.BadRequest(err, "INVALID_END_DATE_FORMAT")
	}

	if err := utils.ValidateDateRange(parsedStart, parsedEnd); err != nil {
		return nil, utils.BadRequest(err, "INVALID_DATE_RANGE")
	}

	reminders, err := s.repo.ListByMonth(ctx, userID, parsedStart, parsedEnd)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidUUID) {
			return nil, utils.BadRequest(err, "INVALID_USER_ID")
		}
		return nil, utils.Internal(err, "DB_ERROR")
	}
	return reminders, nil
}

func (s *reminderService) Update(ctx context.Context, id string, userID string, req domain.UpdateReminderRequest) (*domain.Reminder, error) {
	parsedDate, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, utils.BadRequest(err, "INVALID_DATE_FORMAT")
	}

	reminder, err := s.repo.Update(ctx, id, userID, req.Title, parsedDate)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidUUID) {
			return nil, utils.BadRequest(err, "INVALID_ID")
		}
		if errors.Is(err, domain.ErrNotFound) {
			return nil, utils.NotFound(err, "REMINDER_NOT_FOUND")
		}
		return nil, utils.Internal(err, "DB_ERROR")
	}
	return reminder, nil
}

func (s *reminderService) Delete(ctx context.Context, id string, userID string) error {
	err := s.repo.Delete(ctx, id, userID)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidUUID) {
			return utils.BadRequest(err, "INVALID_ID")
		}
		if errors.Is(err, domain.ErrNotFound) {
			return utils.NotFound(err, "REMINDER_NOT_FOUND")
		}
		return utils.Internal(err, "DB_ERROR")
	}
	return nil
}
