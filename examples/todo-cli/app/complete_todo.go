package app

import (
	"strings"

	"todo-cli/domain"
	"todo-cli/infra"
)

// CompleteTodo marks one todo as completed in the local JSON-backed todo list.
func CompleteTodo(path string, todoID string) (domain.Todo, error) {
	if strings.TrimSpace(todoID) == "" {
		return domain.Todo{}, domain.ErrInvalidTodoID
	}

	todos, err := infra.LoadTodos(path)
	if err != nil {
		return domain.Todo{}, err
	}

	for idx, todo := range todos.Items {
		if string(todo.ID) != todoID {
			continue
		}
		if todo.Status == domain.TodoStatusCompleted {
			return domain.Todo{}, domain.ErrTodoAlreadyCompleted
		}

		todo.Status = domain.TodoStatusCompleted
		todos.Items[idx] = todo
		if err := infra.SaveTodos(path, todos); err != nil {
			return domain.Todo{}, err
		}

		return todo, nil
	}

	return domain.Todo{}, domain.ErrTodoNotFound
}
