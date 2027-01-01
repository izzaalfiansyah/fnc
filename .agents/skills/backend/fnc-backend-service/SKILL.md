---
name: fnc-backend-service
description: Implement and maintain Go feature services, use cases, business rules, orchestration, validation, and stable error semantics independently of HTTP frameworks.
---

# Go Backend Service Development

## Mission

Keep business behavior in focused, testable service methods. Services should not depend on Huma or Gin request/response types.

## Mandatory workflow

### 1. Inspect

- Read the target feature's service, controller, DTOs, and relevant models/repositories.
- Read at least one comparable service.
- Trace how dependencies are constructed and injected.
- Inspect error conventions and existing tests.
- Check whether the requested use case or business rule already exists.

### 2. Define the use case

Identify:

- business outcome and invariants;
- inputs and outputs;
- required persistence operations;
- authorization or ownership rules;
- not-found, conflict, invalid-state, and unexpected failure cases;
- transaction requirements;
- cancellation/deadline requirements.

Keep one service method focused on one use case. Avoid mixing transport concerns into its signature.

### 3. Design dependencies and errors

- Accept `context.Context` first for I/O or cancellation-aware operations.
- Use existing injected dependencies.
- Prefer narrow interfaces defined near the consumer when they provide real testability or isolation.
- Follow local `*gorm.DB` conventions for small changes rather than introducing a repository layer without need.
- Use typed or sentinel errors where callers need to distinguish cases.
- Wrap lower-level errors with `%w` where useful.
- Use `errors.Is` / `errors.As` for inspection.
- Do not make controllers inspect database error strings.

### 4. Implement business behavior

- Keep business rules in the service.
- Enforce invariants even when the API layer validates input.
- Propagate the caller's context to database calls.
- Do not substitute `context.Background()` for a request context.
- Use transactions for multi-step writes that must succeed or fail together.
- Do not hold a DB transaction open during external network calls without a compelling documented reason.
- Do not swallow errors.
- Avoid logging the same error at every layer; log once at the appropriate boundary.
- Keep secrets and personal data out of logs.
- Avoid package-level mutable state.

### 5. Test

Add deterministic tests for:

- successful use case;
- invalid input or invalid state;
- not-found behavior;
- duplicate/conflict behavior;
- authorization/ownership constraints where relevant;
- persistence failures;
- transaction rollback/atomicity where relevant.

Use the repository's existing test DB or persistence abstraction. Do not depend on a developer's local or production database.

### 6. Verify

Run focused service tests, then broader tests when practical. Run `gofmt`, `go test ./...`, and `go vet ./...` as appropriate. Inspect the final diff.

## Service quality checklist

- Does the method represent a clear use case?
- Is business logic outside the controller?
- Is the service independent of Huma/Gin?
- Is request context propagated?
- Are errors meaningful and stable?
- Are all persistence errors handled?
- Are transaction boundaries correct?
- Are sensitive values excluded from logs and returned errors?
- Are tests deterministic and isolated?

## Completion report

Report service methods and rules changed, dependencies, error semantics, transaction behavior, tests executed, and remaining assumptions.
