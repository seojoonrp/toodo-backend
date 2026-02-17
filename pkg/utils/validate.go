// pkg/utils/validate.go

package utils

import (
	"errors"
	"time"
)

func ValidateDateRange(start time.Time, end time.Time) error {
	if end.Before(start) {
		return errors.New("END_DATE_BEFORE_START_DATE")
	}

	diff := end.Sub(start)
	if diff.Hours() > 24*100 {
		return errors.New("DATE_RANGE_TOO_LARGE")
	}

	return nil
}
