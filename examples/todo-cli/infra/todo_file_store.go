package infra

import (
	"encoding/json"
	"errors"
	"os"

	"todo-cli/domain"
)

// LoadTodos loads all todos from a JSON file on disk.
func LoadTodos(path string) (domain.TodoList, error) {
	if path == "" {
		return domain.TodoList{}, domain.ErrMissingPath
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return domain.TodoList{Items: []domain.Todo{}}, nil
		}
		return domain.TodoList{}, err
	}

	var todos domain.TodoList
	if err := json.Unmarshal(raw, &todos); err != nil {
		return domain.TodoList{}, domain.ErrTodoFileInvalid
	}

	if todos.Items == nil {
		todos.Items = []domain.Todo{}
	}

	return todos, nil
}

// SaveTodos persists all todos into a JSON file on disk.
func SaveTodos(path string, todos domain.TodoList) error {
	raw, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, raw, 0o644)
}
