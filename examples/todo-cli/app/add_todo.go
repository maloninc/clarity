package app

import (
	"strings"

	"todo-cli/domain"
	"todo-cli/infra"
)

// AddTodo adds a new open todo into the local JSON-backed todo list.
func AddTodo(path string, title string) (domain.Todo, error) {
	if strings.TrimSpace(title) == "" {
		return domain.Todo{}, domain.ErrInvalidTodoTitle
	}

	todos, err := infra.LoadTodos(path)
	if err != nil {
		return domain.Todo{}, err
	}

	todo := domain.Todo{
		ID:     newTodoID(),
		Title:  domain.TodoTitle(title),
		Status: domain.TodoStatusOpen,
	}

	todos.Items = append(todos.Items, todo)
	if err := infra.SaveTodos(path, todos); err != nil {
		return domain.Todo{}, err
	}

	return todo, nil
}
