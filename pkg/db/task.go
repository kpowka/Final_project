package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
)

func (db *DBStore) GetTasks() ([]map[string]string, error) {
	rows, err := db.Conn.Query(`
    SELECT id, date, title, comment, repeat
    FROM scheduler
    ORDER BY date ASC, id ASC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []map[string]string
	for rows.Next() {
		var id int64
		var date, title, comment, repeat string
		if err := rows.Scan(&id, &date, &title, &comment, &repeat); err != nil {
			return nil, err
		}
		task := map[string]string{
			"id":      fmt.Sprintf("%d", id),
			"date":    date,
			"title":   title,
			"comment": comment,
			"repeat":  repeat,
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

func (db *DBStore) GetTask(id string) (*Task, error) {
	var t Task
	var idNum int64
	err := db.Conn.QueryRow(`
        SELECT id, date, title, comment, repeat
        FROM scheduler
        WHERE id = ?`, id).
		Scan(&idNum, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("Задача не найдена")
		}
		return nil, err
	}
	t.ID = strconv.FormatInt(idNum, 10)
	return &t, nil
}

func (db *DBStore) UpdateTask(task *Task) error {
	query := `UPDATE scheduler
              SET date = ?, title = ?, comment = ?, repeat = ?
              WHERE id = ?`
	res, err := db.Conn.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("Задача не найдена")
	}
	return nil
}

func (db *DBStore) DeleteTask(id string) error {
	res, err := db.Conn.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("Задача не найдена")
	}
	return nil
}

func (db *DBStore) UpdateDate(next string, id string) error {
	res, err := db.Conn.Exec(`UPDATE scheduler SET date = ? WHERE id = ?`, next, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("Задача не найдена")
	}
	return nil
}
