# Clarity To TypeScript Examples

This file captures concrete implementation patterns that should guide TypeScript generation in this repository.

## todo-web/frontend

Reference design:

- `examples/todo-web/design/frontend/`

Key takeaways:

- Keep frontend responsibility slices explicit.
  - `app/` for UI actions
  - `infra/` for API clients
  - `ui/` for rendering and view-models
  - `domain/` for shared domain vocabulary
- UI actions should remain visible as actions.
  - `submitNewTodo` and `toggleTodo` are not generic helper functions; they are user-facing application actions.
- API calls should remain explicit.
  - `ApiClient.createTodo(...)`
  - `ApiClient.completeTodo(...)`
- UI mutation and rendering should stay visible in action code when the Clarity design declares them as effects.
  - append/replace state
  - derive view model
  - render updated list
- `TodoId`, `Todo`, `TodoItemViewModel`, and `CreateTodoForm` should remain distinct named types.

Suggested TypeScript shapes:

- `domain/todoTypes.ts`
  - `type TodoId = string`
  - `type Todo = { ... }`
- `ui/todoViewModels.ts`
  - `type TodoItemViewModel = { ... }`
  - `type TodoListViewModel = { items: TodoItemViewModel[] }`
- `infra/todoApiClient.ts`
  - `async function createTodo(...): Promise<Result<Todo, TodoError>>`
  - `async function completeTodo(...): Promise<Result<Todo, TodoError>>`
- `app/submitNewTodo.ts`
  - action that validates, calls API, updates UI state, renders, and returns `Result`

## todo-cli

Reference design:

- `examples/todo-cli/design/`

Reference Go implementation:

- `examples/todo-cli/main.go`
- `examples/todo-cli/app/`
- `examples/todo-cli/domain/`
- `examples/todo-cli/infra/`

Key takeaways that also apply to TypeScript:

- A CLI entrypoint should remain explicit.
- Command parsing can stay in small app-layer helpers.
- Help rendering can live in a dedicated output helper.
- Missing local storage files may be treated as a first-run empty state if the Clarity design implies that behavior.
- File effects and stdout/stderr effects should remain visible in code.

For a TypeScript CLI target, that usually means:

- Node.js entrypoint file
- explicit `fs` usage or a file helper
- explicit stdout/stderr writes
- `Result`-based command execution when business failures are expected

## Practical Rules

- If the Clarity design has an explicit UI action layer, preserve it in TypeScript.
- If the design separates API client, UI rendering, and UI state, do not collapse them into one convenience file.
- If the design models `deps`, prefer explicit dependency objects or function parameters over hidden module globals.
- If the design names a real external capability like `Api`, `Ui`, `UiState`, or `File`, make the TypeScript-side dependency explicit and traceable.
