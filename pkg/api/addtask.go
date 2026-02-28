package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-final-project/pkg/db"
	"go-final-project/pkg/nextdate"
)

// Удаляет задачу.
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}
	if err := db.DeleteTask(id); err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			writeJSON(w, map[string]string{"error": "Задача не найдена"}, http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{}, http.StatusOK)
}

// Возвращает задачу по id.
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, map[string]string{
		"id":      strconv.FormatInt(task.ID, 10),
		"date":    task.Date,
		"title":   task.Title,
		"comment": task.Comment,
		"repeat":  task.Repeat,
	}, http.StatusOK)
}

// Обновляет задачу.
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID      interface{} `json:"id"`
		Date    string      `json:"date"`
		Title   string      `json:"title"`
		Comment string      `json:"comment"`
		Repeat  string      `json:"repeat"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	id, err := parseTaskID(req.ID)
	if err != nil || id < 1 {
		writeJSON(w, map[string]string{"error": "Задача не найдена"}, http.StatusBadRequest)
		return
	}
	task := db.Task{ID: id, Date: req.Date, Title: req.Title, Comment: req.Comment, Repeat: req.Repeat}
	task.Title = strings.TrimSpace(task.Title)
	if task.Title == "" {
		writeJSON(w, map[string]string{"error": "Не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}
	task.Comment = strings.TrimSpace(task.Comment)
	task.Repeat = strings.TrimSpace(task.Repeat)
	if err := checkDate(&task); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	if err := db.UpdateTask(&task); err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			writeJSON(w, map[string]string{"error": "Задача не найдена"}, http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{}, http.StatusOK)
}

// Добавляет задачу.
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	task.Title = strings.TrimSpace(task.Title)
	if task.Title == "" {
		writeJSON(w, map[string]string{"error": "Не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}

	task.Comment = strings.TrimSpace(task.Comment)
	task.Repeat = strings.TrimSpace(task.Repeat)

	if err := checkDate(&task); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	writeJSON(w, map[string]string{"id": strconv.FormatInt(id, 10)}, http.StatusOK)
}

// Извлекает int64 из id.
func parseTaskID(id interface{}) (int64, error) {
	switch v := id.(type) {
	case string:
		return strconv.ParseInt(v, 10, 64)
	case float64:
		if v != float64(int64(v)) {
			return 0, strconv.ErrSyntax
		}
		return int64(v), nil
	default:
		return 0, strconv.ErrSyntax
	}
}

// Пишет JSON в ответ.
func writeJSON(w http.ResponseWriter, data any, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// Проверяет и при необходимости подставляет дату.
func checkDate(task *db.Task) error {
	now := time.Now()
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if strings.TrimSpace(task.Date) == "" {
		task.Date = now.Format(DateLayout)
	}

	t, err := time.Parse(DateLayout, task.Date)
	if err != nil {
		return err
	}
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())

	if task.Repeat != "" {
		next, err := nextdate.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
		if nextdate.AfterNow(now, t) {
			task.Date = next
		}
		return nil
	}

	if nextdate.AfterNow(now, t) {
		task.Date = now.Format(DateLayout)
	}
	return nil
}
