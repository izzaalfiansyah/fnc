---
name: fnc-backend-testing
description: Design, implement, and execute deterministic tests for the Go backend, including service unit tests, Huma API tests, GORM/database tests, integration tests, and regression coverage.
---

# Go Backend Testing

## Mission

Provide focused, deterministic tests that verify changed behavior and protect existing contracts. Follow the repository's existing testing dependencies and patterns; do not add a large framework without a concrete need.

## Mandatory workflow

### 1. Inspect

Before writing tests:

1. Inspect existing `_test.go` files and test naming conventions.
2. Inspect `go.mod` for current test libraries.
3. Inspect constructors and dependency injection points.
4. Inspect test DB setup, fixtures, cleanup, and environment assumptions.
5. Identify the behavior changed and existing coverage.
6. Check whether tests can run without local developer or production services.

### 2. Build a test plan

Select appropriate levels:

- service unit tests for business rules;
- controller/API tests for validation, response envelopes, and error mapping;
- persistence tests for GORM behavior and constraints;
- integration tests for wiring across layers;
- regression tests for previously failing behavior.

Prioritize observable behavior and meaningful edge cases over implementation-detail assertions.

### 3. Implement service tests

Cover, as relevant:

- successful use case;
- invalid input/state;
- not found;
- duplicate/conflict;
- authorization/ownership;
- persistence failure;
- transaction atomicity.

Prefer deterministic dependencies and controlled persistence abstractions. Avoid tests coupled to private implementation details.

### 4. Implement API/controller tests

Cover, as relevant:

- successful request and response envelope;
- required-field and schema validation failures;
- expected status codes;
- service error mapping;
- authentication/authorization behavior;
- absence of internal errors, SQL details, credentials, or sensitive fields.

Use the project's Huma/Gin test setup rather than creating a parallel HTTP stack.

### 5. Implement database tests

- Use an isolated test database or controlled test persistence setup consistent with the repository.
- Never depend on a developer's local database or production data.
- Clean up test data.
- Isolate tests from each other.
- Test constraints, not-found behavior, explicit updates, associations, and transactions where relevant.
- Avoid brittle assertions on generated SQL unless SQL shape itself is the requirement.

If no database test pattern exists, propose a minimal approach consistent with current dependencies before adding a framework.

### 6. Execute tests

Run focused tests first, for example:

```bash
go test ./internal/module/<feature>/...
```

Then run broader checks when practical:

```bash
go test ./...
go vet ./...
```

Run `gofmt` on changed Go files. Capture actual command outcomes. If a test cannot run because a service or environment variable is unavailable, report that limitation rather than implying success.

### 7. Evaluate coverage quality

Ask:

- Do tests fail when the behavior is broken?
- Are important edge cases represented?
- Are tests deterministic and isolated?
- Are test fixtures safe and non-sensitive?
- Do tests verify public response contracts?
- Are failures actionable?

Do not weaken production checks or assertions merely to make tests pass.

## Completion report

List tests added/changed, behaviors covered, exact commands executed and results, skipped tests and reasons, and remaining coverage gaps.
