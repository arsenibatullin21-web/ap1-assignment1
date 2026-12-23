package main

import (
	"fmt"
)

const (
	MinYear = 1900
	MaxYear = 2100
)

func IsLeap(y int) bool {
	return y%400 == 0 || (y%4 == 0 && y%100 != 0)
}

func validateYear(y int) error {
	if y < MinYear || y > MaxYear {
		return fmt.Errorf("year %d out of range %d-%d", y, MinYear, MaxYear)
	}
	return nil
}

func DaysInMonth(y, m int) (int, error) {
	if err := validateYear(y); err != nil {
		return 0, err
	}

	switch m {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31, nil
	case 4, 6, 9, 11:
		return 30, nil
	case 2:
		if IsLeap(y) {
			return 29, nil
		}
		return 28, nil
	default:
		return 0, fmt.Errorf("invalid month %d", m)
	}
}

func validateDate(y, m, d int) error {
	days, err := DaysInMonth(y, m)
	if err != nil {
		if m < 1 || m > 12 {
			return fmt.Errorf("invalid date %04d-%02d-%02d", y, m, d)
		}
		return err
	}
	if d < 1 || d > days {
		return fmt.Errorf("invalid date %04d-%02d-%02d", y, m, d)
	}
	return nil
}

func DayOfYear(y, m, d int) (int, error) {
	if err := validateDate(y, m, d); err != nil {
		return 0, err
	}

	day := d
	for month := 1; month < m; month++ {
		days, _ := DaysInMonth(y, month)
		day += days
	}
	return day, nil
}

func AddDays(y, m, d, n int) (int, int, int, error) {
	if err := validateDate(y, m, d); err != nil {
		return 0, 0, 0, err
	}
	if n < 0 {
		return 0, 0, 0, fmt.Errorf("n must not be negative")
	}

	for ; n > 0; n-- {
		d++
		days, _ := DaysInMonth(y, m)
		if d > days {
			d = 1
			m++
			if m > 12 {
				m = 1
				y++
				if err := validateYear(y); err != nil {
					return 0, 0, 0, err
				}
			}
		}
	}

	return y, m, d, nil
}

func Weekday(y, m, d int) (string, error) {
	if err := validateDate(y, m, d); err != nil {
		return "", err
	}

	daysSinceStart := 0
	for year := MinYear; year < y; year++ {
		daysSinceStart += 365
		if IsLeap(year) {
			daysSinceStart++
		}
	}

	dayOfYear, _ := DayOfYear(y, m, d)
	daysSinceStart += dayOfYear - 1

	weekdays := []string{
		"Monday", "Tuesday", "Wednesday", "Thursday",
		"Friday", "Saturday", "Sunday",
	}
	return weekdays[daysSinceStart%len(weekdays)], nil
}

func printDayOfYear(y, m, d int) {
	day, err := DayOfYear(y, m, d)
	if err != nil {
		fmt.Printf("DayOfYear(%04d-%02d-%02d): %v\n", y, m, d, err)
		return
	}
	fmt.Printf("DayOfYear(%04d-%02d-%02d) = %d\n", y, m, d, day)
}

func printAddDays(y, m, d, n int) {
	newY, newM, newD, err := AddDays(y, m, d, n)
	if err != nil {
		fmt.Printf("AddDays(%04d-%02d-%02d, %d): %v\n", y, m, d, n, err)
		return
	}
	fmt.Printf("AddDays(%04d-%02d-%02d, %d) = %04d-%02d-%02d\n", y, m, d, n, newY, newM, newD)
}

func printWeekday(y, m, d int) {
	weekday, err := Weekday(y, m, d)
	if err != nil {
		fmt.Printf("Weekday(%04d-%02d-%02d): %v\n", y, m, d, err)
		return
	}
	fmt.Printf("Weekday(%04d-%02d-%02d) = %s\n", y, m, d, weekday)
}

func main() {
	printDayOfYear(2026, 9, 1)
	printDayOfYear(2024, 12, 31)
	printDayOfYear(2026, 2, 29)

	printAddDays(2026, 12, 25, 10)
	printAddDays(2024, 2, 28, 1)
	printAddDays(2026, 1, 31, 365)
	printAddDays(2026, 1, 1, -1)

	printWeekday(2000, 1, 1)
	printWeekday(2026, 9, 1)
	printWeekday(2026, 12, 13)
	printWeekday(1899, 12, 31)
}
