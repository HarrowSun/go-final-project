package db

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"
)

var ErrTaskNotFound = errors.New("задача не найдена")

// Параметры задачи.
type Task struct {
	ID      int64  `db:"id" json:"id,omitempty"`
	Date    string `db:"date" json:"date"`
	Title   string `db:"title" json:"title"`
	Comment string `db:"comment" json:"comment"`
	Repeat  string `db:"repeat" json:"repeat"`
}

// Возвращает задачу по id.
func GetTask(id string) (*Task, error) {
	idNum, err := strconv.ParseInt(id, 10, 64)
	if err != nil || idNum < 1 {
		return nil, ErrTaskNotFound
	}
	t := new(Task)
	err = db.QueryRow(
		`SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`,
		idNum,
	).Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	return t, nil
}

// Обновляет задачу.
func UpdateTask(task *Task) error {
	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrTaskNotFound
	}
	return nil
}

// Обновляет дату задачи.
func UpdateDate(next string, id string) error {
	idNum, err := strconv.ParseInt(id, 10, 64)
	if err != nil || idNum < 1 {
		return ErrTaskNotFound
	}
	res, err := db.Exec(`UPDATE scheduler SET date = ? WHERE id = ?`, next, idNum)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrTaskNotFound
	}
	return nil
}

// Удаляет задачу.
func DeleteTask(id string) error {
	idNum, err := strconv.ParseInt(id, 10, 64)
	if err != nil || idNum < 1 {
		return ErrTaskNotFound
	}
	res, err := db.Exec(`DELETE FROM scheduler WHERE id = ?`, idNum)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrTaskNotFound
	}
	return nil
}

// Добавляет задачу, возвращает id.
func AddTask(task *Task) (int64, error) {
	res, err := db.Exec(
		`INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`,
		task.Date, task.Title, task.Comment, task.Repeat,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

const defaultTasksLimit = 50

// Возвращает список задач по дате.
func Tasks(limit int) ([]*Task, error) {
	if limit <= 0 || limit > defaultTasksLimit {
		limit = defaultTasksLimit
	}
	rows, err := db.Query(
		`SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date ASC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks := make([]*Task, 0)
	for rows.Next() {
		t := new(Task)
		if err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

const searchDateLayout = "02.01.2006"

// Возвращает задачи с фильтром по дате или подстроке.
func TasksWithSearch(limit int, search string) ([]*Task, error) {
	if limit <= 0 || limit > defaultTasksLimit {
		limit = defaultTasksLimit
	}
	search = strings.TrimSpace(search)
	if search == "" {
		return Tasks(limit)
	}

	// Проверка на формат даты 02.01.2006
	if t, err := time.Parse(searchDateLayout, search); err == nil {
		dateStr := t.Format("20060102")
		rows, err := db.Query(
			`SELECT id, date, title, comment, repeat FROM scheduler WHERE date = ? ORDER BY date ASC LIMIT ?`,
			dateStr, limit,
		)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanTasks(rows)
	}

	// Поиск подстроки в title и comment
	pattern := "%" + escapeLike(search) + "%"
	rows, err := db.Query(
		`SELECT id, date, title, comment, repeat FROM scheduler WHERE title LIKE ? ESCAPE '\' OR comment LIKE ? ESCAPE '\' ORDER BY date ASC LIMIT ?`,
		pattern, pattern, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTasks(rows)
}

func escapeLike(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '%':
			b.WriteString(`\%`)
		case '_':
			b.WriteString(`\_`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func scanTasks(rows interface {
	Next() bool
	Scan(dest ...interface{}) error
	Err() error
	Close() error
}) ([]*Task, error) {
	tasks := make([]*Task, 0)
	for rows.Next() {
		t := new(Task)
		if err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}
