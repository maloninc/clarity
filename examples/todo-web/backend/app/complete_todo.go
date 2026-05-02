package app

import "todo-web-backend/domain"

type CompleteTodoUseCase struct {
	deps BackendDeps
}

func NewCompleteTodoUseCase(deps BackendDeps) *CompleteTodoUseCase {
	return &CompleteTodoUseCase{deps: deps}
}

func (uc *CompleteTodoUseCase) Execute(request domain.CompleteTodoRequest) (domain.Todo, error) {
	if request.TodoID == "" {
		return domain.Todo{}, domain.ErrInvalidTodoID
	}

	exists, err := uc.deps.Repository.ExistsTodoByID(request.TodoID)
	if err != nil {
		return domain.Todo{}, err
	}
	if !exists {
		return domain.Todo{}, domain.ErrTodoNotFound
	}

	current, err := uc.deps.Repository.FindTodoByID(request.TodoID)
	if err != nil {
		return domain.Todo{}, err
	}
	if current.Status == domain.TodoStatusCompleted {
		return domain.Todo{}, domain.ErrTodoAlreadyCompleted
	}

	current.Status = domain.TodoStatusCompleted
	return uc.deps.Repository.UpdateTodo(current)
}
