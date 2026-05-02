package app

import (
	"fmt"
	"strings"

	"todo-cli/domain"
)

// RenderTodo renders a single todo as CLI-friendly text.
func RenderTodo(todo domain.Todo) string {
	return fmt.Sprintf("- [%s] %s (%s)", todo.Status, todo.Title, todo.ID)
}

// RenderTodoList renders a todo list as CLI-friendly multiline text.
func RenderTodoList(todos domain.TodoList) string {
	if len(todos.Items) == 0 {
		return "No todos"
	}

	lines := make([]string, 0, len(todos.Items))
	for _, todo := range todos.Items {
		lines = append(lines, RenderTodo(todo))
	}

	return strings.Join(lines, "\n")
}

// RenderHelp renders CLI usage instructions.
func RenderHelp() string {
	return "Usage:\n  todo-cli help\n  todo-cli list\n  todo-cli add <title>\n  todo-cli complete <todo-id>"
}
