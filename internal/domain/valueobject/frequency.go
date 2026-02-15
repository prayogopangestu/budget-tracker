package valueobject

import (
	"errors"
	"time"
)

// Frequency represents how often a recurring transaction occurs
type Frequency string

const (
	FrequencyDaily    Frequency = "daily"
	FrequencyWeekly   Frequency = "weekly"
	FrequencyBiWeekly Frequency = "biweekly"
	FrequencyMonthly  Frequency = "monthly"
	FrequencyYearly   Frequency = "yearly"
)

var (
	ErrInvalidFrequency = errors.New("invalid frequency")
)

// NewFrequency creates a new Frequency
func NewFrequency(f string) (Frequency, error) {
	switch Frequency(f) {
	case FrequencyDaily, FrequencyWeekly, FrequencyBiWeekly, FrequencyMonthly, FrequencyYearly:
		return Frequency(f), nil
	default:
		return "", ErrInvalidFrequency
	}
}

// String returns the string representation
func (f Frequency) String() string {
	return string(f)
}

// IsValid checks if the frequency is valid
func (f Frequency) IsValid() bool {
	return f == FrequencyDaily || f == FrequencyWeekly || f == FrequencyBiWeekly ||
		f == FrequencyMonthly || f == FrequencyYearly
}

// NextOccurrence calculates the next occurrence date from a given date
func (f Frequency) NextOccurrence(from time.Time) time.Time {
	switch f {
	case FrequencyDaily:
		return from.AddDate(0, 0, 1)
	case FrequencyWeekly:
		return from.AddDate(0, 0, 7)
	case FrequencyBiWeekly:
		return from.AddDate(0, 0, 14)
	case FrequencyMonthly:
		return from.AddDate(0, 1, 0)
	case FrequencyYearly:
		return from.AddDate(1, 0, 0)
	default:
		return from
	}
}

// OccurrencesInPeriod returns the number of occurrences between start and end dates
func (f Frequency) OccurrencesInPeriod(start, end time.Time) int {
	if end.Before(start) {
		return 0
	}

	var days int
	if end.Sub(start).Hours() > 24 {
		days = int(end.Sub(start).Hours()/24) + 1
	}

	switch f {
	case FrequencyDaily:
		return days
	case FrequencyWeekly:
		return days / 7
	case FrequencyBiWeekly:
		return days / 14
	case FrequencyMonthly:
		months := (end.Year()-start.Year())*12 + int(end.Month()-start.Month())
		return months
	case FrequencyYearly:
		return end.Year() - start.Year()
	default:
		return 0
	}
}
