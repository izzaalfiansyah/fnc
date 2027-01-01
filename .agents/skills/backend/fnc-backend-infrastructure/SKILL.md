---
name: fnc-backend-infrastructure
description: Develop and maintain cross-cutting Go backend infrastructure such as configuration, logging, middleware, router composition, database bootstrap, shared utilities, and application startup.
---

# Go Backend Infrastructure

## Mission

Implement cross-cutting application infrastructure without moving feature-specific business behavior into core or infrastructure packages.

## Ownership boundaries

- `internal/core/`: config, contracts, logger, middleware, router composition.
- `internal/infra/`: concrete external integrations such as DB connection setup.
- `internal/shared/`: genuinely reusable utilities independent of one feature.
- `main.go`: application composition and lifecycle.
- `cmd/`: operational executable entry points following repository conventions.

Inspect actual package layout before creating or moving files.

## Mandatory workflow

### 1. Inspect

- Read `main.go` and `go.mod`.
- Trace application startup and shutdown.
- Inspect configuration loading and `.env.example`.
- Inspect logger initialization and conventions.
- Inspect middleware ordering and router composition.
- Inspect DB initialization and lifecycle.
- Read a comparable infrastructure implementation and related tests.
- Check whether an equivalent utility or middleware already exists.

### 2. Classify the concern

Before implementation, decide whether it is:

- cross-cutting application infrastructure;
- concrete external integration;
- feature-specific behavior;
- reusable utility.

Do not place business rules in `internal/core`. Do not place HTTP endpoint behavior in `internal/infra`. Do not promote feature-local helpers into `internal/shared` without real cross-feature use.

### 3. Design

Identify:

- initialization order and dependencies;
- configuration keys, defaults, and validation;
- lifecycle/cleanup requirements;
- middleware ordering and scope;
- logging fields and sensitive-data exclusions;
- failure behavior at startup;
- test strategy.

Avoid package-level mutable state. Prefer explicit constructors and dependency wiring consistent with the repository.

### 4. Implement

Configuration:
- Read through the established config mechanism.
- Keep defaults explicit and safe.
- Document required variable names and safe example values in `.env.example`.
- Never commit or log real secrets.

Logging:
- Use `internal/core/logger`.
- Do not introduce a second logging library without a concrete need.
- Avoid credentials, tokens, passwords, and sensitive personal data in logs.

Middleware:
- Keep middleware cross-cutting (recovery, request IDs, CORS, authentication, etc.).
- Wire through the established router.
- Preserve ordering and existing behavior.
- Keep feature-specific workflows out of middleware.

Router/bootstrap:
- Compose dependencies explicitly.
- Register feature routes through the existing flow.
- Handle startup errors and resource cleanup according to current lifecycle policy.
- Do not silently change public route behavior.

### 5. Test and verify

Add tests for configuration parsing/defaults, middleware behavior, lifecycle, and router wiring as relevant. Use isolated dependencies where practical.

Run focused tests, `go test ./...`, `go vet ./...`, and `gofmt` when practical. Inspect startup wiring and final diff.

## Completion report

Report infrastructure concern changed, packages/files affected, configuration keys, middleware/router ordering changes, lifecycle implications, tests executed, and any operational follow-up.
