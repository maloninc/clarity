---
name: clarity-core
description: Use when working with Clarity documents as a design language for human-AI collaboration. Applies when reading, reviewing, refining, or validating Clarity files, including their semantics for module, type, function, intent, assumes, requires, effects, failure, flow, and implementation.
---

# Clarity Core

Use this skill when the task is about understanding, reviewing, or editing Clarity itself rather than generating a specific target language.

## Purpose

Clarity is a structured-text design language used to let AI generate designs, let humans review them, and then map them into implementation languages.

Your job with this skill is to preserve Clarity semantics, not to optimize for any single target language.

If you need the formal surface syntax, read `references/grammar.md`.
If you need canonical examples, read `references/examples.md`.
If you need automated structural checks for `.clarity` files, run `scripts/clarity_check.py`.
If you need a list of declared external dependencies, run `scripts/clarity_dependencies.py`.

## Core Semantics

- `module`: required file-level responsibility boundary, not just a namespace
- `import`: required when dependencies on other Clarity modules exist; treat it as a design-level dependency declaration
- `external`: required when the file depends on capabilities or libraries outside Clarity; use it to declare implementation-time external dependencies
- `type`: design vocabulary; initial core types are primitive aliases, `struct`, `enum`, and `List<T>`
- `function`: the main unit of use-case design and the main reviewable responsibility unit
- `intent`: what the function is meant to achieve; this fixes the meaning of the function rather than its implementation details
- `assumes`: caller obligations; violations are bug-like and should not be treated as normal business failures
- `requires`: conditions the function needs in order to succeed; they may be validated inside the function
- `effects`: required for every function; use `effects: none` when there are no side effects, and use `effects` only for write-like or externally visible side effects
- `failure`: business failures visible to the caller; use this for failure modes from validation or processing, not for `assumes` violations
- `flow`: required branch-aware control skeleton; keep it more abstract than `implementation`
- `implementation`: required pseudocode close to implementation, while still design-first

When in doubt, preserve this separation:

- `assumes`: caller-side responsibility
- `requires`: callee-side success conditions
- `failure`: caller-visible business failure
- `effects`: externally visible side effects only

## Interpretation Notes

When reading or editing Clarity, interpret the core constructs with the following intent:

- `module` defines the file's responsibility boundary. Do not treat it as a cosmetic namespace.
- `import` declares design dependencies across Clarity responsibilities. Do not add imports only because a target language would need them.
- `external` declares dependencies that are intentionally outside the Clarity module graph. Use it when a file depends on a library, framework capability, platform facility, or generated helper that is not modeled as a Clarity module.
  Do not assume implicit builtin qualifiers. Even common helper capabilities such as `File`, `Json`, `Argv`, `HttpRequest`, or `Stdout` must be declared with `external` when used.
- `type` stabilizes shared vocabulary for domain concepts, requests, responses, and failures.
- `function` is a reviewable unit of behavior such as a use case, handler, action, or entrypoint. Do not reduce it to a language-level helper by default.
- `intent` captures why the function exists. It should remain understandable even if `implementation` changes.
- `assumes` captures what must already be true when the function is called. These are not user-facing failure cases.
- `requires` captures what the function needs in order to complete successfully. These may be checked inside the function and can lead to declared `failure`.
- `effects` captures only externally visible changes such as writes, output, notifications, publishing, or rendering.
- `failure` captures caller-visible business failures that the caller is expected to handle or surface.
- `flow` captures the control skeleton and major branching, not low-level statements or syntax trivia.
- `implementation` captures implementation-oriented pseudocode that should stay faithful to the meaning of `intent`, `requires`, `effects`, and `flow`.

## Required Structure

At file level:

- Require `module`
- Require `import` when the file depends on other Clarity modules
- Require `external` when the file depends on non-Clarity capabilities or libraries
- Allow `type` to be optional

At function level:

- Always require `intent`
- Always require `effects`
- Always require `flow`
- Always require `implementation`
- Require `assumes` only when caller preconditions exist
- Require `requires` only when success conditions exist
- Require `failure` only when business failures exist

## App Structure

For application examples and real app designs, do not model only the use-case layer.

- Include entrypoint-level files when they are part of the app shape.
- For CLI apps, represent entrypoints such as `main` and command dispatch.
- For frontend apps, represent UI event or screen entrypoints.
- For backend apps, represent API or request-handler entrypoints.

