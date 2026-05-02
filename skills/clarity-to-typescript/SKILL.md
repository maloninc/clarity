---
name: clarity-to-typescript
description: Use when converting Clarity designs into TypeScript implementations. Applies when generating or updating TypeScript code from Clarity, including handling Result-based failures, explicit effects, branch-aware flow, and file-boundary preservation.
---

# Clarity To TypeScript

Use this skill when the target implementation language is TypeScript.

Assume `clarity-core` semantics first, then apply these TypeScript-specific rules.

## Main Goal

Turn a Clarity design into idiomatic TypeScript while preserving:

- file responsibility boundaries
- declared side effects
- documented failures
- major control structure from `flow`
- major operation order from `implementation`

## Mapping Rules

- `module`: map to the primary file/module boundary
- `import`: generate TypeScript imports that reflect the Clarity dependency graph
- `type`: map primitive aliases to `type`, structured data to `type` or `interface`, enums to TypeScript enum-like or union patterns according to project conventions
- `function`: map to the primary exported function or method for that responsibility
- `intent`: keep as a short doc comment when useful

## Interpretation Notes

Interpret each Clarity construct in a TypeScript-oriented way without collapsing its original meaning.

- `module` is the responsibility boundary of the output file. Do not merge unrelated Clarity responsibilities into one TypeScript file unless the repository structure forces it.
- `import` describes design dependencies first. Generate TypeScript imports from that dependency graph rather than from accidental implementation details.
- `type` is shared design vocabulary. Preserve domain names such as `TodoId`, `CreateTodoRequest`, or `TodoStatus` rather than flattening them into anonymous structural types.
- `function` is usually a use case, handler, UI action, or entrypoint. Do not eagerly split it into multiple exported helpers unless the target codebase clearly prefers that shape.
- `intent` explains why the function exists. Keep that meaning visible in doc comments or surrounding code structure when it helps future review.
- `assumes` captures bug-like caller obligations. These should not be turned into ordinary user-facing error returns.
- `requires` captures success conditions that may be validated inside the function. In TypeScript, these usually become guard clauses, dependency checks, or validation branches.
- `effects` captures externally visible side effects only. Read-only lookups, queries, and local computation should not be added to `effects`.
- `failure` captures business failures the caller is expected to handle. Keep those failures explicit in TypeScript types and control flow.
- `flow` captures the control skeleton. Use it to preserve branches, loops, early exits, and failure paths.
- `implementation` captures implementation-oriented pseudocode. Follow its major operation order even when adapting to async, promises, or repository conventions.

## Assumes / Requires / Failure

- `assumes`: generate runtime checks using assert-like or defensive checks; do not treat violations as business failures
- `requires`: generate validation code as written, including evaluation order and dependency calls
- `failure`: default to `Result<T, DomainError>`
- fallback inside TypeScript only when project conventions demand it:
  - first alternative: discriminated union
  - plain `Error` is a compatibility fallback, not the default

Keep domain failure names visible in the generated code.

When mapping failures into TypeScript:

- prefer explicit success/failure typing over hidden exception flow
- keep failure names stable enough that a reviewer can trace them back to the Clarity document
- do not collapse several distinct business failures into one generic error unless project conventions leave no better option

## Effects

- Keep a short comment for declared effects when it helps readability
- Reflect effects in actual structure:
  - explicit dependencies
  - explicit service calls
  - imports that make side effects traceable

Use `effects: none` to avoid introducing accidental side effects.

Interpret `effects` conservatively:

- `write`, `append`, `send`, `publish`, `render`, and other externally visible changes should remain visible in code structure
- read-only calls alone do not justify an effect declaration
- if the Clarity design says `effects: none`, do not add network calls, persistence writes, UI mutations, or logging side effects unless the user explicitly changes the design

## Flow And Implementation

- Use `flow` as the control skeleton
- Allow `flow` to appear as short comments in generated code
- The language-specific skill may omit those comments if the result is clearer without them
- Respect the control structure and major operation order in `implementation`
- You may still adapt:
  - naming
  - helper extraction
  - idiomatic TypeScript patterns
  - async handling required by the existing codebase

Keep this boundary clear:

- `flow` is for the branch structure and major steps
- `implementation` is for code-oriented detail
- neither should be rewritten so aggressively that the Clarity design becomes untraceable in the output

## Existing Project Conventions

Respect existing TypeScript project conventions first, as long as they do not break Clarity semantics.

Examples:

- Prefer the repository's established import style
- Follow existing error/result conventions if they are already stable
- Match formatting, naming, and module layout already in use

## Regeneration

- Treat `implementation generated` as safe to regenerate
- Treat `implementation locked` as out of bounds for automatic rewriting
- Preserve manually maintained code outside the allowed regeneration boundary

If updating an existing TypeScript file:

- preserve hand-maintained code outside the allowed regeneration area
- preserve established exports, filenames, and module boundaries where possible
- update generated sections so they still match the current `intent`, `requires`, `effects`, `failure`, `flow`, and `implementation`

## Scripts And Templates

Use `scripts/` for repetitive deterministic tasks such as:

- import cleanup
- file mapping generation
- repetitive scaffolding

Use `templates/` for stable TypeScript shapes such as:

- Result helpers
- domain error scaffolds
- file headers
