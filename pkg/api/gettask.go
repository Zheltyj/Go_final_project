package api

import (
	"net/http"

	"Go_final_project/pkg/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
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

	writeJSON(w, task, http.StatusOK)
}
