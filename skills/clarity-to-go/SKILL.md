---
name: clarity-to-go
description: Use when converting Clarity designs into Go implementations. Applies when generating or updating Go code from Clarity, including error-based failures, explicit effects, branch-aware flow, and file-boundary preservation.
---

# Clarity To Go

Use this skill when the target implementation language is Go.

Assume `clarity-core` semantics first, then apply these Go-specific rules.

## Main Goal

Turn a Clarity design into idiomatic Go while preserving:

- file responsibility boundaries
- declared side effects
- documented failures
- major control structure from `flow`
- major operation order from `implementation`

## Mapping Rules

- `module`: map to the primary file/package responsibility
- `import`: generate Go imports that reflect the Clarity dependency graph
- `type`: map primitive aliases, structs, and enums into Go-friendly named types, structs, and enum-like patterns that fit the repository
- `function`: map to the primary function or method for that responsibility
- `intent`: keep as a short doc comment when useful

## Interpretation Notes

Interpret each Clarity construct in a Go-oriented way without weakening its original meaning.

- `module` is the responsibility boundary of the output file and package slice. Do not merge unrelated Clarity responsibilities just because Go packages can hold many files.
- `import` describes design dependencies first. Generate Go imports from the Clarity dependency graph rather than from incidental code motion.
- `type` is shared design vocabulary. Preserve names such as `TodoID`, `CreateTodoRequest`, or `TodoStatus` so the generated code stays traceable to the design.
- `function` is usually a use case, handler, action, or entrypoint. Do not reduce it to a pile of package-local helpers unless the repository structure clearly calls for that.
- `intent` explains why the function exists. Keep that meaning visible in doc comments or surrounding structure when useful.
- `assumes` captures bug-like caller obligations. These are not ordinary business errors and should not be returned as if the user could recover from them.
- `requires` captures success conditions that may be validated inside the function. In Go, these usually become explicit guard clauses, collaborator calls, and early returns.
- `effects` captures externally visible side effects only. Read-only queries or local computation should not be added to `effects`.
- `failure` captures business failures the caller is expected to handle. Keep those failures explicit in error values and control flow.
- `flow` captures the control skeleton. Use it to preserve branches, loops, early exits, and failure paths.
- `implementation` captures implementation-oriented pseudocode. Follow its major operation order even when adapting to Go-style structuring or helper extraction.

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

## Existing Project Conventions

Respect existing Go project conventions first, as long as they do not break Clarity semantics.

Examples:

- Match the repository's package layout
- Match error handling style already used in the codebase
- Match naming, receiver style, and dependency layout already in use

## Regeneration

- Treat `implementation generated` as safe to regenerate
- Treat `implementation locked` as out of bounds for automatic rewriting
- Preserve manually maintained code outside the allowed regeneration boundary

If updating an existing Go file:

- preserve hand-maintained code outside the allowed regeneration area
- preserve established filenames, package boundaries, and exported shapes where possible
- update generated sections so they still match the current `intent`, `requires`, `effects`, `failure`, `flow`, and `implementation`

## Scripts And Templates

Use `scripts/` for repetitive deterministic tasks such as:

- import cleanup
- file mapping generation
- repetitive scaffolding

Use `templates/` for stable Go shapes such as:

- domain error scaffolds
- file headers
- helper skeletons