Avoid keeping multi-file app examples completely flat when responsibility boundaries are important.

Prefer directory structures that make architecture visible, for example:

- CLI: `app/`, `domain/`, `infra/`
- Frontend: `ui/`, `app/`, `infra/`
- Backend: `api/`, `app/`, `domain/`, `infra/`

When choosing responsibility boundaries, prefer established design patterns over ad hoc abstractions.

Examples:

- use repository-style modules for persistence access
- use handler or controller-style modules for request entrypoints
- use service or use-case modules for application behavior
- use view-model or presenter-style modules for UI-facing state shaping
- use `deps` structs when a use case should receive its dependencies explicitly instead of reaching into concrete infrastructure directly

Do not introduce an `external` dependency when the responsibility is more naturally modeled as an internal application module.
For example, a todo lookup concern usually fits an internal repository pattern better than an external capability declaration.

When dependency injection is useful, prefer expressing it with ordinary Clarity constructs rather than adding special syntax.

- Model injected dependencies with a `struct` such as `BackendDeps`, `CreateTodoDeps`, or `RenderDeps`.
- Let use-case functions receive those dependency structs as explicit parameters.
- Prefer this over having app-layer functions depend directly on concrete infra modules when dependency boundaries matter.
- Let entrypoint layers such as `main`, handlers, or UI actions assemble a default dependency set and pass it into the use case.

## Review Rules

When reviewing a Clarity document, prioritize these checks:

1. The file has one clear responsibility boundary.
2. Internal Clarity dependencies use `import`, while non-Clarity dependencies use `external`.
3. Each function has all required sections.
4. `assumes`, `requires`, and `failure` are not mixed together semantically.
5. `effects` fully cover the declared side effects.
   Read-only dependencies alone should not appear in `effects`.
6. `flow` expresses the control skeleton and stays more abstract than `implementation`.
7. `implementation` respects the same major operation order as `flow`.
8. Multi-file app examples include the entrypoint layer when needed.
9. Directory structure makes architectural boundaries visible when the example is app-shaped.
10. Internal responsibilities are modeled with recognizable design patterns when appropriate, instead of being pushed into vague `external` declarations.
11. When dependency injection is used, it is expressed clearly through explicit dependency structs and function parameters rather than hidden global assumptions.

## Flow Rules

Treat `flow` as branch-aware, not free-form prose.

Supported control skeletons:

- `if`
- `else`
- `for each`
- `fail`
- `return`

Keep `flow` abstract:

- Do not expand into low-level expressions or detailed assignments unless necessary.
- Focus on control structure and major steps.

## Editing Rules

- Preserve the meaning of `intent`, `assumes`, `requires`, `effects`, and `failure` unless the user explicitly changes the design.
- If a Clarity example conflicts with the documented format, prefer the documented format and fix the example.
- Keep terminology consistent across `type`, `flow`, and `implementation`.
- Prefer conventional design patterns when introducing new responsibilities, such as repository, handler/controller, service/use-case, adapter, or presenter/view-model patterns.
- If a use case should not depend directly on a concrete infra module, introduce a dependency struct and pass it explicitly rather than hiding the dependency.
- Before declaring a dependency as `external`, check whether it should instead be modeled as an internal Clarity module using one of those patterns.
- After creating or editing `.clarity` files, always run `scripts/clarity_check.py` on the affected files or directories before considering the work complete.
- If the checker reports errors, fix them before finalizing the Clarity change.
- If the checker reports warnings, either resolve them or explain why they are intentionally acceptable.

## Scripts

Use `scripts/clarity_check.py` when you need a lightweight checker for:

- top-level Clarity structure
- required function sections
- reserved-word misuse in declarations
- import/module consistency
- external declaration consistency
- simple qualified-reference consistency

Use `scripts/clarity_dependencies.py` when you need to:

- collect `external` declarations across a project
- review which files and modules depend on which external capabilities
- prepare target-language dependency planning before implementation

## Output Style

When asked to review Clarity:

- Point out contradictions, ambiguities, missing required sections, and examples that violate the format.
- Prefer concrete fixes over abstract commentary.

When asked to edit Clarity:

- Keep the document concise and structured.
- Update examples, BNF, and prose together when a semantic rule changes.
