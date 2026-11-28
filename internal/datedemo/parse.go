package datedemo

import (
	"errors"
	"strings"
	"time"
)

var errDate = errors.New("invalid date")

// Exact parses the explicit English and ISO dates used by the date demos.
func Exact(text string, location *time.Location) (time.Time, error) {
	if location == nil {
		location = time.Local
	}
	for _, layout := range []string{"January 02, 2006", "January 2, 2006", "2006-01-02"} {
		if value, err := time.ParseInLocation(layout, strings.TrimSpace(text), location); err == nil {
			return value, nil
		}
	}
	return time.Time{}, errDate
}
