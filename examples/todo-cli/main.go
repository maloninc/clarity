package main

import (
	"errors"
	"fmt"
	"os"

	"todo-cli/app"
	"todo-cli/domain"
)

func main() {
	if err := run(os.Args); err != nil {
		fmt.Fprintln(os.Stderr, renderError(err))
		os.Exit(1)
	}
}

func run(args []string) error {
	if !app.HasAtLeast(args, 2) {
		fmt.Fprintln(os.Stdout, app.RenderHelp())
		return nil
	}

	command := app.Command(args)
	arg1 := app.OptionalArg(args, 2)
	output, err := app.RunCommand(app.DefaultPath(), command, arg1)
	if err != nil {
		return err
	}

	fmt.Fprintln(os.Stdout, output)
	return nil
}

func renderError(err error) string {
	switch {
	case errors.Is(err, domain.ErrMissingPath):
		return "missing todo file path"
	case errors.Is(err, domain.ErrMissingCommand):
		return "missing command"
	case errors.Is(err, domain.ErrMissingCommandArgument):
		return "missing command argument"
	case errors.Is(err, domain.ErrUnsupportedCommand):
		return "unsupported command"
	case errors.Is(err, domain.ErrInvalidTodoTitle):
		return "invalid todo title"
	case errors.Is(err, domain.ErrInvalidTodoID):
		return "invalid todo id"
	case errors.Is(err, domain.ErrTodoFileInvalid):
		return "todo file contains invalid JSON"
	case errors.Is(err, domain.ErrTodoNotFound):
		return "todo not found"
	case errors.Is(err, domain.ErrTodoAlreadyCompleted):
		return "todo already completed"
	default:
		return err.Error()
	}
}
