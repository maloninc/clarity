import type { TodoError } from "../domain/todoErrors.js";
import type { Todo, TodoId } from "../domain/todoTypes.js";
import type { TodoApiClient } from "../infra/todoApiClient.js";
import { err, type Result } from "../shared/result.js";
import type { UiState } from "../ui/useTodoUiState.js";

export type ToggleTodoDeps = {
  api: TodoApiClient;
  uiState: UiState;
};

export async function toggleTodo(
  todoId: TodoId,
  deps: ToggleTodoDeps,
): Promise<Result<Todo, TodoError>> {
  if (todoId === "") {
    return err({ type: "InvalidTodoId" });
  }

  const result = await deps.api.completeTodo(todoId);
  if (!result.ok) {
    return result;
  }

  deps.uiState.replaceTodo(result.value);

  return result;
}
