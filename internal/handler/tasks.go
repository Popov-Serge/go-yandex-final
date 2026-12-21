package handler

import (
	"net/http"

	"github.com/Popov-Serge/go-yandex-final/internal/repository"
)

type tasksResponse struct {
	Tasks []*repository.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.FormValue("search")
	tasks, err := repository.Tasks(50, search)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if tasks == nil {
		tasks = make([]*repository.Task, 0)
	}
	writeJSON(w, http.StatusOK, tasksResponse{Tasks: tasks})
}
