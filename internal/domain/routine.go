// internal/domain/routine.go

package domain

import "time"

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
