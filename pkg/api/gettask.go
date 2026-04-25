package api

import (
	"net/http"

	"Go_final_project/pkg/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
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

	writeJSON(w, task)
}
