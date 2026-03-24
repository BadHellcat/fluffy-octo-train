package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Peras/go_final_project/pkg/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeErrorJSON(w, http.StatusBadRequest, "Не указан идентификатор")
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeErrorJSON(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, task)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeErrorJSON(w, http.StatusBadRequest, "ошибка десериализации JSON")
		return
	}

	if task.ID == "" {
		writeErrorJSON(w, http.StatusBadRequest, "Не указан идентификатор")
		return
	}

	if task.Title == "" {
		writeErrorJSON(w, http.StatusBadRequest, "Не указан заголовок задачи")
		return
	}

	now := time.Now()

	if task.Date == "" {
		task.Date = now.Format(DateFormat)
	}

	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		writeErrorJSON(w, http.StatusBadRequest, fmt.Sprintf("некорректная дата: %s", task.Date))
		return
	}

	if task.Repeat != "" {
		_, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeErrorJSON(w, http.StatusBadRequest, fmt.Sprintf("некорректное правило повторения: %s", err.Error()))
			return
		}
	}

	if t.Before(now.Truncate(24 * time.Hour)) {
		if task.Repeat == "" {
			task.Date = now.Format(DateFormat)
		} else {
			next, _ := NextDate(now, task.Date, task.Repeat)
			task.Date = next
		}
	}

	if err := db.UpdateTask(&task); err != nil {
		writeErrorJSON(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, map[string]string{})
}
