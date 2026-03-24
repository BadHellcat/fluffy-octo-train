package api

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeatStr := r.FormValue("repeat")

	var now time.Time
	var err error
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	next, err := NextDate(now, dateStr, repeatStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, err := w.Write([]byte(next)); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("правило повторения не указано")
	}

	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("некорректная дата: %w", err)
	}

	parts := strings.Fields(repeat)
	rule := parts[0]

	switch rule {
	case "d":
		return nextDateDays(now, date, parts)
	case "y":
		return nextDateYear(now, date)
	case "w":
		return nextDateWeek(now, date, parts)
	case "m":
		return nextDateMonth(now, date, parts)
	default:
		return "", fmt.Errorf("неподдерживаемое правило: %s", rule)
	}
}

func nextDateDays(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", errors.New("не указан интервал в днях")
	}
	days, err := strconv.Atoi(parts[1])
	if err != nil || days < 1 || days > 400 {
		return "", fmt.Errorf("некорректный интервал дней: %s", parts[1])
	}

	for {
		date = date.AddDate(0, 0, days)
		if date.After(now) {
			break
		}
	}
	return date.Format(DateFormat), nil
}

func nextDateYear(now time.Time, date time.Time) (string, error) {
	for {
		date = date.AddDate(1, 0, 0)
		if date.After(now) {
			break
		}
	}
	return date.Format(DateFormat), nil
}

func nextDateWeek(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", errors.New("не указаны дни недели")
	}

	var weekdays [8]bool
	for _, s := range strings.Split(parts[1], ",") {
		d, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil || d < 1 || d > 7 {
			return "", fmt.Errorf("некорректный день недели: %s", s)
		}
		weekdays[d] = true
	}

	// Начинаем поиск с date или now+1, в зависимости от того, что позже
	candidate := date
	if !candidate.After(now) {
		candidate = now
	}
	candidate = candidate.AddDate(0, 0, 1)

	for i := 0; i < 8; i++ {
		wd := goWeekdayToISO(candidate.Weekday())
		if weekdays[wd] {
			return candidate.Format(DateFormat), nil
		}
		candidate = candidate.AddDate(0, 0, 1)
	}
	return "", errors.New("не удалось найти следующую дату")
}

// goWeekdayToISO converts Go's time.Weekday (Sunday=0) to ISO (Monday=1, Sunday=7)
func goWeekdayToISO(wd time.Weekday) int {
	if wd == time.Sunday {
		return 7
	}
	return int(wd)
}

func nextDateMonth(now time.Time, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", errors.New("не указаны дни месяца")
	}

	dayStrs := strings.Split(parts[1], ",")
	var days []int
	for _, s := range dayStrs {
		d, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil || d == 0 || d > 31 || d < -2 {
			return "", fmt.Errorf("некорректный день месяца: %s", s)
		}
		days = append(days, d)
	}

	var months [13]bool
	allMonths := true
	if len(parts) >= 3 {
		allMonths = false
		for _, s := range strings.Split(parts[2], ",") {
			m, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil || m < 1 || m > 12 {
				return "", fmt.Errorf("некорректный месяц: %s", s)
			}
			months[m] = true
		}
	}

	// Начинаем с date или now, в зависимости от того, что позже
	candidate := date
	if !candidate.After(now) {
		candidate = now.AddDate(0, 0, 1)
	} else {
		candidate = date
	}

	// Ищем максимум 2 года вперёд
	limit := now.AddDate(2, 0, 0)
	for candidate.Before(limit) {
		mo := int(candidate.Month())
		if allMonths || months[mo] {
			lastDay := daysInMonth(candidate.Year(), candidate.Month())
			for _, d := range days {
				actualDay := d
				if d == -1 {
					actualDay = lastDay
				} else if d == -2 {
					actualDay = lastDay - 1
				}
				if actualDay > 0 && actualDay <= lastDay && actualDay == candidate.Day() {
					return candidate.Format(DateFormat), nil
				}
			}
		}
		candidate = candidate.AddDate(0, 0, 1)
	}
	return "", errors.New("не удалось найти следующую дату")
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
