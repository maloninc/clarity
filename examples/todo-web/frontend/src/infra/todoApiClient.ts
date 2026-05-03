import type { TodoError } from "../domain/todoErrors.js";
import type { Todo, TodoId } from "../domain/todoTypes.js";
import { err, ok, type Result } from "../shared/result.js";

export type TodoApiClient = {
  listTodos(): Promise<Result<Todo[], TodoError>>;
  createTodo(title: string): Promise<Result<Todo, TodoError>>;
  completeTodo(todoId: TodoId): Promise<Result<Todo, TodoError>>;
};

export type TodoApiClientDeps = {
  baseUrl: string;
  fetchImpl?: typeof fetch;
};

export function createTodoApiClient(deps: TodoApiClientDeps): TodoApiClient {
  const fetchImpl = deps.fetchImpl ?? fetch;

  return {
    async listTodos() {
      try {
        const response = await fetchImpl(`${deps.baseUrl}/todos`, {
          method: "GET",
        });

        if (!response.ok) {
          return err({ type: "TodoApiUnavailable" });
        }

        const todos = (await response.json()) as Todo[];
        return ok(todos);
      } catch {
        return err({ type: "TodoApiUnavailable" });
      }
    },

    async createTodo(title) {
      if (title === "") {
        return err({ type: "InvalidTodoTitle" });
      }

      try {
        const response = await fetchImpl(`${deps.baseUrl}/todos`, {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
          },
          body: JSON.stringify({ title }),
        });

        if (!response.ok) {
          return err(mapApiError(response.status, "InvalidTodoTitle"));
        }

        const todo = (await response.json()) as Todo;
        return ok(todo);
      } catch {
        return err({ type: "TodoApiUnavailable" });
      }
    },

    async completeTodo(todoId) {
      if (todoId === "") {
        return err({ type: "InvalidTodoId" });
      }

      try {
        const response = await fetchImpl(`${deps.baseUrl}/todos/complete`, {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
          },
          body: JSON.stringify({ todoId }),
        });

        if (!response.ok) {
          return err(mapApiError(response.status, "InvalidTodoId"));
        }

        const todo = (await response.json()) as Todo;
        return ok(todo);
      } catch {
        return err({ type: "TodoApiUnavailable" });
      }
    },
  };
}

function mapApiError(status: number, validationError: "InvalidTodoTitle" | "InvalidTodoId"): TodoError {
  if (status === 400) {
    return { type: validationError };
  }
  return { type: "TodoApiUnavailable" };
}
