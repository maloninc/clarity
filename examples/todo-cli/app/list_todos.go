package app

import (
	"todo-cli/domain"
	"todo-cli/infra"
)

// ListTodos lists all todos from the local JSON-backed todo list.
func ListTodos(path string) (domain.TodoList, error) {
	return infra.LoadTodos(path)
}
