package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"FINAL/pkg/db"
	"FINAL/pkg/utils"
)

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	tasks, err := Database.GetTasks()
	if err != nil {

		writeJSON(w, map[string][]map[string]string{"tasks": {}})
		return
	}

	if tasks == nil {
		tasks = []map[string]string{}
	}

	writeJSON(w, map[string][]map[string]string{
		"tasks": tasks,
	})
}

func TaskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		id := r.URL.Query().Get("id")
		if id == "" {
			writeJSON(w, map[string]string{"error": "Не указан идентификатор"})
			return
		}
		t, err := Database.GetTask(id)
		if err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, t)

	case http.MethodPost:
		AddTaskHandler(w, r)

	case http.MethodPut:
		var t db.Task
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeJSON(w, map[string]string{"error": "Ошибка декодирования JSON"})
			return
		}
		if err := checkDateUpdate(&t); err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		if t.Title == "" {
			writeJSON(w, map[string]string{"error": "Не указан заголовок задачи"})
			return
		}
		if err := Database.UpdateTask(&t); err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]string{})

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		if id == "" {
			writeJSON(w, map[string]string{"error": "Не указан идентификатор"})
			return
		}
		if err := Database.DeleteTask(id); err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{})

	default:
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
	}
}

func checkDateUpdate(task *db.Task) error {
	today := time.Now().Format("20060102")

	if task.Date == "" {
		task.Date = today
	} else {
		if _, err := time.Parse("20060102", task.Date); err != nil {
			return fmt.Errorf("дата должна быть в формате 20060102")
		}
		if task.Date < today {
			return fmt.Errorf("Дата не может быть меньше сегодняшней")
		}
	}

	if task.Repeat != "" {
		if _, err := utils.NextDate(time.Now(), task.Date, task.Repeat); err != nil {
			return fmt.Errorf("неверное правило повторения")
		}
	}

	return nil
}

func TaskDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	t, err := Database.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	if t.Repeat == "" {

		if err := Database.DeleteTask(id); err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{})
		return
	}

	next, err := utils.NextDate(time.Now(), t.Date, t.Repeat)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	if err := Database.UpdateDate(next, id); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{})
}
