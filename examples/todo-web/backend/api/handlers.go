package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"todo-web-backend/app"
	"todo-web-backend/domain"
)

type Handlers struct {
	createTodo   *app.CreateTodoUseCase
	listTodos    *app.ListTodosUseCase
	completeTodo *app.CompleteTodoUseCase
}

func NewHandlers(deps app.BackendDeps) *Handlers {
	return &Handlers{
		createTodo:   app.NewCreateTodoUseCase(deps),
		listTodos:    app.NewListTodosUseCase(deps),
		completeTodo: app.NewCompleteTodoUseCase(deps),
	}
}

func (h *Handlers) HandleCreateTodo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request domain.CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, domain.ErrInvalidRequestBody)
		return
	}

	todo, err := h.createTodo.Execute(request)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, todo)
}

func (h *Handlers) HandleListTodos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	todos, err := h.listTodos.Execute()
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, todos)
}

func (h *Handlers) HandleCompleteTodo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request domain.CompleteTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, domain.ErrInvalidRequestBody)
		return
	}

	todo, err := h.completeTodo.Execute(request)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, todo)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidRequestBody),
		errors.Is(err, domain.ErrInvalidTodoTitle),
		errors.Is(err, domain.ErrInvalidTodoID):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, domain.ErrTodoNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, domain.ErrTodoAlreadyCompleted):
		http.Error(w, err.Error(), http.StatusConflict)
	default:
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
}
