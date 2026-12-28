package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type Task struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

var db *sql.DB

func main() {
	host := getEnv("DB_HOST", "mysql")
	port := getEnv("DB_PORT", "3306")
	user := getEnv("DB_USER", "taskuser")
	password := os.Getenv("DB_PASSWORD")
	database := getEnv("DB_NAME", "task_manager")

	if password == "" {
		log.Fatal("DB_PASSWORD environment variable is required")
	}

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local&timeout=5s",
		user, password, host, port, database,
	)

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	for i := 0; i < 30; i++ {
		if err = db.Ping(); err == nil {
			break
		}
		log.Println("Waiting for MySQL:", err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("Could not connect to MySQL:", err)
	}

	log.Println("MySQL connected successfully")

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/healthz", healthHandler)
	http.HandleFunc("/tasks", tasksHandler)
	http.HandleFunc("/tasks/", taskHandler)

	log.Println("Server running on :8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" || r.Method != http.MethodGet {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	w.Write([]byte("Docker Task Manager API Running!"))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := db.Ping(); err != nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}

	w.Write([]byte("OK"))
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query(
			"SELECT id, title, status FROM tasks ORDER BY id",
		)
		if err != nil {
			http.Error(w, "Database query failed", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		tasks := []Task{}

		for rows.Next() {
			var task Task
			if err := rows.Scan(&task.ID, &task.Title, &task.Status); err != nil {
				http.Error(w, "Failed to read task", http.StatusInternalServerError)
				return
			}
			tasks = append(tasks, task)
		}

		if err := rows.Err(); err != nil {
			http.Error(w, "Failed to read tasks", http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusOK, tasks)

	case http.MethodPost:
		var task Task
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if task.Title == "" {
			http.Error(w, "Title is required", http.StatusBadRequest)
			return
		}

		if task.Status == "" {
			task.Status = "待完成"
		}

		result, err := db.Exec(
			"INSERT INTO tasks (title, status) VALUES (?, ?)",
			task.Title, task.Status,
		)
		if err != nil {
			http.Error(w, "Failed to create task", http.StatusInternalServerError)
			return
		}

		id, err := result.LastInsertId()
		if err != nil {
			http.Error(w, "Failed to get task ID", http.StatusInternalServerError)
			return
		}

		task.ID = int(id)
		writeJSON(w, http.StatusCreated, task)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Path[len("/tasks/"):])
	if err != nil || id <= 0 {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		var updated Task
		if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if updated.Title == "" {
			http.Error(w, "Title is required", http.StatusBadRequest)
			return
		}

		result, err := db.Exec(
			"UPDATE tasks SET title = ?, status = CASE WHEN ? = '' THEN status ELSE ? END WHERE id = ?",
			updated.Title, updated.Status, updated.Status, id,
		)
		if err != nil {
			http.Error(w, "Failed to update task", http.StatusInternalServerError)
			return
		}

		count, err := result.RowsAffected()
		if err != nil {
			http.Error(w, "Failed to check update result", http.StatusInternalServerError)
			return
		}
		if count == 0 {
			var exists int
			err := db.QueryRow("SELECT id FROM tasks WHERE id = ?", id).Scan(&exists)
			if err == sql.ErrNoRows {
				http.Error(w, "Task not found", http.StatusNotFound)
				return
			}
			if err != nil {
				http.Error(w, "Database error", http.StatusInternalServerError)
				return
			}
		}

		var task Task
		err = db.QueryRow(
			"SELECT id, title, status FROM tasks WHERE id = ?", id,
		).Scan(&task.ID, &task.Title, &task.Status)
		if err != nil {
			http.Error(w, "Failed to read task", http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusOK, task)

	case http.MethodDelete:
		result, err := db.Exec("DELETE FROM tasks WHERE id = ?", id)
		if err != nil {
			http.Error(w, "Failed to delete task", http.StatusInternalServerError)
			return
		}

		count, err := result.RowsAffected()
		if err != nil {
			http.Error(w, "Failed to check delete result", http.StatusInternalServerError)
			return
		}
		if count == 0 {
			http.Error(w, "Task not found", http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
