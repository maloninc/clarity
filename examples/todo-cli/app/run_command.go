package app

import "todo-cli/domain"

// RunCommand dispatches one CLI command into the matching todo use case.
func RunCommand(path string, command string, arg1 string) (string, error) {
	if !IsSupported(command) {
		return "", domain.ErrUnsupportedCommand
	}

	if RequiresArgument(command) && arg1 == "" {
		return "", domain.ErrMissingCommandArgument
	}

	switch command {
	case "help":
		return RenderHelp(), nil
	case "add":
		todo, err := AddTodo(path, arg1)
		if err != nil {
			return "", err
		}
		return RenderTodo(todo), nil
	case "list":
		todos, err := ListTodos(path)
		if err != nil {
			return "", err
		}
		return RenderTodoList(todos), nil
	case "complete":
		todo, err := CompleteTodo(path, arg1)
		if err != nil {
			return "", err
		}
		return RenderTodo(todo), nil
	default:
		return "", domain.ErrUnsupportedCommand
	}
}
