package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"Go_final_project/pkg/db"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var task db.Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJSONError(w, "decode error", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(task.Title) == "" {
		writeJSONError(w, "no title", http.StatusBadRequest)
		return
	}

	err = checkDate(&task)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(db.DB, &task)
	if err != nil {
		writeJSONError(w, "add task error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]any{
		"id": id,
	}, http.StatusOK)
}

func checkDate(task *db.Task) error {
	dateFormat := "20060102"
	now := time.Now()
	today := now.Format(dateFormat)

	if task.Date == "" {
		task.Date = today
	}

	t, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("invalid date format")
	}

	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		return err
	}

	if afterNow(now, t) {
		if len(task.Repeat) == 0 {
			task.Date = now.Format(dateFormat)
		} else {
			task.Date = next
		}
	}
	return nil
}
