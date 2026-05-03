import type { FormEvent } from "react";
import { useEffect, useState } from "react";
import { loadTodoList } from "./app/loadTodoList.js";
import { submitNewTodo } from "./app/submitNewTodo.js";
import { toggleTodo } from "./app/toggleTodo.js";
import { todoErrorMessage } from "./domain/todoErrors.js";
import { createTodoApiClient } from "./infra/todoApiClient.js";
import { TodoWorkspace } from "./ui/TodoWorkspace.js";
import { useTodoUiState } from "./ui/useTodoUiState.js";

const api = createTodoApiClient({
  baseUrl: import.meta.env.VITE_TODO_API_BASE_URL ?? "http://127.0.0.1:8080",
});

export function App(): JSX.Element {
  const uiState = useTodoUiState();
  const [draftTitle, setDraftTitle] = useState("");
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [pendingTodoIds, setPendingTodoIds] = useState<string[]>([]);

  useEffect(() => {
    let active = true;

    void (async () => {
      setErrorMessage(null);
      setIsLoading(true);

      const result = await loadTodoList({ api, uiState });
      if (!active) {
        return;
      }

      if (!result.ok) {
        setErrorMessage(todoErrorMessage(result.error));
      }

      setIsLoading(false);
    })();

    return () => {
      active = false;
    };
  }, []);

  async function handleSubmit(event: FormEvent<HTMLFormElement>): Promise<void> {
    event.preventDefault();
    setErrorMessage(null);
    setIsSubmitting(true);

    const result = await submitNewTodo(
      { title: draftTitle.trim() },
      { api, uiState },
    );

    setIsSubmitting(false);

    if (!result.ok) {
      setErrorMessage(todoErrorMessage(result.error));
      return;
    }

    setDraftTitle("");
  }

  async function handleToggleTodo(todoId: string): Promise<void> {
    setErrorMessage(null);
    setPendingTodoIds((current) => [...current, todoId]);

    const result = await toggleTodo(todoId, { api, uiState });

    setPendingTodoIds((current) => current.filter((id) => id !== todoId));

    if (!result.ok) {
      setErrorMessage(todoErrorMessage(result.error));
    }
  }

  return (
    <TodoWorkspace
      errorMessage={errorMessage}
      formTitle={draftTitle}
      isLoading={isLoading}
      isSubmitting={isSubmitting}
      items={uiState.viewModel.items}
      pendingTodoIds={pendingTodoIds}
      onFormTitleChange={setDraftTitle}
      onSubmit={handleSubmit}
      onToggleTodo={handleToggleTodo}
    />
  );
}
