package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"go-final-project/pkg/db"
	"go-final-project/pkg/nextdate"
)

// Отмечает задачу выполненной.
func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			writeJSON(w, map[string]string{"error": "Задача не найдена"}, http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	repeat := strings.TrimSpace(task.Repeat)
	if repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			if errors.Is(err, db.ErrTaskNotFound) {
				writeJSON(w, map[string]string{"error": "Задача не найдена"}, http.StatusBadRequest)
				return
			}
			writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{}, http.StatusOK)
		return
	}

	now := time.Now()
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	nextDate, err := nextdate.NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	if err := db.UpdateDate(nextDate, id); err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			writeJSON(w, map[string]string{"error": "Задача не найдена"}, http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]any{}, http.StatusOK)
}
