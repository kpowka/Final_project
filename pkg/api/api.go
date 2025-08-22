package api

import (
	"FINAL/pkg/db"
	"FINAL/pkg/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

var Database *db.DBStore

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func checkDate(task *db.Task) error {
	now := time.Now()
	today := now.Format("20060102")

	if task.Date == "" || task.Date == "today" {
		task.Date = today
	} else {

		if _, err := time.Parse("20060102", task.Date); err != nil {
			return fmt.Errorf("дата должна быть в формате 20060102")
		}

		if task.Date < today {
			task.Date = today
		}
	}

	if task.Repeat != "" {
		if _, err := utils.NextDate(now, task.Date, task.Repeat); err != nil {
			return fmt.Errorf("неверное правило повторения")
		}
	}

	return nil
}

func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]string{"error": "Ошибка декодирования JSON"})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	if task.Title == "" {
		writeJSON(w, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}

	id, err := Database.AddTask(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": fmt.Sprintf("Ошибка добавления задачи: %v", err)})
		return
	}

	writeJSON(w, map[string]string{"id": fmt.Sprintf("%d", id)})
}

func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	dateStr := r.URL.Query().Get("date")
	repeatStr := r.URL.Query().Get("repeat")
	nowStr := r.URL.Query().Get("now")

	var now time.Time
	var err error
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse("20060102", nowStr)
		if err != nil {
			http.Error(w, "неверный параметр now", http.StatusBadRequest)
			return
		}
	}

	next, err := utils.NextDate(now, dateStr, repeatStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Write([]byte(next))
}

func Init() {
	http.HandleFunc("/api/tasks", tasksHandler)
	http.HandleFunc("/api/task", TaskHandler)
	http.HandleFunc("/api/task/done", TaskDoneHandler)
	http.HandleFunc("/api/nextdate", NextDateHandler)

}
