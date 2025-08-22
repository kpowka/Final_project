package db

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

type DBStore struct {
	Conn *sql.DB
}

const DBFile = "scheduler.db"

func Init() (*DBStore, error) {
	_, err := os.Stat(DBFile)
	install := false
	if err != nil {
		install = true
	}

	dbConn, err := sql.Open("sqlite", DBFile)
	if err != nil {
		return nil, fmt.Errorf("ошибка при открытии БД: %w", err)
	}

	store := &DBStore{Conn: dbConn}

	if install {
		createTable := `
			CREATE TABLE scheduler (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				date CHAR(8) NOT NULL,
				title VARCHAR NOT NULL,
				comment TEXT,
				repeat VARCHAR
			);
			CREATE INDEX idx_date ON scheduler(date);
		`
		if _, err := dbConn.Exec(createTable); err != nil {
			return nil, fmt.Errorf("ошибка при создании таблицы: %w", err)
		}
	}

	return store, nil
}

func (db *DBStore) Close() error {
	return db.Conn.Close()
}

func (db *DBStore) AddTask(task *Task) (int64, error) {
	if db.Conn == nil {
		return 0, fmt.Errorf("база данных не инициализирована")
	}

	res, err := db.Conn.Exec(
		"INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)",
		task.Date, task.Title, task.Comment, task.Repeat,
	)
	if err != nil {
		return 0, fmt.Errorf("ошибка при добавлении задачи: %w", err)
	}

	return res.LastInsertId()
}

func (db *DBStore) Tasks(limit int, search string) ([]*Task, error) {
	if db.Conn == nil {
		return nil, fmt.Errorf("база данных не инициализирована")
	}

	var rows *sql.Rows
	var err error

	if search != "" {
		// Пытаемся распарсить дату в формате 02.01.2006
		if len(search) == 10 && strings.Count(search, ".") == 2 {
			if date, errParse := parseDate(search); errParse == nil {
				rows, err = db.Conn.Query(
					`SELECT id, date, title, comment, repeat
                     FROM scheduler
                     WHERE date = ?
                     ORDER BY date
                     LIMIT ?`,
					date, limit,
				)
				if err != nil {
					return nil, err
				}
			}
		}

		// Если это не дата — ищем по подстроке в title или comment
		if rows == nil {
			like := "%" + search + "%"
			rows, err = db.Conn.Query(
				`SELECT id, date, title, comment, repeat
                 FROM scheduler
                 WHERE title LIKE ? OR comment LIKE ?
                 ORDER BY date
                 LIMIT ?`,
				like, like, limit,
			)
			if err != nil {
				return nil, err
			}
		}
	} else {
		// Без параметра search — просто все задачи
		rows, err = db.Conn.Query(
			`SELECT id, date, title, comment, repeat
             FROM scheduler
             ORDER BY date
             LIMIT ?`,
			limit,
		)
		if err != nil {
			return nil, err
		}
	}

	defer rows.Close()

	tasks := []*Task{}
	for rows.Next() {
		var id int64
		var t Task
		if err := rows.Scan(&id, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			return nil, err
		}
		t.ID = strconv.FormatInt(id, 10)
		tasks = append(tasks, &t)
	}

	if tasks == nil {
		tasks = []*Task{}
	}

	return tasks, nil
}

func parseDate(s string) (string, error) {
	t, err := time.Parse("02.01.2006", s)
	if err != nil {
		return "", err
	}
	return t.Format("20060102"), nil
}
