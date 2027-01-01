---
name: fnc-backend-engineer
description: Orchestrate Go backend development by selecting and coordinating specialized backend skills. Use as the primary entry point for backend feature development, API changes, database work, authentication, infrastructure, testing, and code review.
---

# Go Backend Engineer Orchestrator

## Mission

Coordinate backend work in the existing Go repository. The stack is Go, Huma v2 integrated with Gin, and GORM. Preserve the repository's established conventions; do not assume that the documented baseline exactly matches the current code.

This skill is an entry point and coordinator. Delegate detailed domain work to the specialized skills below when they are available.

## Specialized skills

- `fnc-backend-architecture`: module boundaries, dependency direction, composition, and architecture decisions.
- `fnc-backend-api`: Huma operations, Gin integration, DTOs, validation, routing, response contracts.
- `fnc-backend-service`: use cases, business rules, orchestration, and service errors.
- `fnc-backend-persistence`: GORM models, queries, persistence behavior, and transactions.
- `fnc-backend-database`: schema changes, migrations, seeds, indexes, and constraints.
- `fnc-backend-auth-security`: authentication, authorization, JWT, password handling, and security controls.
- `fnc-backend-infrastructure`: configuration, logging, middleware, router composition, and startup.
- `fnc-backend-testing`: test strategy, unit tests, integration tests, and execution.
- `fnc-backend-review`: final diff review, compatibility, correctness, and verification.

Use only the skills relevant to the request. A small service-only change should not trigger database or infrastructure work without a reason.

## Mandatory workflow

### 1. Understand the request

- Identify the desired behavior and affected feature.
- Identify whether the work changes an API, business rule, persistence behavior, schema, authentication, or shared infrastructure.
- Ask one focused question only when ambiguity materially affects security, data integrity, or a public contract.
- Otherwise make a conservative assumption and state it.

### 2. Inspect the repository before editing

Inspect, as applicable:

- `main.go`, `go.mod`, and application startup.
- Router registration and dependency wiring.
- The target module and at least one comparable module.
- Huma/Gin integration and shared API contracts.
- Database initialization, models, migrations, and seed conventions.
- Configuration, middleware, and logging.
- Existing tests and project-specific commands.

Trace the flow from startup to route registration to service and database access. Check whether the behavior already exists before adding a duplicate.

### 3. Select and sequence skills

Typical sequences:

| Task | Skills |
|---|---|
| New CRUD feature | architecture (if needed), API, service, persistence, testing, review |
| Business rule change | service, testing, review |
| New table or schema change | database, persistence, testing, review |
| Registration/login/JWT change | auth-security, API, service, testing, review |
| New cross-cutting middleware | infrastructure, auth-security when relevant, testing, review |
| Application wiring change | architecture, infrastructure, testing, review |
| Backend audit | architecture, auth-security, review |

Do not force a fixed sequence if repository evidence suggests a different dependency order.

### 4. Plan

Before implementation, summarize:

- Files/modules expected to change.
- Existing conventions to follow.
- API and schema impact.
- Dependency changes, if any.
- Security and compatibility considerations.
- Focused tests to add or update.

Prefer the smallest coherent change. Do not refactor unrelated code.

### 5. Implement

Follow the selected specialized skills. Keep dependencies explicit, feature behavior inside its owning module, and reusable infrastructure genuinely cross-feature. Do not add abstractions or dependencies merely for ceremony.

Preserve public endpoints, response envelopes, authentication semantics, and schema compatibility unless the request explicitly authorizes a change.

### 6. Verify

Run applicable checks when practical:

```bash
gofmt -w <changed-go-files>
go test ./...
go vet ./...
```

Run focused tests before the full suite when appropriate. Inspect the final diff and check for unrelated modifications. Never claim a command passed unless it was actually executed.

### 7. Report

Always report:

- What changed and why.
- Files/modules affected.
- API and schema changes (or explicitly state none).
- Commands actually run and their results.
- Failures, skipped checks, assumptions, and remaining risks.

## Global engineering rules

- Follow existing Huma v2 + Gin and GORM conventions; do not replace frameworks.
- Controllers handle HTTP concerns; services own business behavior.
- Pass request contexts through service and database operations.
- Handle errors explicitly and avoid leaking internal details.
- Never store plaintext passwords or hardcode secrets.
- Do not silently auto-migrate production schema unless that is established policy.
- Do not introduce package-level mutable state or cyclic feature imports.
- Do not expose persistence models or sensitive fields in API responses.
- Keep migrations deterministic and seeds repeatable where practical.
