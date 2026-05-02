package app

import "todo-web-backend/domain"

type ListTodosUseCase struct {
	deps BackendDeps
}

func NewListTodosUseCase(deps BackendDeps) *ListTodosUseCase {
	return &ListTodosUseCase{deps: deps}
}

func (uc *ListTodosUseCase) Execute() ([]domain.Todo, error) {
	return uc.deps.Repository.ListOpenTodos()
}
