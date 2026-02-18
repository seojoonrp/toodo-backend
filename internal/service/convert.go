// internal/service/convert.go

package service

import (
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/seojoonrp/toodo-backend/internal/db/sqlc"
	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/internal/utils"
)

// pgtype helpers

func pgTimestamptzToTime(t pgtype.Timestamptz) time.Time {
	return t.Time
}

func pgTimestamptzToPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func pgDateToTime(d pgtype.Date) time.Time {
	return d.Time
}

func pgDateToPtr(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	return &d.Time
}

func pgTimeToStr(t pgtype.Time) *string {
	if !t.Valid {
		return nil
	}
	totalSeconds := t.Microseconds / 1_000_000
	hours := totalSeconds / 3600
	minutes := (totalSeconds % 3600) / 60
	s := fmt.Sprintf("%02d:%02d", hours, minutes)
	return &s
}

func timeToPgDate(t time.Time) pgtype.Date {
	return pgtype.Date{Time: t, Valid: true}
}

// domain converters

func toDomainUser(dbUser sqlc.User) *domain.User {
	return &domain.User{
		ID:           dbUser.ID.String(),
		Email:        dbUser.Email,
		Nickname:     dbUser.Nickname,
		ProfileColor: dbUser.ProfileColor,
		Provider:     dbUser.Provider,
		SocialID:     dbUser.SocialID,
		IsAgreed:     dbUser.IsAgreed,
		AgreedAt:     pgTimestamptzToPtr(dbUser.AgreedAt),
		CreatedAt:    pgTimestamptzToTime(dbUser.CreatedAt),
		UpdatedAt:    pgTimestamptzToTime(dbUser.UpdatedAt),
	}
}

func toDomainReminder(dbReminder sqlc.Reminder) *domain.Reminder {
	return &domain.Reminder{
		ID:     dbReminder.ID.String(),
		UserID: dbReminder.UserID.String(),
		Title:  dbReminder.Title,
		Date:   pgDateToTime(dbReminder.Date),
	}
}

func toDomainTodo(dbTodo sqlc.Todo) *domain.Todo {
	return &domain.Todo{
		ID:           dbTodo.ID.String(),
		UserID:       dbTodo.UserID.String(),
		CategoryID:   utils.UUIDPtrToStrPtr(dbTodo.CategoryID),
		RoutineID:    utils.UUIDPtrToStrPtr(dbTodo.RoutineID),
		Title:        dbTodo.Title,
		Date:         pgDateToTime(dbTodo.Date),
		Time:         pgTimeToStr(dbTodo.Time),
		IsOnCalendar: dbTodo.IsOnCalendar,
		IsSecret:     dbTodo.IsSecret,
		IsCompleted:  dbTodo.IsCompleted,
		IsDeleted:    dbTodo.IsDeleted,
	}
}

func toDomainRoutine(dbRoutine sqlc.Routine) *domain.Routine {
	return &domain.Routine{
		ID:           dbRoutine.ID.String(),
		UserID:       dbRoutine.UserID.String(),
		CategoryID:   utils.UUIDPtrToStrPtr(dbRoutine.CategoryID),
		Type:         dbRoutine.Type,
		Title:        dbRoutine.Title,
		Time:         pgTimeToStr(dbRoutine.Time),
		StartTime:    pgTimeToStr(dbRoutine.StartTime),
		EndTime:      pgTimeToStr(dbRoutine.EndTime),
		RepeatStart:  pgDateToTime(dbRoutine.RepeatStart),
		RepeatEnd:    pgDateToPtr(dbRoutine.RepeatEnd),
		RepeatFreq:   dbRoutine.RepeatFreq,
		RepeatDays:   dbRoutine.RepeatDays,
		IsOnCalendar: dbRoutine.IsOnCalendar,
		IsSecret:     dbRoutine.IsSecret,
	}
}

func toDomainCategory(dbCategory sqlc.Category) *domain.Category {
	return &domain.Category{
		ID:        dbCategory.ID.String(),
		UserID:    dbCategory.UserID.String(),
		Name:      dbCategory.Name,
		ColorCode: dbCategory.ColorCode,
	}
}
