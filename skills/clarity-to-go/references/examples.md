# Clarity To Go Examples

This file captures small self-contained examples that show the intended Go output style.

## CLI Entrypoint

Keep CLI entrypoints explicit. `main` should stay responsible for top-level argument intake, error rendering, and stdout/stderr behavior.

```go
func run(args []string) error {
	if !app.HasAtLeast(args, 2) {
		fmt.Fprintln(os.Stdout, app.RenderHelp())
		return nil
	}

	command := app.Command(args)
	arg1 := app.OptionalArg(args, 2)
	output, err := app.RunCommand(app.DefaultPath(), command, arg1)
	if err != nil {
		return err
	}

	fmt.Fprintln(os.Stdout, output)
	return nil
}
```

What this demonstrates:

- explicit entrypoint behavior
- command parsing delegated to app helpers
- stdout/stderr output kept visible

## First-Run Friendly Local Storage

If the Clarity design implies first-run friendliness, treat a missing local file as an empty list instead of as a fatal error.

```go
func LoadTodos(path string) (domain.TodoList, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return domain.TodoList{Items: []domain.Todo{}}, nil
		}
		return domain.TodoList{}, err
	}

	var todos domain.TodoList
	if err := json.Unmarshal(raw, &todos); err != nil {
		return domain.TodoList{}, domain.ErrTodoFileInvalid
	}
	return todos, nil
}
```

What this demonstrates:

- declared file effects remain explicit
- first-run behavior is intentional, not accidental
- simple domain-specific sentinel error for invalid JSON

## Explicit Dependency Injection

When the Clarity design models `deps`, mirror that with explicit Go dependency structs and constructor-based use cases.

```go
type TodoRepository interface {
	InsertTodo(todo domain.Todo) (domain.Todo, error)
}

type IDGenerator interface {
	Generate() domain.TodoID
}

type BackendDeps struct {
	Repository  TodoRepository
	IDGenerator IDGenerator
}

type CreateTodoUseCase struct {
	deps BackendDeps
}

func (uc *CreateTodoUseCase) Execute(request domain.CreateTodoRequest) (domain.Todo, error) {
	if request.Title == "" {
		return domain.Todo{}, domain.ErrInvalidTodoTitle
	}

	todo := domain.Todo{
		ID:     uc.deps.IDGenerator.Generate(),
		Title:  request.Title,
		Status: domain.TodoStatusOpen,
	}

	return uc.deps.Repository.InsertTodo(todo)
}
```

What this demonstrates:

- app-layer code does not depend on concrete infra directly
- dependencies are typed and explicit
- Clarity `failure` names stay visible in Go errors

## HTTP Handler Shape

Keep handlers focused on HTTP concerns: method guard, decode, use-case invocation, and encode.

```go
func (h *Handlers) HandleCreateTodo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request domain.CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, domain.ErrInvalidRequestBody)
		return
	}

	todo, err := h.createTodo.Execute(request)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, todo)
}
```

What this demonstrates:

- method handling stays explicit
- request parsing failure becomes `400`
- use-case invocation stays separate from HTTP plumbing

## Practical Rules

- If the Clarity design has an explicit entrypoint layer, preserve it in Go.
- If the Clarity design introduces `deps`, prefer constructor-based or struct-based injection instead of package globals.
- If the design uses a repository boundary, keep use cases talking to that boundary rather than to the concrete store.
- If the design names a real external technology like SQLite, use the natural Go library directly unless the repository clearly requires another abstraction.
