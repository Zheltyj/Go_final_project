package api

import (
	"net/http"

	"Go_final_project/pkg/db"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJSONError(w, "method not allowed")
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "no ID")
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeJSONError(w, "task delete error")
		return
	}

	writeJSON(w, map[string]any{})
}
