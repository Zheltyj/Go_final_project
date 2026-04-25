package api

import (
	"net/http"

	"Go_final_project/pkg/db"
)

const maxLimit = 50

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, "method not allowed")
		return
	}

	tasks, err := db.Tasks(maxLimit)
	if err != nil {
		writeJSONError(w, "get tasks error"+err.Error())
		return
	}

	if tasks == nil {
		tasks = make([]*db.Task, 0)
	}

	writeJSON(w, TasksResp{
		Tasks: tasks,
	})
}
