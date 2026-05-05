---
name: clarity-to-frontend-typescript
description: Use when converting Clarity designs into React-first frontend TypeScript implementations. Applies when generating or updating browser-facing TypeScript code from Clarity, including Result-based failures, explicit effects, branch-aware flow, UI actions, API clients, React components, hooks, and file-boundary preservation.
---

# Clarity To Frontend TypeScript

Use this skill when the target implementation language is frontend TypeScript and the default frontend framework is React.

Assume `clarity-core` semantics first, then apply these frontend-specific rules.

If you need concrete self-contained examples, read `references/examples.md`.

## Main Goal

Turn a Clarity design into idiomatic React + TypeScript while preserving:

- file responsibility boundaries
- declared side effects
- documented failures
- major control structure from `flow`
- major operation order from `implementation`

Prefer code that a typical frontend TypeScript reviewer would recognize immediately:

- explicit dependencies
- explicit result/error handling
- traceable side effects
- module boundaries that reflect responsibilities
- React component boundaries that match the design
- minimal hidden framework magic

## Mapping Rules

- `module`: map to the primary file/module responsibility
- `import`: generate TypeScript imports that reflect the Clarity dependency graph
- `external`: bind each external capability to an explicit TypeScript dependency, helper, client, runtime facility, browser API, or platform API
- `type`: map primitive aliases, `struct`, `enum`, and `List<T>` into TypeScript-friendly forms that stay traceable to the Clarity vocabulary
- `function`: map to the primary exported action, hook helper, API client function, component-facing helper, or entrypoint for that responsibility
- `intent`: keep as a short doc comment when useful

When mapping modules and directories:

- preserve the responsibility split from Clarity
- prefer slices such as `ui`, `app`, `domain`, `infra`
- do not collapse `app`, `ui`, and `infra` into one file just because React makes it easy
- if the repository already uses another layout, preserve the same meaning even if the exact folder names differ

React-first frontend mapping defaults:

- `ui` modules -> React components, hooks, and view-model helpers
- `app` modules -> async actions or orchestration helpers called by components
- `domain` modules -> shared domain types and domain-visible error vocabulary
- `infra` modules -> browser-side API clients and runtime integrations
- entrypoint modules -> `main.tsx`, bootstrapping, root render, top-level providers

## Interpretation Notes

Interpret each Clarity construct in a frontend TypeScript-oriented way without weakening its original meaning.

- `module` is the responsibility boundary of the output file. Do not merge unrelated Clarity responsibilities into one frontend TypeScript file unless the repository structure clearly forces it.
- `import` describes design dependencies first. Generate TypeScript imports from that graph rather than from accidental implementation details.
- `external` describes something outside the Clarity module graph. In frontend TypeScript, make that dependency explicit through imports, API clients, browser APIs, runtime helpers, adapters, or environment bindings rather than hiding it behind globals unless the existing app clearly uses that model.
- `type` is shared design vocabulary. Preserve names such as `TodoId`, `CreateTodoForm`, `TodoStatus`, or `TodoApiUnavailable` rather than flattening them into anonymous structural types.
- `function` is usually a UI action, API client function, hook helper, component support function, or entrypoint. Do not eagerly split it into several exports unless the target codebase clearly prefers that shape.
- `intent` explains why the function exists. Keep that meaning visible in doc comments or surrounding structure when it helps future review.
- `assumes` captures bug-like caller obligations. These should not become ordinary user-facing failures.
- `requires` captures success conditions that may be validated inside the function. In frontend TypeScript, these usually become guard clauses, dependency checks, or validation branches.
- `effects` captures externally visible side effects only. Read-only lookups, local computation, and pure mapping should not be added to `effects`.
- `failure` captures business failures the caller is expected to handle. Keep those failures explicit in TypeScript types and control flow.
- `flow` captures the control skeleton. Use it to preserve branches, loops, early exits, failure paths, and initial-load behavior.
- `implementation` captures implementation-oriented pseudocode. Follow its major operation order even when adapting to promises, React lifecycle behavior, or repository patterns.

Prefer familiar React and frontend TypeScript design patterns when the Clarity design suggests them:

- `ui` modules -> React components, hooks, render helpers, or view-model mappers
- `app` modules -> actions, effectful orchestrators, state transitions, or component-facing async helpers
- `domain` modules -> domain types and domain rules
- `infra` modules -> API clients, adapters, and storage helpers

## React-First Rules

Treat React as the default frontend implementation target for this skill.

- prefer function components over class components
- prefer local state and small custom hooks before introducing a heavier store
- let `render UI` map to state updates and JSX rendering, not imperative DOM mutation
- preserve explicit `app` actions even when React components call them directly
- use Vite-style bootstrapping unless the repository already uses another frontend toolchain

When Clarity describes `UiState`:

- map it to a hook, a lightweight state service, or a small store abstraction
- do not hide it behind React context unless the app already needs shared cross-tree access

When Clarity describes `Ui`:

- map it to React components, presentation helpers, or renderer-local JSX
- keep presentational responsibilities in `ui/` rather than drifting into `app/`

