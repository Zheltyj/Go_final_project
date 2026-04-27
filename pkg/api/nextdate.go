package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var dateFormat string = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", nil
	}

	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid date format")
	}

	parts := strings.Split(repeat, " ")

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", fmt.Errorf("invalid repeat interval format")
		}
		repIntD, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("string convert error")
		}
		if repIntD < 1 || repIntD > 400 {
			return "", fmt.Errorf("repeat interval out of range")
		}

		for {
			date = date.AddDate(0, 0, repIntD)
			if afterNow(date, now) {
				break
			}
		}

	case "y":
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
	default:
		return "", fmt.Errorf("invalid repeat format")
	}

	return date.Format(dateFormat), nil
}

func afterNow(date, now time.Time) bool {
	dateOnly := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	nowOnly := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return dateOnly.After(nowOnly)
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		var err error
		now, err = time.Parse(dateFormat, nowStr)
		if err != nil {
			writeJSONError(w, "invalid date format", http.StatusBadRequest)
			return
		}
	}

	if dateStr == "" {
		writeJSONError(w, "no date", http.StatusBadRequest)
		return
	}

	nextDateStr, err := NextDate(now, dateStr, repeat)
	if err != nil {
		writeJSONError(w, "nextdate error"+err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, nextDateStr, http.StatusOK)
}
