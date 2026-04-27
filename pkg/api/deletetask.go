package api

import (
	"net/http"

	"Go_final_project/pkg/db"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJSONError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "no ID", http.StatusBadRequest)
		return
	}

	err := db.DeleteTask(db.DB, id)
	if err != nil {
		writeJSONError(w, "delete task error"+err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, map[string]any{}, http.StatusOK)
}