## Assumes / Requires / Failure

- `assumes`: generate runtime checks using assert-like or defensive checks; do not treat violations as business failures
- `requires`: generate validation code as written, including evaluation order and dependency calls
- `failure`: default to `Result<T, DomainError>`
- fallback inside frontend TypeScript only when project conventions demand it:
  - first alternative: discriminated union
  - plain `Error` is a compatibility fallback, not the default

Keep domain failure names visible in the generated code.

When mapping failures into frontend TypeScript:

- prefer explicit success/failure typing over hidden exception flow
- keep failure names stable enough that a reviewer can trace them back to the Clarity document
- do not collapse several distinct business failures into one generic error unless project conventions leave no better option
- when the design reads like a frontend action or API client, prefer a typed `Result` over thrown exceptions for expected business failures

Recommended default shapes:

- success/failure result:
  - `type Result<T, E> = { ok: true; value: T } | { ok: false; error: E }`
- domain error:
  - discriminated union with a stable `type` field

Examples:

- `TodoApiUnavailable` -> `{ type: "TodoApiUnavailable" }`
- `InvalidTodoId` -> `{ type: "InvalidTodoId" }`

Do not force one representation for every case if that would conflict with a stable project convention. What must stay consistent is the selection rule, not a single syntax shape in every repository.

For `assumes` specifically:

- use `assert`, invariant helpers, or explicit throws only for true caller-contract violations
- do not convert ordinary request validation into assert paths
- if the repository already has an invariant helper, use that helper instead of inventing a new one

For `requires` specifically:

- prefer early guard clauses
- preserve declared evaluation order when multiple dependency checks are listed
- if a `requires` condition relies on repository or client calls, make those calls explicit in the generated code

## Async And Effects

Frontend TypeScript often introduces `Promise` boundaries and React lifecycle boundaries even when Clarity stays synchronous.

Use this rule:

- keep the Clarity control structure intact
- add `async` / `await` only where the target runtime or dependency shape requires it
- do not make every function async by habit

Examples:

- API client calls -> usually `Promise<Result<T, E>>`
- UI actions that wait on API calls -> usually `Promise<Result<T, E>>`
- pure view-model mappers or render helpers -> usually synchronous
- initial page load or screen load -> usually `useEffect` plus an async helper in `app/`

For `effects`:

- keep a short comment for declared effects when it helps readability
- reflect effects in actual structure:
  - explicit dependency imports
  - explicit client or store calls
  - visible state updates
  - visible component rendering consequences

Use `effects: none` to avoid introducing accidental side effects.

Interpret `effects` conservatively:

- `write`, `append`, `send`, `publish`, `render`, `call Api`, and other externally visible changes should remain visible in code structure
- read-only calls alone do not justify an effect declaration
- if the Clarity design says `effects: none`, do not add network calls, persistence writes, UI mutations, or logging side effects unless the user explicitly changes the design

Typical effect mappings in frontend TypeScript:

- `call Api` -> explicit client function call
- `render UI` -> explicit React state update or component render path
- `write LocalStorage` -> storage helper call
- `write Stdout` -> explicit console or stream output in CLI-style TypeScript programs

## Flow And Implementation

- use `flow` as the control skeleton
- allow `flow` to appear as short comments in generated code when it helps review
- the language-specific skill may omit those comments if the result is clearer without them
- respect the control structure and major operation order in `implementation`
- you may still adapt:
  - naming
  - helper extraction
  - idiomatic TypeScript result handling
  - React-specific composition
  - promise handling required by the existing codebase

Keep this boundary clear:

- `flow` is for branch structure and major steps
- `implementation` is for code-oriented detail
- neither should be rewritten so aggressively that the Clarity design becomes untraceable in the output

When Clarity uses branch-aware `flow`:

- `if` -> explicit `if` blocks
- `for each` -> `for...of`, `.map`, or other iteration that remains readable
- `fail` -> explicit `Result` failure return or union failure branch
- `return` -> explicit return path

Do not compress several meaningful `flow` branches into one dense chain of expressions if that harms readability.

In React-specific cases:

- initial load branches usually live in `useEffect` plus an async `app` helper
- submit and toggle branches usually live in event handlers that call `app` helpers
- render branches should remain visible in JSX, especially loading, empty, success, and error states

## Type Mapping

Use simple, traceable mappings by default:

- primitive alias -> `type`
- `struct` -> `type` or `interface`, preferring the style already used by the repository
- `enum` -> string-literal union or `as const` object pattern by default
- `List<T>` -> `T[]`
- `Unit` -> `void`

Naming guidance:

- preserve business names even when normalizing TypeScript casing
- keep exported names consistent with repository conventions
- avoid flattening named domain concepts into anonymous inline object types unless the file is clearly local-only

Examples:

- `TodoId` -> `type TodoId = string`
- `TodoStatus` -> `"open" | "completed"` or a closely related constant-backed pattern
- `List<Todo>` -> `Todo[]`

For enums specifically:

