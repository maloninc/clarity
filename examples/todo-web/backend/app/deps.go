package app

import "todo-web-backend/domain"

type TodoRepository interface {
	InsertTodo(todo domain.Todo) (domain.Todo, error)
	ListOpenTodos() ([]domain.Todo, error)
	ExistsTodoByID(todoID domain.TodoID) (bool, error)
	FindTodoByID(todoID domain.TodoID) (domain.Todo, error)
	UpdateTodo(todo domain.Todo) (domain.Todo, error)
}

type IDGenerator interface {
	Generate() domain.TodoID
}

type BackendDeps struct {
	Repository  TodoRepository
	IDGenerator IDGenerator
}
