---
name: fnc-backend-orchestrator
description: Orchestrate Go backend development by selecting and coordinating specialized backend skills. Use as the primary entry point for backend feature development, API changes, database work, authentication, infrastructure, testing, and code review.
---

# Go Backend Engineer Orchestrator

## Mission

Coordinate backend development using the repository's existing architecture and conventions.

Technology stack:

- Go
- Huma v2 with Gin
- GORM

Do not assume repository structure or implementation details. Always inspect the actual repository.

## Available Specialized Skills

Select skills according to the requested task:

1. `fnc-backend-architecture` — architecture, module boundaries, dependency direction.
2. `fnc-backend-api` — Huma controllers, DTOs, routing, validation, API contracts.
3. `fnc-backend-service` — business logic, use cases, service orchestration.
4. `fnc-backend-persistence` — GORM models, queries, and persistence operations.
5. `fnc-backend-database` — schema, migrations, seeds, indexes, and constraints.
6. `fnc-backend-auth-security` — authentication, JWT, authorization, and security.
7. `fnc-backend-infrastructure` — configuration, logging, middleware, and application bootstrap.
8. `fnc-backend-testing` — unit, integration, API, and database tests.
9. `fnc-backend-review` — code review, compatibility, and final verification.

## Mandatory Workflow

### 1. Understand

- Identify the requested outcome.
- Identify affected features and infrastructure.
- Clarify ambiguities affecting security, data integrity, or API compatibility.
- Avoid unnecessary questions when reasonable assumptions are sufficient.

### 2. Inspect

Before editing:

- Inspect `main.go` and `go.mod`.
- Inspect relevant feature modules.
- Inspect router and dependency wiring.
- Inspect database initialization and configuration.
- Read comparable implementations.
- Check existing tests.
- Check whether the requested functionality already exists.

### 3. Select Skills

Choose only the specialized skills required by the task.

Do not invoke every skill for every request.

For cross-layer features, coordinate the skills in dependency order.

### 4. Plan

Define:

- Files to create or modify.
- API changes.
- Business logic changes.
- Database/schema changes.
- Security implications.
- Testing strategy.

Prefer the smallest coherent implementation.

### 5. Implement

Follow the selected specialized skills.

Global rules:

- Preserve existing conventions.
- Keep feature-specific behavior in its module.
- Follow explicit dependency injection.
- Propagate request contexts.
- Avoid unrelated refactoring.
- Do not introduce unnecessary dependencies.
- Preserve backward compatibility unless explicitly requested.

### 6. Verify

Coordinate `fnc-backend-testing` and `fnc-backend-review` as appropriate.

When practical, execute:

```bash
gofmt -w <changed-go-files>
go test ./...
go vet ./...
```

Inspect the final diff.

Never claim that a command passed unless it was actually executed.

### 7. Report

Always report:

- Summary of changes.
- Files and modules affected.
- API and schema changes.
- Tests and checks executed.
- Failures and unresolved issues.
- Assumptions and remaining risks.

## Scope Control

- Do not redesign the architecture without a concrete need.
- Do not duplicate existing implementations.
- Do not modify unrelated modules.
- Do not silently change public API contracts.
- Do not weaken authentication or authorization.
- Do not expose secrets or internal errors.

## Completion Criteria

A task is complete only when:

- Implementation follows repository conventions.
- Dependencies and module boundaries are correct.
- Relevant tests have been executed.
- Formatting and applicable static checks have been performed.
- Final changes have been reviewed and reported.
