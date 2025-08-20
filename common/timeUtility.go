package common

import (
	"fmt"
	"time"
)

func AgeYMDE(startStr, endStr string) (years, months, days int, err error) {
	const layout = "2006-01-02"

	start, err := time.Parse(layout, startStr)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("parse start: %w", err)
	}
	end, err := time.Parse(layout, endStr)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("parse end: %w", err)
	}

	// If end is before start, swap signs at the end
	sign := 1
	if end.Before(start) {
		start, end = end, start
		sign = -1
	}

	// Initial rough differences
	y := end.Year() - start.Year()
	m := int(end.Month()) - int(start.Month())
	d := end.Day() - start.Day()

	// Adjust day borrow if needed
	if d < 0 {
		// Borrow one month from end date
		// Get the last day of the previous month relative to end
		prevMonth := end.AddDate(0, -1, 0)
		// Days in the borrowed month
		daysInPrevMonth := daysInMonth(prevMonth.Year(), prevMonth.Month())
		d += daysInPrevMonth
		m -= 1
	}

	// Adjust month borrow if needed
	if m < 0 {
		m += 12
		y -= 1
	}

	return sign * y, sign * m, sign * d, nil
}

func daysInMonth(year int, month time.Month) int {
	// First day of next month minus one day
	t := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
	return t.Day()
}

func AgeYears(startStr, endStr string) (int, error) {
	const layout = "2006-01-02"

	start, err := time.Parse(layout, startStr)
	if err != nil {
		return 0, fmt.Errorf("parse start: %w", err)
	}
	end, err := time.Parse(layout, endStr)
	if err != nil {
		return 0, fmt.Errorf("parse end: %w", err)
	}

	sign := 1
	if end.Before(start) {
		start, end = end, start
		sign = -1
	}

	years := end.Year() - start.Year()

	// Has the birthday occurred this year?
	birthdayThisYear := time.Date(end.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)

	// Handle Feb 29 birthdays by shifting to Feb 28 in non-leap years for “age” purposes.
	if start.Month() == time.February && start.Day() == 29 {
		// If not a leap year, use Feb 28
		if !isLeap(end.Year()) {
			birthdayThisYear = time.Date(end.Year(), time.February, 28, 0, 0, 0, 0, time.UTC)
		}
	}

	if end.Before(birthdayThisYear) {
		years--
	}

	return sign * years, nil
}

func isLeap(year int) bool {
	// Leap year rule: divisible by 4; centuries must be divisible by 400
	if year%4 != 0 {
		return false
	}
	if year%100 == 0 && year%400 != 0 {
		return false
	}
	return true
}
