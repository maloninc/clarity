import type { TodoError } from "../domain/todoErrors.js";
import type { Todo } from "../domain/todoTypes.js";
import type { TodoApiClient } from "../infra/todoApiClient.js";
import { err, type Result } from "../shared/result.js";
import type { UiState } from "../ui/useTodoUiState.js";
import type { CreateTodoForm } from "../ui/todoViewModels.js";

export type SubmitNewTodoDeps = {
  api: TodoApiClient;
  uiState: UiState;
};

export async function submitNewTodo(
  form: CreateTodoForm,
  deps: SubmitNewTodoDeps,
): Promise<Result<Todo, TodoError>> {
  if (form.title === "") {
    return err({ type: "InvalidTodoTitle" });
  }

  const result = await deps.api.createTodo(form.title);
  if (!result.ok) {
    return result;
  }

  deps.uiState.appendTodo(result.value);

  return result;
}
