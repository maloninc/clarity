package domain

import "errors"

var (
	ErrInvalidRequestBody   = errors.New("invalid request body")
	ErrInvalidTodoTitle     = errors.New("invalid todo title")
	ErrInvalidTodoID        = errors.New("invalid todo id")
	ErrTodoNotFound         = errors.New("todo not found")
	ErrTodoAlreadyCompleted = errors.New("todo already completed")
)
