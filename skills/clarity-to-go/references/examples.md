# Clarity To Go Examples

This file captures concrete implementation patterns derived from the repository examples.

## todo-cli

Reference design:

- `examples/todo-cli/design/`

Reference Go implementation:

- `examples/todo-cli/main.go`
- `examples/todo-cli/app/`
- `examples/todo-cli/domain/`
- `examples/todo-cli/infra/`

Key takeaways:

- A CLI entrypoint should remain explicit.
  - Keep `main.go` responsible for argument intake, top-level error rendering, and stdout/stderr handling.
- Command parsing can stay in a small app-layer helper instead of being folded into `main`.
  - See `app/cli_args.go` and `app/cli_command.go`.
- `effects` such as `write File` and `write Stdout` should remain visible in code.
  - File persistence lives in `infra/todo_file_store.go`.
  - stdout/stderr output stays in `main.go`.
- Missing storage files can be treated as an empty list when the Clarity design implies first-run friendliness.
  - `infra.LoadTodos` returns an empty list when `todos.json` does not exist.
- Help output belongs in a dedicated rendering helper when the Clarity design models it explicitly.
  - See `app/cli_output.go`.
- Sentinel errors are a good fit for simple business failures.
  - See `domain/errors.go`.

## todo-web/backend

Reference design:

- `examples/todo-web/design/backend/`

Reference Go implementation:

- `examples/todo-web/backend/main.go`
- `examples/todo-web/backend/api/handlers.go`
- `examples/todo-web/backend/app/`
- `examples/todo-web/backend/domain/`
- `examples/todo-web/backend/infra/`

Key takeaways:

- Use explicit dependency injection when the Clarity design models `deps`.
  - `app.BackendDeps` is the Go-side mirror of `BackendDeps` in Clarity.
- Let the entrypoint assemble the concrete dependencies.
  - `main.go` constructs the SQLite store and ID generator, then passes them into handlers.
- Keep app-layer use cases independent from concrete infrastructure details.
  - `CreateTodoUseCase`, `ListTodosUseCase`, and `CompleteTodoUseCase` depend on repository and ID generator interfaces through `BackendDeps`.
- Keep API handlers focused on HTTP concerns.
  - request decode
  - method guard
  - use-case invocation
  - response encode
- Keep persistence behind a concrete infra implementation when the design points to a real external library.
  - `infra/sqlite_store.go` uses `modernc.org/sqlite` directly.
- Preserve Clarity failure semantics in HTTP mapping.
  - invalid request -> `400`
  - not found -> `404`
  - already completed -> `409`
  - unexpected infra failure -> `500`

## Practical Rules

- If the Clarity design has an explicit entrypoint layer, preserve it in Go.
- If the Clarity design introduces `deps`, prefer constructor-based or struct-based injection instead of package globals.
- If the design uses a repository boundary, keep use cases talking to that boundary rather than to the concrete store.
- If the design names a real external technology like SQLite, use the natural Go library directly unless the repository clearly requires another abstraction.
