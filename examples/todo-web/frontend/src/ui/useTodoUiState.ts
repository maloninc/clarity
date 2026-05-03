import { useState } from "react";
import type { Todo } from "../domain/todoTypes.js";
import type { TodoListViewModel } from "./todoViewModels.js";
import { toTodoItemViewModel } from "./todoViewModels.js";

export type UiState = {
  viewModel: TodoListViewModel;
  replaceAllTodos(todos: Todo[]): void;
  appendTodo(todo: Todo): void;
  replaceTodo(todo: Todo): void;
};

export function useTodoUiState(): UiState {
  const [todos, setTodos] = useState<Todo[]>([]);

  return {
    viewModel: {
      items: todos.map(toTodoItemViewModel),
    },
    replaceAllTodos(nextTodos) {
      setTodos(nextTodos);
    },
    appendTodo(todo) {
      setTodos((current) => [...current, todo]);
    },
    replaceTodo(nextTodo) {
      setTodos((current) =>
        current.map((todo) => (todo.id === nextTodo.id ? nextTodo : todo)),
      );
    },
  };
}
