package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"todo-web-backend/api"
	"todo-web-backend/app"
	"todo-web-backend/infra"
)

func main() {
	dbPath := envOrDefault("TODO_DB_PATH", "todos.db")
	addr := envOrDefault("TODO_BACKEND_ADDR", "127.0.0.1:8080")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	store, err := infra.NewSQLiteTodoStore(db)
	if err != nil {
		log.Fatal(err)
	}

	deps := app.BackendDeps{
		Repository:  store,
		IDGenerator: infra.TimeIDGenerator{},
	}
	handlers := api.NewHandlers(deps)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos", handlers.HandleListTodos)
	mux.HandleFunc("POST /todos", handlers.HandleCreateTodo)
	mux.HandleFunc("POST /todos/complete", handlers.HandleCompleteTodo)

	log.Printf("todo-web backend listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
