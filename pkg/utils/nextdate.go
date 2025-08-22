package utils

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	now = now.UTC()

	start, err := time.ParseInLocation("20060102", dstart, time.UTC)
	if err != nil {
		return "", fmt.Errorf("неверная дата dstart: %w", err)
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("пустое правило повторения")
	}

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("не указан интервал в днях")
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil || n <= 0 || n > 400 {
			return "", fmt.Errorf("неверный интервал в днях: %v", parts[1])
		}

		next := start.AddDate(0, 0, n)
		for !next.After(now) {
			next = next.AddDate(0, 0, n)
		}
		return next.Format("20060102"), nil

	case "y":
		m0, d0 := start.Month(), start.Day()
		y := start.Year() + 1

		m, d := m0, d0

		if m0 == time.February && d0 == 29 && !isLeap(y) {
			m, d = time.March, 1
		}
		next := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)

		for !next.After(now) {
			y++
			m, d = m0, d0
			if m0 == time.February && d0 == 29 && !isLeap(y) {
				m, d = time.March, 1
			}
			next = time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
		}
		return next.Format("20060102"), nil

	default:
		return "", fmt.Errorf("неподдерживаемый формат повтора: %s", repeat)
	}
}

func isLeap(year int) bool {
	return (year%4 == 0 && year%100 != 0) || (year%400 == 0)
}
