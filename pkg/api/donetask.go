package api

import (
	"net/http"
	"time"

	"github.com/Peras/go_final_project/pkg/db"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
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

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeErrorJSON(w, http.StatusInternalServerError, err.Error())
			return
		}
	} else {
		now := time.Now()
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeErrorJSON(w, http.StatusInternalServerError, err.Error())
			return
		}
		if err := db.UpdateDate(id, next); err != nil {
			writeErrorJSON(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	writeJSON(w, map[string]string{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeErrorJSON(w, http.StatusBadRequest, "Не указан идентификатор")
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeErrorJSON(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, map[string]string{})
}
