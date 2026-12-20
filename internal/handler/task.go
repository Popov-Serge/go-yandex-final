package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/Popov-Serge/go-yandex-final/internal/repository"
)

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	}
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeError(w, "Не указан идентификатор")
		return
	}

	task, err := repository.GetTask(id)
	if err != nil {
		writeError(w, "Задача не найдена")
		return
	}

	writeJSON(w, task)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, err.Error())
		return
	}

	var task repository.Task
	if err := json.Unmarshal(body, &task); err != nil {
		writeError(w, err.Error())
		return
	}

	if task.ID == "" {
		writeError(w, "Не указан идентификатор")
		return
	}

	if task.Title == "" {
		writeError(w, "Не указан заголовок задачи")
		return
	}

	if _, err := repository.GetTask(task.ID); err != nil {
		writeError(w, "Задача не найдена")
		return
	}

	if err := checkDate(&task); err != nil {
		writeError(w, err.Error())
		return
	}

	if err := repository.UpdateTask(&task); err != nil {
		writeError(w, err.Error())
		return
	}

	writeJSON(w, struct{}{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeError(w, "Не указан идентификатор")
		return
	}

	if err := repository.DeleteTask(id); err != nil {
		writeError(w, err.Error())
		return
	}

	writeJSON(w, struct{}{})
}

func doneHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeError(w, "Не указан идентификатор")
		return
	}

	task, err := repository.GetTask(id)
	if err != nil {
		writeError(w, "Задача не найдена")
		return
	}

	if task.Repeat == "" {
		if err := repository.DeleteTask(id); err != nil {
			writeError(w, err.Error())
			return
		}
		writeJSON(w, struct{}{})
		return
	}

	now := time.Now()
	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeError(w, err.Error())
		return
	}

	if err := repository.UpdateDate(next, id); err != nil {
		writeError(w, err.Error())
		return
	}

	writeJSON(w, struct{}{})
}
