package api

import (
	"net/http"
	"strconv"

	"go-final-project/pkg/db"
)

// Элемент ответа списка задач.
type taskResp struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// Ответ со списком задач.
type TasksResp struct {
	Tasks []*taskResp `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	search := r.URL.Query().Get("search")
	var tasks []*db.Task
	var err error
	if search != "" {
		tasks, err = db.TasksWithSearch(50, search)
	} else {
		tasks, err = db.Tasks(50)
	}
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}
	if tasks == nil {
		tasks = []*db.Task{}
	}

	out := make([]*taskResp, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, &taskResp{
			ID:      strconv.FormatInt(t.ID, 10),
			Date:    t.Date,
			Title:   t.Title,
			Comment: t.Comment,
			Repeat:  t.Repeat,
		})
	}
	writeJSON(w, TasksResp{Tasks: out}, http.StatusOK)
}
