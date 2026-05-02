package domain

import "errors"

var (
	ErrMissingPath            = errors.New("missing path")
	ErrMissingCommand         = errors.New("missing command")
	ErrMissingCommandArgument = errors.New("missing command argument")
	ErrUnsupportedCommand     = errors.New("unsupported command")
	ErrInvalidTodoTitle       = errors.New("invalid todo title")
	ErrInvalidTodoID          = errors.New("invalid todo id")
	ErrTodoFileInvalid        = errors.New("todo file invalid")
	ErrTodoNotFound           = errors.New("todo not found")
	ErrTodoAlreadyCompleted   = errors.New("todo already completed")
)
