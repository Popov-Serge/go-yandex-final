package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler ("date", title, comment, "repeat") VALUES (?, ?, ?, ?)`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func GetTask(id string) (*Task, error) {
	query := `SELECT id, "date", title, comment, "repeat" FROM scheduler WHERE id = ?`
	var task Task
	var dbID int64
	err := db.QueryRow(query, id).Scan(&dbID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	task.ID = fmt.Sprintf("%d", dbID)
	return &task, nil
}

func Tasks(limit int, search string) ([]*Task, error) {
	if search != "" {
		if t, err := time.Parse("02.01.2006", search); err == nil {
			return tasksByDate(t.Format("20060102"), limit)
		}
		pattern := "%" + search + "%"
		query := `SELECT id, "date", title, comment, "repeat" FROM scheduler
			WHERE title LIKE ? OR comment LIKE ? ORDER BY "date" LIMIT ?`
		rows, err := db.Query(query, pattern, pattern, limit)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanTasks(rows)
	}

	query := `SELECT id, "date", title, comment, "repeat" FROM scheduler ORDER BY "date" LIMIT ?`
	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTasks(rows)
}

func tasksByDate(date string, limit int) ([]*Task, error) {
	query := `SELECT id, "date", title, comment, "repeat" FROM scheduler WHERE "date" = ? ORDER BY "date" LIMIT ?`
	rows, err := db.Query(query, date, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTasks(rows)
}

func scanTasks(rows *sql.Rows) ([]*Task, error) {
	tasks := make([]*Task, 0)
	for rows.Next() {
		var task Task
		var id int64
		if err := rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}
		task.ID = fmt.Sprintf("%d", id)
		tasks = append(tasks, &task)
	}
	return tasks, rows.Err()
}

func UpdateTask(task *Task) error {
	query := `UPDATE scheduler SET "date" = ?, title = ?, comment = ?, "repeat" = ? WHERE id = ?`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

func UpdateDate(date, id string) error {
	query := `UPDATE scheduler SET "date" = ? WHERE id = ?`
	res, err := db.Exec(query, date, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

func DeleteTask(id string) error {
	res, err := db.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}
