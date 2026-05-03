import type { TodoError } from "../domain/todoErrors.js";
import type { Todo } from "../domain/todoTypes.js";
import type { TodoApiClient } from "../infra/todoApiClient.js";
import type { UiState } from "../ui/useTodoUiState.js";
import type { Result } from "../shared/result.js";

export type LoadTodoListDeps = {
  api: TodoApiClient;
  uiState: UiState;
};

export async function loadTodoList(
  deps: LoadTodoListDeps,
): Promise<Result<Todo[], TodoError>> {
  const result = await deps.api.listTodos();
  if (!result.ok) {
    return result;
  }

  deps.uiState.replaceAllTodos(result.value);

  return result;
}
