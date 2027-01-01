---
name: fnc-backend-persistence
description: Implement and maintain Go GORM persistence behavior, including models, query patterns, associations, transactions, context propagation, and database error handling.
---

# Go Backend Persistence

## Mission

Implement safe, efficient, and maintainable GORM persistence using the configured database connection and the repository's existing ownership conventions.

This skill covers runtime persistence behavior. Use `fnc-backend-database` for migration, seed, and schema lifecycle work.

## Mandatory workflow

### 1. Inspect

Before editing:

1. Inspect database initialization and dependency wiring under the existing infrastructure.
2. Read relevant models and existing GORM query patterns.
3. Inspect soft-delete, timestamp, naming, and association conventions.
4. Inspect service ownership and transaction conventions.
5. Read relevant database tests.
6. Check whether a suitable query or model already exists.

### 2. Design persistence behavior

Determine:

- model ownership and fields;
- required columns and associations;
- read/write semantics;
- not-found and uniqueness behavior;
- expected query volume and likely N+1 risks;
- transaction boundary;
- context propagation;
- schema/migration implications.

Do not introduce a repository layer solely for ceremony. Add one when it provides useful isolation, query reuse, or testability.

### 3. Implement models and queries

- Use the configured GORM connection; never open a new connection inside a controller or service method.
- Use `db.WithContext(ctx)` for request/service operations.
- Check every GORM error.
- Distinguish `gorm.ErrRecordNotFound` from unexpected failures.
- Use parameterized GORM conditions.
- Never concatenate user input into raw SQL.
- Select only needed columns when appropriate.
- Use preload or explicit query strategies to avoid N+1 queries.
- Prefer explicit update semantics over `Save` or broad updates that may overwrite unrelated fields.
- Be deliberate about soft deletes, uniqueness, nullability, and timestamps.
- Keep transaction boundaries in the service/use-case layer unless local conventions clearly place them elsewhere.
- Do not leak SQL errors to API clients.

### 4. Handle transactions

Use a transaction when multiple writes must succeed or fail together.

- Keep the transaction scope narrow.
- Propagate context.
- Check transaction errors.
- Ensure rollback behavior is covered by tests.
- Avoid external network calls while a transaction is open unless essential and documented.

### 5. Test persistence behavior

Where practical, test:

- create/read/update/delete semantics;
- not-found behavior;
- uniqueness and constraint behavior;
- explicit update field selection;
- association/preload behavior;
- transaction atomicity and rollback;
- unexpected DB failures.

Use an isolated test database or established controlled persistence abstraction. Never make tests depend on local developer or production data.

### 6. Verify

Run focused tests and broader tests when practical. Run `gofmt`, `go test ./...`, and `go vet ./...` as appropriate. Review generated SQL/query behavior where useful and inspect the final diff.

## Boundaries

- Runtime persistence code belongs with its feature when feature-specific.
- Concrete DB connection setup belongs in infrastructure.
- Schema lifecycle belongs to the project's migration mechanism.
- Do not silently change production schema through startup auto-migration unless that is established project policy.
- Do not expose persistence models as API response DTOs.

## Completion report

Report models/queries changed, query and transaction behavior, migration dependency, tests executed, and any performance or compatibility considerations.
