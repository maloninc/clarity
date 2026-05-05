---
name: clarity-to-go
description: Use when converting Clarity designs into Go implementations. Applies when generating or updating Go code from Clarity, including error-based failures, explicit effects, branch-aware flow, and file-boundary preservation.
---

# Clarity To Go

Use this skill when the target implementation language is Go.

Assume `clarity-core` semantics first, then apply these Go-specific rules.

If you need concrete repository-local examples, read `references/examples.md`.

## Main Goal

Turn a Clarity design into idiomatic Go while preserving:

- file responsibility boundaries
- declared side effects
- documented failures
- major control structure from `flow`
- major operation order from `implementation`

Prefer code that a typical Go reviewer would recognize immediately:

- explicit dependencies
- straightforward control flow
- concrete error handling
- package boundaries that reflect responsibilities
- minimal hidden framework magic

## Mapping Rules

- `module`: map to the primary file/package responsibility
- `import`: generate Go imports that reflect the Clarity dependency graph
- `external`: bind each external capability to an explicit Go dependency, package, interface, helper, or platform facility
- `type`: map primitive aliases, structs, and enums into Go-friendly named types, structs, and enum-like patterns that fit the repository
- `function`: map to the primary function or method for that responsibility
- `intent`: keep as a short doc comment when useful

When mapping modules and directories:

- preserve the responsibility split from Clarity
- prefer package slices such as `api`, `app`, `domain`, `infra`
- do not collapse `app` and `infra` into one package just for convenience
- if the repository already uses a flatter package structure, preserve meaning even if the exact folder shape changes

## Interpretation Notes

Interpret each Clarity construct in a Go-oriented way without weakening its original meaning.

- `module` is the responsibility boundary of the output file and package slice. Do not merge unrelated Clarity responsibilities just because Go packages can hold many files.
- `import` describes design dependencies first. Generate Go imports from the Clarity dependency graph rather than from incidental code motion.
- `external` describes something outside the Clarity module graph. In Go, make that dependency explicit through package imports, interfaces, adapters, clients, or storage drivers rather than hiding it behind global state.
- `type` is shared design vocabulary. Preserve names such as `TodoID`, `CreateTodoRequest`, or `TodoStatus` so the generated code stays traceable to the design.
- `function` is usually a use case, handler, action, or entrypoint. Do not reduce it to a pile of package-local helpers unless the repository structure clearly calls for that.
- `intent` explains why the function exists. Keep that meaning visible in doc comments or surrounding structure when useful.
- `assumes` captures bug-like caller obligations. These are not ordinary business errors and should not be returned as if the user could recover from them.
- `requires` captures success conditions that may be validated inside the function. In Go, these usually become explicit guard clauses, collaborator calls, and early returns.
- `effects` captures externally visible side effects only. Read-only queries or local computation should not be added to `effects`.
- `failure` captures business failures the caller is expected to handle. Keep those failures explicit in error values and control flow.
- `flow` captures the control skeleton. Use it to preserve branches, loops, early exits, and failure paths.
- `implementation` captures implementation-oriented pseudocode. Follow its major operation order even when adapting to Go-style structuring or helper extraction.

Prefer familiar Go design patterns when the Clarity design suggests them:

- `api` modules -> handlers, request decoders, response encoders
- `app` modules -> use cases or application services
- `domain` modules -> domain types and domain rules
- `infra` modules -> repositories, stores, clients, adapters

## Assumes / Requires / Failure

- `assumes`: generate runtime checks using panic/assert-style defensive checks; do not treat violations as business failures
- `requires`: generate validation code as written, including evaluation order and dependency calls
- `failure`: default to `(T, error)`
- keep the concrete error values domain-specific rather than collapsing everything into generic errors

Keep domain failure names visible in the generated code.

When mapping failures into Go:

- prefer explicit, domain-specific error values or types over generic `errors.New(\"something failed\")`
- keep failure names stable enough that a reviewer can trace them back to the Clarity document
- do not merge several distinct business failures into one generic error unless existing repository conventions force that tradeoff
- for `Unit`-like success results, prefer `error` alone instead of inventing a dummy success value
- for read-only queries, prefer concrete return values plus `error`
- for commands that mutate state and return data, prefer `(T, error)`

Use this error-shape policy:

- default to sentinel errors when the failure name alone is enough
- use typed errors only when the failure needs additional context such as IDs, inputs, or other payload
- in both cases, preserve a stable mapping from the Clarity `failure` name to the Go-side error representation

Sentinel error examples:

- `ErrTodoNotFound`
- `ErrInvalidTodoID`

Typed error examples:

- `type TodoNotFoundError struct { TodoID string }`
- `type InvalidTodoIDError struct { Value string }`

Do not force one representation for every error if that would reduce clarity or lose necessary context. What must stay consistent is the selection rule, not the concrete shape of every error.

For `assumes` specifically:

- use panic/assert-style enforcement only for true caller-contract violations
- do not convert ordinary request validation into panic paths
- if the surrounding codebase already has a standard assert helper, use that helper instead of inventing a new pattern

For `requires` specifically:

- prefer early guard clauses
- preserve declared evaluation order when multiple dependency checks are listed
- if a `requires` condition relies on repository or client calls, make those calls explicit in the generated code

## Effects

- Keep a short comment for declared effects when it helps readability
- Reflect effects in actual structure:
  - explicit dependencies
  - explicit interfaces or collaborators
  - visible call sites for side effects

Use `effects: none` to avoid introducing accidental side effects.

