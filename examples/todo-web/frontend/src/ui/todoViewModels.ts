import type { Todo, TodoId } from "../domain/todoTypes.js";

export type TodoItemViewModel = {
  id: TodoId;
  title: string;
  completed: boolean;
};

export type TodoListViewModel = {
  items: TodoItemViewModel[];
};

export type CreateTodoForm = {
  title: string;
};

export function toTodoItemViewModel(todo: Todo): TodoItemViewModel {
  return {
    id: todo.id,
    title: todo.title,
    completed: todo.completed,
  };
}
