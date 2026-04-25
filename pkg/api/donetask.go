package api

import (
	"net/http"
	"time"

	"Go_final_project/pkg/db"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, "method not allowed")
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "no ID")
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSONError(w, "get task error"+err.Error())
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			writeJSONError(w, "delete task error"+err.Error())
			return
		}
		writeJSON(w, map[string]any{})
		return
	}

	now := time.Now()
	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeJSONError(w, "nextdate error"+err.Error())
		return
	}

	err = db.UpdateDate(next, id)
	if err != nil {
		writeJSONError(w, "update date error"+err.Error())
		return
	}

	writeJSON(w, map[string]any{})
}
