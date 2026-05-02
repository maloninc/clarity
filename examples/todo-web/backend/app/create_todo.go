package app

import "todo-web-backend/domain"

type CreateTodoUseCase struct {
	deps BackendDeps
}

func NewCreateTodoUseCase(deps BackendDeps) *CreateTodoUseCase {
	return &CreateTodoUseCase{deps: deps}
}

func (uc *CreateTodoUseCase) Execute(request domain.CreateTodoRequest) (domain.Todo, error) {
	if request.Title == "" {
		return domain.Todo{}, domain.ErrInvalidTodoTitle
	}

	todo := domain.Todo{
		ID:     uc.deps.IDGenerator.Generate(),
		Title:  request.Title,
		Status: domain.TodoStatusOpen,
	}

	return uc.deps.Repository.InsertTodo(todo)
}
