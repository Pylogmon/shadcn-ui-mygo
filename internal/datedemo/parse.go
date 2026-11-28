package datedemo

import (
	"errors"
	"strconv"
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

// Relative implements the date demos' English day, week and weekday phrases.
// Relative changes keep the reference's local clock across DST boundaries.
func Relative(text string, reference time.Time) (time.Time, error) {
	query := strings.ToLower(strings.Join(strings.Fields(text), " "))
	switch query {
	case "today":
		return reference, nil
	case "tomorrow":
		return reference.AddDate(0, 0, 1), nil
	case "yesterday":
		return reference.AddDate(0, 0, -1), nil
	case "next week":
		return reference.AddDate(0, 0, 7), nil
	case "last week":
		return reference.AddDate(0, 0, -7), nil
	}
	words := strings.Fields(query)
	if len(words) == 3 {
		index, unit, sign := 1, words[2], 1
		if words[2] == "ago" {
			index, unit, sign = 0, words[1], -1
		} else if words[0] != "in" {
			return Exact(text, reference.Location())
		}
		factor := 0
		switch unit {
		case "day", "days":
			factor = 1
		case "week", "weeks":
			factor = 7
		}
		if n, err := strconv.Atoi(words[index]); err == nil && factor != 0 && n >= 0 && n <= 365 {
			return reference.AddDate(0, 0, sign*n*factor), nil
		}
	}
	if len(words) == 2 && (words[0] == "next" || words[0] == "last") {
		for weekday := time.Sunday; weekday <= time.Saturday; weekday++ {
			if strings.ToLower(weekday.String()) == words[1] {
				delta := int(weekday - reference.Weekday())
				if words[0] == "last" {
					return reference.AddDate(0, 0, -((-delta+6)%7 + 1)), nil
				}
				return reference.AddDate(0, 0, (delta+6)%7+1), nil
			}
		}
	}
	return Exact(text, reference.Location())
}
