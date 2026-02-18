// pkg/utils/routine.go

package utils

import (
  "time"

  "github.com/seojoonrp/toodo-backend/internal/domain"
)

func ExpandRoutineToTodos(routine *domain.Routine, startDate time.Time, endDate time.Time) []*domain.Todo {
  var todos []*domain.Todo

  iterStart := routine.RepeatStart
  if startDate.After(iterStart) {
    iterStart = startDate
  }

  iterEnd := endDate
  if routine.RepeatEnd != nil && routine.RepeatEnd.Before(iterEnd) {
    iterEnd = *routine.RepeatEnd
  }

  for d := iterStart; !d.After(iterEnd); d = d.AddDate(0, 0, 1) {
    if !matchesFrequency(routine, d) {
      continue
    }

    isOnCalendar := false
    if routine.IsOnCalendar != nil {
      isOnCalendar = *routine.IsOnCalendar
    }

    todo := &domain.Todo{
      ID:           "",
      UserID:       routine.UserID,
      CategoryID:   routine.CategoryID,
      RoutineID:    &routine.ID,
      Title:        routine.Title,
      Date:         d,
      Time:         routine.Time,
      IsOnCalendar: isOnCalendar,
      IsSecret:     routine.IsSecret,
      IsCompleted:  false,
      IsDeleted:    false,
    }
    todos = append(todos, todo)
  }

  return todos
}

func matchesFrequency(routine *domain.Routine, date time.Time) bool {
  switch routine.RepeatFreq {
  case "DAILY":
    return true
  case "WEEKLY":
    weekday := int16(date.Weekday()) // 0=Sunday, 1=Monday, ..., 6=Saturday
    for _, day := range routine.RepeatDays {
      if day == weekday {
        return true
      }
    }
    return false
  default:
    return false
  }
}
