# Clarity

Clarity is a **design language for human-AI collaborative software design, built around Agent Skill-based workflows**.

Its purpose is to have AI generate designs in Clarity, have humans review those designs, and then turn them into implementation code in existing languages such as TypeScript and Go.

## Positioning

Clarity is:

- a detailed design language expressed as structured text
- an implementation instruction format for AI Agents
- an input format for generating code in existing languages

Clarity is not:

- a native execution language
- a new general-purpose programming language with its own runtime
- a diagram-centered modeling language

## Core Concepts

Clarity primarily uses the following constructs:

- `module`
- `import`
- `external`
- `type`
- `function`
- `intent`
- `assumes`
- `requires`
- `effects`
- `failure`
- `flow`
- `implementation`

Each construct has a specific role:

- `module`: the responsibility boundary of the file; not just a namespace, but the file's primary unit of responsibility
- `import`: a design-level dependency declaration; it shows which responsibilities this file depends on
- `external`: a dependency on a capability or library outside Clarity; it represents an external dependency that will be resolved during implementation
- `type`: design vocabulary for domain concepts and inputs/outputs
- `function`: the main unit for describing a use case or responsibility, rather than a low-level procedure
- `intent`: what the function is meant to achieve; this fixes the function's meaning rather than its implementation details
- `assumes`: caller obligations; violations are bug-like, not normal business failures
- `requires`: conditions required for the function to succeed and allowed to be validated inside the function
- `effects`: externally visible side effects such as writes, output, notifications, or rendering; read-only dependencies do not belong here
- `failure`: business failures visible to the caller; this is separate from `assumes` violations
- `flow`: a branch-aware control skeleton that stays more abstract than `implementation`
- `implementation`: pseudocode close to implementation, while preserving the major control structure and operation order

Within a `function`, the main design elements are:

- `intent`: what the function is meant to achieve
- `assumes`: preconditions expected from the caller
- `requires`: conditions required for the function to succeed
- `effects`: externally visible side effects
- `failure`: business failures that may be returned to the caller
- `flow`: a branch-aware control skeleton
- `implementation`: pseudocode that stays close to actual code

This separation matters:

- `assumes`: caller-side responsibility
- `requires`: callee-side success conditions
- `failure`: caller-visible business failure
- `effects`: externally visible side effects

In Clarity, even common helper capabilities such as `File`, `Json`, `Argv`, and `HttpRequest` are not treated as implicit builtins. If a file uses a capability or library that is not defined inside Clarity, declare it explicitly as `external Name: description`.

When dependency injection is useful, Clarity does not need special syntax for it. Model dependencies with a `deps` struct and explicit function parameters, and let entrypoint layers such as `main` or handlers assemble the default dependency set before calling the use case.

The initial core type forms are `primitive alias`, `struct`, `enum`, and `List<T>`.

## Document Format

File-level rules:

- `module` is required
- `import` is required when the file depends on another Clarity module
- `external` is required when the file depends on something outside Clarity
- `type` is optional

Function-level rules:

- Required: `intent`, `effects`, `flow`, `implementation`
- Conditionally required: `assumes`, `requires`, `failure`
- `effects` must always be explicit; use `effects: none` when there are no side effects

## Layout Policy

`.clarity` files are intended to live under `_design/` rather than being mixed directly into implementation source directories.

The leading `_` keeps the design root visually separate from implementation directories while still leaving it visible in normal directory listings.

To preserve traceability, the responsibility structure and directory structure under `_design/` should still mirror the implementation side as closely as possible.

Example:

```text
_design/todo-backend/app/create-todo.clarity
server/todo-backend/app/create_todo.go
```

## Agent Skill-Based Realization

Clarity is not based on building a strict transpiler first. Instead, it assumes an **Agent Skill-based** workflow.

Basic structure:

```text
skills/
  clarity-core/
    SKILL.md

  clarity-to-frontend-typescript/
    SKILL.md
    scripts/
    templates/

  clarity-to-go/
    SKILL.md
    scripts/
    templates/
```

- `skills/clarity-core`: the core semantics and review principles of Clarity
- `skills/clarity-to-frontend-typescript`: how to map Clarity into React-first frontend TypeScript
- `skills/clarity-to-go`: how to map Clarity into Go

`skills/clarity-core/scripts/clarity_check.py` provides a lightweight checker for `.clarity` files, covering syntax, structure, and simple reference consistency.
`skills/clarity-core/scripts/clarity_dependencies.py` collects `external` declarations and outputs a dependency list for implementation planning.

## VSCode Extension

A minimal VSCode extension for `.clarity` files is included in this repository.

- Extension directory: `editor-support/vscode-clarity`
- Installable VSIX: `editor-support/vscode-clarity/clarity-language-support-0.0.2.vsix`

The extension provides basic syntax highlighting for Clarity keywords, section names, type names, strings, numbers, and comments.

## Examples

The `examples/` directory currently contains two example families:

- `examples/todo-cli`
  - a CLI-based Todo application
  - with `_design/` containing `app/`, `domain/`, `infra/`, and `main.clarity`
- `examples/todo-web`
  - a web-based Todo application
  - split into `_design/frontend/` and `_design/backend/`, each with its own responsibility structure
  - with a React + TypeScript + Vite implementation under `frontend/` and a Go implementation under `backend/`

These examples also demonstrate the intended storage model: keep Clarity files under `_design/` while preserving a structure that can be mapped cleanly to implementation code.
Startup details and implementation notes for `examples/todo-web` are separated into `examples/todo-web/README.md`.

## Current Direction

- Clarity is a design language and is more abstract than implementation languages
- Implementation is based on one-way transformation from Clarity into existing languages
- `failure` keeps domain errors at the type level, while the return style follows the idioms of each target language
- `flow` is treated as branch-aware flow
- Existing project conventions should be respected, as long as they do not break Clarity semantics

## Next Steps

- Refine `skills/clarity-core`
- Flesh out the transformation policy in `skills/clarity-to-frontend-typescript`
- Flesh out the transformation policy in `skills/clarity-to-go`