- prefer string-literal unions or `const` object patterns by default
- keep values readable in JSON, network payloads, logs, and UI code
- use `enum` only when the repository already uses it consistently

## Function Shapes

Choose function shapes that match both Clarity semantics and common frontend TypeScript style:

- read-only query -> `function ...(...): T` or `Promise<T>`
- read-only query with business failure -> `Result<T, E>` or `Promise<Result<T, E>>`
- command with business failure -> `Result<T, E>` or `Promise<Result<T, E>>`
- command with no payload -> `Result<void, E>` or `Promise<Result<void, E>>`

For frontend-oriented code:

- UI actions often fit `Promise<Result<T, E>>`
- hooks often fit lightweight stateful objects plus React state
- components often fit `JSX.Element`
- API clients often fit `Promise<Result<T, E>>`
- local view-model mapping helpers usually fit pure synchronous functions

## Dependency Injection

When a Clarity design models `deps`, preserve that intent explicitly.

- model dependency bundles as typed objects such as `FrontendDeps`, `CreateTodoDeps`, or `SubmitTodoDeps`
- let use-case functions, actions, or services receive those dependency objects explicitly
- prefer this over reaching into concrete infra modules directly when dependency boundaries matter
- let entrypoint layers such as bootstrappers, event handlers, or composition roots assemble the default dependency set

In frontend TypeScript, DI does not require a framework by default.

Prefer:

- explicit function parameters
- small typed dependency objects
- plain module-level composition

Do not introduce a DI container unless the repository already uses one.

For React specifically:

- prefer composition at the app root
- pass API clients and state helpers explicitly or bind them inside small hooks
- avoid service locators and hidden singletons

## External Mapping

`external` declarations should become explicit frontend TypeScript-side dependencies.

Examples:

- `external Api: frontend HTTP client capability`
  - explicit API client import, fetch wrapper, or service object
- `external Ui: browser rendering layer`
  - React component boundary, presentation helper, or renderer-local JSX
- `external UiState: client-side todo view state`
  - state container, custom hook adapter, or local state service
- `external File: file system capability`
  - browser File API, Node.js `fs`, or another explicit runtime dependency depending on the target

Before treating something as `external`, check whether it should instead be modeled as an internal Clarity module.

When a natural frontend TypeScript library or platform API already exists for the declared external dependency, prefer using it directly.

- do not introduce unnecessary wrappers unless the repository already uses that pattern or there is a clear technical reason
- do not invent classes, facades, or DI containers just to satisfy the existence of an `external` declaration
- keep the generated dependency shape as direct and idiomatic as the surrounding frontend codebase allows

In short:

- internal responsibility -> model it as a Clarity module
- true external dependency with a natural TypeScript/runtime API -> use that directly
- add abstraction only when the existing repository structure or technical constraints genuinely require it

## Files And Modules

Preserve traceability from `_design/...` into frontend TypeScript output paths:

- keep the path shape recognizable where possible
- align file names with local frontend conventions, such as `createTodo.ts`, `todoApiClient.ts`, `TodoWorkspace.tsx`, or `useTodoUiState.ts`
- if several Clarity files map into one TypeScript module folder, keep the one-file-one-responsibility boundary at the file level even inside that slice

If the project already uses patterns such as `features`, `services`, `stores`, or `components`, align with that instead of forcing the exact Clarity folder names.

## Existing Project Conventions

Respect existing frontend TypeScript project conventions first, as long as they do not break Clarity semantics.

Examples:

- prefer the repository's established import style
- follow existing result/error conventions if they are already stable
- match formatting, naming, async style, and module layout already in use
- match whether the repository prefers functions, service objects, stores, hooks, or classes
- match whether the repository uses React state, Zustand-style stores, Redux-like reducers, or another established frontend state style

## Regeneration

- treat `implementation generated` as safe to regenerate
- treat `implementation locked` as out of bounds for automatic rewriting
- preserve manually maintained code outside the allowed regeneration boundary

If updating an existing frontend TypeScript file:

- preserve hand-maintained code outside the allowed regeneration area
- preserve established exports, filenames, and module boundaries where possible
- update generated sections so they still match the current `intent`, `requires`, `effects`, `failure`, `flow`, and `implementation`

## Validation

After generating or editing frontend TypeScript from Clarity:

- verify that each declared `failure` still has a visible representation in TypeScript
- verify that declared `effects` are neither missing nor expanded unexpectedly
- verify that `flow` major branches still exist in the generated code
- verify that Reactivity, rendering, and UI effects are visible and traceable
- verify that file/module boundaries still reflect the intended responsibility split
- verify that `external` dependencies are explicit
- if the Clarity design models dependency injection, verify that the generated code still receives dependencies explicitly instead of hiding them
- if Clarity examples are updated, prefer running the paired Clarity checker first before trusting the design input

## Scripts And Templates

Use `scripts/` for repetitive deterministic tasks such as:

- import cleanup
- file mapping generation
- repetitive scaffolding

Use `templates/` for stable frontend TypeScript shapes such as:

- `Result` helpers
- domain error scaffolds
- file headers
- small dependency-object scaffolds
