package api

import (
	"net/http"
	"time"

	"Go_final_project/pkg/db"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "no ID", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(db.DB, id)
	if err != nil {
		writeJSONError(w, "get task error"+err.Error(), http.StatusBadRequest)
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(db.DB, id)
		if err != nil {
			writeJSONError(w, "delete task error"+err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{}, http.StatusOK)
		return
	}

	now := time.Now()
	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeJSONError(w, "nextdate error"+err.Error(), http.StatusBadRequest)
		return
	}

	err = db.UpdateDate(db.DB, next, id)
	if err != nil {
		writeJSONError(w, "update date error"+err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, map[string]any{}, http.StatusOK)
}
