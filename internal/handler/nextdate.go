package handler

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func afterNow(date, now time.Time) bool {
	dy, dm, dd := date.Date()
	ny, nm, nd := now.Date()
	if dy != ny {
		return dy > ny
	}
	if dm != nm {
		return dm > nm
	}
	return dd > nd
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("empty repeat")
	}

	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Fields(repeat)
	if len(parts) < 1 {
		return "", fmt.Errorf("invalid repeat format")
	}

	switch parts[0] {
	case "d":
		return nextDaily(now, date, parts)
	case "y":
		return nextYearly(now, date, parts)
	case "w":
		return nextWeekly(now, date, parts)
	case "m":
		return nextMonthly(now, date, parts)
	default:
		return "", fmt.Errorf("unsupported repeat format")
	}
}

func nextDaily(now, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid daily repeat")
	}
	interval, err := strconv.Atoi(parts[1])
	if err != nil || interval <= 0 || interval > 400 {
		return "", fmt.Errorf("invalid daily interval")
	}
	for {
		date = date.AddDate(0, 0, interval)
		if afterNow(date, now) {
			break
		}
	}
	return date.Format(DateFormat), nil
}

func nextYearly(now, date time.Time, parts []string) (string, error) {
	if len(parts) != 1 {
		return "", fmt.Errorf("invalid yearly repeat")
	}
	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			break
		}
	}
	return date.Format(DateFormat), nil
}

func nextWeekly(now, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid weekly repeat")
	}
	allowed := make(map[int]bool)
	for _, s := range strings.Split(parts[1], ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			return "", fmt.Errorf("invalid weekday")
		}
		day, err := strconv.Atoi(s)
		if err != nil || day < 1 || day > 7 {
			return "", fmt.Errorf("invalid weekday")
		}
		allowed[day] = true
	}

	for {
		date = date.AddDate(0, 0, 1)
		if !afterNow(date, now) {
			continue
		}
		weekday := int(date.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		if allowed[weekday] {
			return date.Format(DateFormat), nil
		}
	}
}

func nextMonthly(now, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 || len(parts) > 3 {
		return "", fmt.Errorf("invalid monthly repeat")
	}

	days, err := parseMonthDays(parts[1])
	if err != nil {
		return "", err
	}

	months := make(map[int]bool)
	if len(parts) == 3 {
		for _, s := range strings.Split(parts[2], ",") {
			s = strings.TrimSpace(s)
			if s == "" {
				return "", fmt.Errorf("invalid month")
			}
			m, err := strconv.Atoi(s)
			if err != nil || m < 1 || m > 12 {
				return "", fmt.Errorf("invalid month")
			}
			months[m] = true
		}
	} else {
		for m := 1; m <= 12; m++ {
			months[m] = true
		}
	}

	for {
		date = date.AddDate(0, 0, 1)
		if !afterNow(date, now) {
			continue
		}
		if !months[int(date.Month())] {
			continue
		}
		if monthDayMatches(date, days) {
			return date.Format(DateFormat), nil
		}
	}
}

func parseMonthDays(raw string) ([]int, error) {
	var days []int
	for _, s := range strings.Split(raw, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			return nil, fmt.Errorf("invalid month day")
		}
		day, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("invalid month day")
		}
		if day < -2 || day == 0 || day > 31 {
			return nil, fmt.Errorf("invalid month day")
		}
		days = append(days, day)
	}
	if len(days) == 0 {
		return nil, fmt.Errorf("invalid month day")
	}
	return days, nil
}

func monthDayMatches(date time.Time, days []int) bool {
	dom := date.Day()
	lastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, date.Location()).Day()
	for _, d := range days {
		switch {
		case d > 0 && dom == d:
			return true
		case d == -1 && dom == lastDay:
			return true
		case d == -2 && dom == lastDay-1:
			return true
		}
	}
	return false
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		var err error
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	next, err := NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	if _, err := w.Write([]byte(next)); err != nil {
		log.Printf("nextDateHandler: %v", err)
	}
}
