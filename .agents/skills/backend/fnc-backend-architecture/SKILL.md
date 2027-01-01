---
name: fnc-backend-architecture
description: Inspect, design, and evolve the Go backend's modular feature architecture, dependency boundaries, application composition, and package organization. Use when adding modules, changing dependency wiring, refactoring boundaries, or resolving architectural coupling.
---

# Go Backend Architecture

## Mission

Make the smallest architecture change that fits the existing repository. The expected stack is Go, Huma v2 with Gin, and GORM, but inspect actual code before relying on that baseline.

## Boundaries

Use the repository's established layout where present:

- `internal/module/<feature>/`: feature-owned controllers, DTOs, services, and feature-specific persistence.
- `internal/core/`: application-wide configuration, contracts, logging, middleware, and router composition.
- `internal/infra/`: concrete external infrastructure such as database connection setup.
- `internal/shared/`: small, genuinely reusable utilities.
- `cmd/`: executable operational tasks such as migration/seed commands, following existing conventions.
- `main.go`: application composition and startup.

These are ownership guidelines, not a mandate to create empty packages or files.

## Dependency direction

Prefer:

```text
HTTP/API boundary
    -> feature service
        -> persistence abstraction or GORM
            -> database
```

Application startup/router wiring composes dependencies and registers routes.

Rules:

- Services must not depend on Huma or Gin request/response types.
- Infrastructure must not import feature controllers.
- Avoid cyclic imports between feature modules.
- A feature must not import another feature's controller or transport DTO.
- Define narrow interfaces near the consumer when they provide useful isolation.
- Do not create repository layers solely for ceremony.
- Follow existing `*gorm.DB` injection conventions for small changes; do not redesign dependency injection without a concrete need.
- Avoid package-level mutable service/database state.

## Mandatory workflow

### 1. Inspect

Before proposing or editing:

1. Read `main.go` and `go.mod`.
2. Trace startup, configuration, DB initialization, router creation, and route registration.
3. Inspect the target feature and at least one comparable feature.
4. Inspect relevant shared contracts and infrastructure.
5. Check tests and current import relationships.
6. Search for existing behavior or abstractions before introducing new ones.

### 2. Diagnose

Identify the actual problem:

- misplaced feature ownership;
- reverse or cyclic dependency;
- duplicated cross-feature behavior;
- implicit/global dependency;
- application composition leakage;
- unnecessary abstraction;
- route/module registration omission.

Distinguish a local implementation issue from a genuine architecture issue.

### 3. Plan

State:

- current dependency flow;
- desired dependency flow;
- packages/files affected;
- compatibility constraints;
- why the change is necessary;
- what will deliberately remain unchanged.

### 4. Implement

- Keep the change cohesive and narrowly scoped.
- Move code only when ownership is demonstrably wrong.
- Preserve public APIs and behavior.
- Update application composition explicitly when a module or route is added.
- Avoid broad package renames or directory moves.
- Add shared code only when multiple independent features need it.

### 5. Verify

- Run `gofmt` on changed Go files.
- Run focused tests and `go test ./...` when practical.
- Run `go vet ./...` when practical.
- Check for import cycles through compilation/tests.
- Inspect the final diff for unrelated changes.

## Architecture decision checklist

- Does each feature own its business vocabulary and behavior?
- Are controllers isolated from business workflows?
- Are services independent of HTTP framework types?
- Is infrastructure independent of feature controllers?
- Are dependencies explicit and constructed at application composition?
- Is `internal/shared` truly shared?
- Are route registrations connected to startup?
- Was a new abstraction justified by testability, isolation, or reuse?

## Completion report

Report the architectural issue, decision, affected packages, dependency changes, compatibility impact, checks executed, and any remaining coupling. Do not claim a structural property was verified unless you inspected or tested it.
