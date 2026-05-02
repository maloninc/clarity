# Clarity To TypeScript Examples

This file captures small self-contained examples that show the intended TypeScript output style.

## Result Shape

For caller-visible business failures, prefer an explicit `Result` shape.

```ts
export type Result<T, E> =
  | { ok: true; value: T }
  | { ok: false; error: E };

export type TodoError =
  | { type: "InvalidTodoTitle" }
  | { type: "TodoApiUnavailable" };
```

What this demonstrates:

- expected business failures stay typed
- failure names remain traceable to Clarity
- thrown exceptions are not the default business-failure path

## API Client Shape

Keep external API calls explicit and return typed results.

```ts
export async function createTodo(title: string): Promise<Result<Todo, TodoError>> {
  if (title === "") {
    return { ok: false, error: { type: "InvalidTodoTitle" } };
  }

  try {
    const response = await api.post("/todos", { title });
    return { ok: true, value: response.data as Todo };
  } catch {
    return { ok: false, error: { type: "TodoApiUnavailable" } };
  }
}
```

What this demonstrates:

- `requires` becomes an early guard clause
- `call Api` stays visible in code
- network failure becomes a domain-visible error, not a hidden runtime throw

## UI Action Shape

Keep UI actions visible as actions. They validate, call infra, update UI state, render, and return an explicit result.

```ts
export async function submitNewTodo(
  form: CreateTodoForm,
  deps: SubmitTodoDeps,
): Promise<Result<Todo, TodoError>> {
  if (form.title === "") {
    return { ok: false, error: { type: "InvalidTodoTitle" } };
  }

  const result = await deps.api.createTodo(form.title);
  if (!result.ok) {
    return result;
  }

  deps.uiState.appendTodo(result.value);
  const viewModel = deps.uiState.currentTodoList();
  deps.renderer.renderTodoList(viewModel);

  return result;
}
```

What this demonstrates:

- app-layer actions remain explicit
- API call, UI mutation, and rendering remain visible
- `deps` can be expressed with plain TypeScript objects

## View Model Shape

Keep domain types and UI-facing view models distinct.

```ts
export type TodoId = string;

export type Todo = {
  id: TodoId;
  title: string;
  completed: boolean;
};

export type TodoItemViewModel = {
  id: TodoId;
  title: string;
  completed: boolean;
};

export type TodoListViewModel = {
  items: TodoItemViewModel[];
};
```

What this demonstrates:

- Clarity named types remain explicit in TypeScript
- `List<T>` becomes `T[]`
- UI-facing types do not need to collapse into domain types

## Dependency Object Shape

When the Clarity design models `deps`, keep that as an explicit typed object rather than introducing a DI container.

```ts
export type SubmitTodoDeps = {
  api: {
    createTodo(title: string): Promise<Result<Todo, TodoError>>;
  };
  uiState: {
    appendTodo(todo: Todo): void;
    currentTodoList(): TodoListViewModel;
  };
  renderer: {
    renderTodoList(viewModel: TodoListViewModel): void;
  };
};
```

What this demonstrates:

- dependency injection stays lightweight
- app-layer code avoids hidden module globals
- dependency boundaries remain explicit and testable

## Practical Rules

- If the Clarity design has an explicit UI action layer, preserve it in TypeScript.
- If the design separates API client, UI rendering, and UI state, do not collapse them into one convenience file.
- If the design models `deps`, prefer explicit dependency objects or function parameters over hidden module globals.
- If the design names a real external capability like `Api`, `Ui`, `UiState`, or `File`, make the TypeScript-side dependency explicit and traceable.
