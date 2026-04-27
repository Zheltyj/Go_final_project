package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"Go_final_project/pkg/db"
)

func putTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		writeJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(task.Title) == "" {
		writeJSONError(w, "no title", http.StatusBadRequest)
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSONError(w, "checkdate error"+err.Error(), http.StatusBadRequest)
		return
	}

	err := db.UpdateTask(db.DB, &task)
	if err != nil {
		writeJSONError(w, "task update error"+err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, map[string]any{}, http.StatusOK)
}