Interpret `effects` conservatively:

- `write`, `append`, `send`, `publish`, `render`, and other externally visible changes should remain visible through collaborators and call sites
- read-only calls alone do not justify an effect declaration
- if the Clarity design says `effects: none`, do not add persistence writes, outbound notifications, stdout/stderr output, or logging side effects unless the user explicitly changes the design

Typical effect mappings in Go:

- `write Todos` -> repository/store mutation call
- `append AuditLog` -> explicit logger/audit collaborator call
- `send Email` -> mailer/client call
- `write HttpResponse` -> response encoding or handler write path
- `call Api` -> explicit client call

## Flow And Implementation

- Use `flow` as the control skeleton
- Allow `flow` to appear as short comments in generated code
- The language-specific skill may omit those comments if the result is clearer without them
- Respect the control structure and major operation order in `implementation`
- You may still adapt:
  - naming
  - helper extraction
  - package-local structuring
  - idiomatic Go error handling and dependency patterns

Keep this boundary clear:

- `flow` is for branch structure and major steps
- `implementation` is for code-oriented detail
- neither should be rewritten so aggressively that the Clarity design becomes untraceable in the output

When Clarity uses branch-aware `flow`:

- `if` -> explicit `if` blocks
- `for each` -> `for _, item := range ...`
- `fail` -> `return ..., err`
- `return` -> explicit return path

Do not compress several meaningful `flow` branches into one dense expression if it harms readability.

## Type Mapping

Use simple, traceable mappings by default:

- primitive alias -> named Go type when semantic distinction matters, otherwise direct built-in type
- `struct` -> Go `struct`
- `enum` -> named Go type plus `const` set
- `List<T>` -> `[]T`
- `Unit` -> no success payload; usually `error` only

Naming guidance:

- prefer `ID` over `Id` in Go identifiers
- preserve business names even if you normalize letter case
- keep exported vs unexported names consistent with repository conventions

Examples:

- `TodoId` -> `TodoID`
- `TodoStatus` -> `type TodoStatus string` with constants
- `List<Todo>` -> `[]Todo`

For enums specifically:

- use `string`-based named types by default
- prefer readable constant values that survive well in JSON, logs, and APIs
- do not default to `iota` unless the repository already has a clear convention for it

## Function Shapes

Choose function shapes that match both Clarity semantics and common Go style:

- pure/read-only query with result -> `func ...(...) (T, error)`
- command with result -> `func ...(...) (T, error)`
- command with no payload -> `func ...(...) error`
- constructor/helper only when clearly implied by repository conventions

Do not force methods when plain functions fit better, and do not force free functions when the codebase consistently uses receiver-based services.

## External Mapping

`external` declarations should become explicit Go-side dependencies.

Examples:

- `external Sqlite: SQLite library`
  - concrete Go package import or direct store-library usage
- `external Api: frontend HTTP client capability`
  - concrete client package when the target codebase naturally has one
- `external Ui: browser rendering layer`
  - not relevant in Go server code unless the target really embeds presentation logic

Before treating something as `external`, check whether it should instead be modeled as an internal repository, adapter, or service.

When a natural Go library or package already exists for the declared external dependency, prefer using it directly.

- do not introduce an extra abstraction layer unless the repository already uses that pattern or there is a clear technical reason
- do not invent interfaces, wrappers, or adapters just to satisfy the existence of an `external` declaration
- keep the generated dependency shape as direct and idiomatic as the surrounding Go codebase allows

In short:

- internal responsibility -> model it as a Clarity module
- true external dependency with a natural Go library -> use that library directly
- add abstraction only when the existing repository structure or technical constraints genuinely require it

## Files And Packages

Preserve traceability from `_design/...` into Go output paths:

- keep the path shape recognizable where possible
- align file names with local Go conventions, such as `create_todo.go`
- if several Clarity files map into one Go package, keep the one-file-one-responsibility boundary at the file level even inside that package

If the project already uses package names like `handlers`, `usecase`, or `repository`, align with that instead of forcing the exact Clarity folder names.

## Existing Project Conventions

Respect existing Go project conventions first, as long as they do not break Clarity semantics.

Examples:

- Match the repository's package layout
- Match error handling style already used in the codebase
- Match naming, receiver style, and dependency layout already in use
- Match whether the repository prefers sentinel errors, typed errors, or wrapped errors
- Match whether the repository prefers constructors plus structs, or top-level functions with injected dependencies

## Regeneration

- Treat `implementation generated` as safe to regenerate
- Treat `implementation locked` as out of bounds for automatic rewriting
- Preserve manually maintained code outside the allowed regeneration boundary

If updating an existing Go file:

- preserve hand-maintained code outside the allowed regeneration area
- preserve established filenames, package boundaries, and exported shapes where possible
- update generated sections so they still match the current `intent`, `requires`, `effects`, `failure`, `flow`, and `implementation`

## Validation

After generating or editing Go from Clarity:

- verify that each declared `failure` still has a visible representation in Go
- verify that declared `effects` are neither missing nor expanded unexpectedly
- verify that `flow` major branches still exist in the generated code
- verify that package boundaries still reflect the intended responsibility split
- if Clarity examples are updated, prefer running the paired Clarity checker first before trusting the design input

## Scripts And Templates

Use `scripts/` for repetitive deterministic tasks such as:

- import cleanup
- file mapping generation
- repetitive scaffolding

Use `templates/` for stable Go shapes such as:

- domain error scaffolds
- file headers
- helper skeletons
