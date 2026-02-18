// internal/domain/todo.go

package domain

import "time"

type Todo struct {
	ID           string    `json:"id"`
	UserID       string    `json:"userId"`
	CategoryID   *string   `json:"categoryId,omitempty" extensions:"x-nullable"`
	RoutineID    *string   `json:"routineId,omitempty" extensions:"x-nullable"`
	Title        string    `json:"title"`
	Date         time.Time `json:"date"`
	Time         *string   `json:"time,omitempty" extensions:"x-nullable"`
	IsOnCalendar bool      `json:"isOnCalendar"`
	IsSecret     bool      `json:"isSecret"`
	IsCompleted  bool      `json:"isCompleted"`
	IsDeleted    bool      `json:"isDeleted"`
}
