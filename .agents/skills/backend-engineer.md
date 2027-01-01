---
name: fnc-backend-engineer
description: Develop and maintain this Go backend using the repository's modular feature-based architecture, Huma with Gin, and GORM. Use when adding or changing API endpoints, modules, services, DTOs, persistence, authentication, middleware, migrations, seeds, or shared infrastructure.
---

# Go Modular Feature-Based Backend Skill

## Mission

Work within the existing Go backend architecture. Prefer small, cohesive, maintainable changes that follow established repository conventions over introducing a new architecture or framework.

The project stack is:

- Go
- Huma v2 integrated with Gin (`github.com/danielgtaylor/huma/v2`)
- GORM (`gorm.io/gorm`)

The visible repository layout is:

```text
.
├── cmd/
├── internal/
│   ├── core/
│   │   ├── config/
│   │   ├── contract/
│   │   ├── logger/
│   │   ├── middleware/
│   │   └── router/
│   ├── infra/
│   │   └── db/
│   ├── module/
│   │   ├── auth/
│   │   │   ├── constant.go
│   │   │   ├── controller.go
│   │   │   ├── dto.go
│   │   │   ├── service.go
│   │   │   └── util.go
│   │   ├── health/
│   │   └── <feature-name>/
│   │       ├── controller.go
│   │       ├── dto.go
│   │       └── service.go
│   └── shared/
│       └── util/
│           ├── api/
│           ├── password/
│           └── lifespan.go
├── tmp/
├── .air.toml
├── .env
├── .env.example
├── .gitignore
├── Makefile
├── go.mod
├── go.sum
└── main.go
```

This is the observed baseline, not permission to assume that every project file or implementation detail is shown. Inspect the actual repository before making changes.

## 1. Mandatory workflow

Before editing:

1. Inspect `main.go`, `go.mod`, the target module, related modules, router registration, configuration, database setup, and any existing tests.
2. Read at least one comparable implementation (controller, DTO, service, and model/repository if present).
3. Trace the existing dependency flow from application startup (`main.go`) to route registration and database access.
4. Identify naming, error-response, validation, logging, and transaction conventions already used.
5. Check whether the requested behavior already exists. Extend it instead of duplicating it.
6. State any important assumptions when repository evidence is incomplete.

While editing:

- Make the smallest coherent change.
- Keep the feature's implementation inside its module unless it is genuinely reusable infrastructure.
- Do not silently change public API contracts, database schema, authentication behavior, or response formats.
- Do not add a dependency or abstraction without a concrete need.
- Do not refactor unrelated code.

After editing:

1. Run `gofmt` on changed Go files.
2. Run focused tests, then `go test ./...` when practical.
3. Run `go vet ./...` when practical.
4. Check compilation and inspect the final diff.
5. Report commands run, results, and any checks that could not be run.

## 2. Architecture boundaries

### `internal/module/<feature>/` — feature ownership

Each business feature belongs in its own module, for example `internal/module/auth` or `internal/module/health`.

Keep feature-specific concerns together:

- `controller.go`: HTTP/API boundary and Huma operation registration.
- `dto.go`: request and response DTOs, plus validation/schema metadata where appropriate.
- `service.go`: business rules and orchestration.
- `constant.go`: feature-specific constants.
- `util.go`: feature-local helpers only.

These filenames are the current convention, not a requirement to create empty files. Add a file only when it has a clear purpose. If a feature grows, additional cohesive files (for example `model.go` or `repository.go`) may be introduced consistently with the repository.

A feature module should own its business behavior. Avoid importing one feature's controller or DTO types into another feature. If features need to communicate, prefer a narrow service-level interface or a shared domain contract, following existing dependency conventions.

### `internal/core/` — application-wide framework concerns

Use `internal/core/` for cross-cutting application infrastructure such as:

- configuration
- API contracts
- logging
- middleware
- router composition

Do not place feature-specific business rules in `internal/core/`.

### `internal/infra/` — external infrastructure

Use `internal/infra/` for concrete infrastructure integrations, such as database connection setup and shared persistence infrastructure.

Do not put HTTP endpoint behavior or feature business rules here.

### `internal/shared/` — genuinely reusable utilities

Use `internal/shared/` only for code reused across independent features and not owned by one feature.

Before adding a helper to `internal/shared/`, ask:

- Is it used by more than one feature, or is there a clear cross-feature use?
- Is it independent of a single feature's business vocabulary?
- Can it remain small and stable?

If not, keep it inside the feature.

### `cmd/` — executable tasks

Use `cmd/` for executable entry points and operational commands (for example database migration and seeding if present). Keep reusable logic outside command entry points so it can be tested and reused.

## 3. Dependency direction

Prefer this flow:

```text
HTTP request
    |
    v
internal/module/<feature>/controller.go
    |
    v
internal/module/<feature>/service.go
    |
    v
persistence / infra interfaces and implementations
    |
    v
GORM + database
```

Application composition (`main.go` and router wiring) should wire dependencies and register feature routes. Keep dependencies explicit.

Rules:

- Controllers must not contain business workflows or complex database queries.
- Services must not depend on Huma or Gin request/response types.
- Infrastructure must not import feature controllers.
- Avoid cyclic imports between feature modules.
- Avoid package-level mutable service/database state.
- Prefer constructor-based dependency injection when consistent with the existing application wiring.
- Do not invent a repository layer solely for ceremony. Introduce one when it provides useful isolation, query reuse, or testability.
- If the existing project passes `*gorm.DB` directly to services, follow that convention for a small change; do not perform a broad dependency redesign without approval.

## 4. Huma + Gin API conventions

Use the project's existing Huma v2 and Gin integration. Do not replace Huma with Gin handlers, `net/http` handlers, or another router style unless explicitly requested.

### Controller responsibilities

A controller should:

- Receive typed request data through Huma operation input.
- Call the feature service.
- Translate service errors into the project's established HTTP error format.
- Return the project's standard response envelope.
- Avoid embedding business logic.

The visible project example uses a typed Huma handler shaped like:

```go
func (controller *AuthController) Login(
    ctx context.Context,
    req *contract.Request[LoginParams],
) (*contract.Response[contract.ResponseSuccess[AuthResponse]], error) {
    // Delegate to service, translate error, return standard response.
}
```

Use the actual generic contracts and helper signatures defined in `internal/core/contract` and `internal/shared/util/api`. The example is illustrative; inspect those definitions before copying it.

### Route registration

The visible convention registers operations with `huma.Register` and groups routes using `huma.NewGroup`, with operation metadata such as:

- `Method`
- `Path`
- `Summary`
- `Tags`

Follow the actual router and registration pattern in `internal/core/router`. Keep route registration close to its feature, then connect it through the existing application router.

### API rules

- Use explicit HTTP methods and stable, resource-oriented paths.
- Use typed request and response DTOs.
- Add clear summaries and tags for API documentation.
- Validate input at the API boundary and enforce business invariants in the service as well.
- Use the shared response helpers and error contracts rather than inventing a new envelope.
- Do not expose database models directly as API responses.
- Do not return raw internal errors, SQL details, credentials, tokens, or stack traces to clients.
- Preserve existing status-code and error-mapping conventions.
- Pass the incoming `context.Context` down to service and database operations.

## 5. DTO and validation rules

- Keep transport DTOs in the feature's `dto.go` unless the established project convention says otherwise.
- Give request and response types clear names, such as `LoginParams` and `AuthResponse`.
- Use Huma-supported schema/validation tags in the style already used by the project.
- Validate required fields, lengths, formats, ranges, and mutually dependent fields.
- Treat API validation as user feedback, not as a replacement for service-level business validation.
- Do not reuse a request DTO as a response DTO when their responsibilities differ.
- Do not include password hashes, internal IDs, or sensitive fields in responses unless explicitly required and safe.
- Avoid adding fields to a public response without considering compatibility.

## 6. Service and error-handling rules

Services own business behavior and should be testable without an HTTP server.

- Keep service methods focused on one use case.
- Accept `context.Context` as the first argument when the operation performs I/O or needs cancellation/deadlines.
- Return meaningful errors; wrap lower-level errors with context using `%w` where useful.
- Use stable, typed or sentinel errors where callers need to distinguish cases.
- Do not make controllers inspect database-specific error strings.
- Do not swallow errors.
- Do not log and return the same error at every layer. Log once at the appropriate boundary with useful context.
- Avoid returning different externally visible messages for sensitive authentication failures when that would enable account enumeration.
- Keep secrets and personal data out of logs.

If existing service method signatures do not accept a context, follow local conventions for a narrowly scoped change, but do not use `context.Background()` as a substitute for the incoming request context in request-driven work.

## 7. GORM and database rules

Use the configured GORM connection from `internal/infra/db` or the existing dependency wiring. Do not open a new database connection inside a controller or service method.

- Use the request/service context with GORM, for example `db.WithContext(ctx)`.
- Check and handle every GORM error.
- Distinguish `gorm.ErrRecordNotFound` from unexpected database failures.
- Avoid leaking SQL errors to API clients.
- Select only required columns when appropriate.
- Avoid N+1 queries; use suitable preloading or explicit query strategies.
- Use parameterized GORM conditions. Never concatenate user input into raw SQL.
- Use transactions for multi-step writes that must succeed or fail together.
- Keep transaction boundaries in the service/use-case layer.
- Do not perform external network calls while holding a database transaction open unless there is a compelling, documented reason.
- Add indexes and constraints where justified by query patterns and data invariants.
- Be deliberate about soft deletes, uniqueness, nullability, and timestamps.
- Do not use `Save` or broad updates when they could unintentionally overwrite fields; choose explicit update semantics.
- Do not silently auto-migrate production schema at application startup unless that is already an explicit project policy.

### Migrations and seeds

- Put migration and seed executable code under `cmd/` following the repository's existing CLI/migration convention; inspect `cmd/` before creating files.
- Migrations should be deterministic, reviewable, and safe to run according to the project's migration process.
- Consider rollback or forward-fix strategy where supported.
- Seeds should be repeatable/idempotent where practical.
- Never put production secrets or real user credentials in seed files.
- Do not change schema only through GORM model tags if the project uses explicit migrations.

## 8. Authentication and security

The visible `internal/module/auth` includes `constant.go`, `controller.go`, `dto.go`, `service.go`, and `util.go`; keep authentication logic within that feature unless a concern is truly cross-cutting.

- Hash passwords using the existing `internal/shared/util/password` implementation. Never store plaintext passwords.
- Verify passwords using the shared password utility; do not write a custom password algorithm.
- Use the configured JWT implementation and key management. Do not hardcode signing secrets.
- Validate token type, signature, expiry, and relevant claims.
- Keep access-token and refresh-token semantics separate if the project supports both.
- Do not log passwords, authorization headers, raw tokens, or password hashes.
- Return generic authentication failure messages where appropriate.
- Apply authorization checks in the appropriate middleware/service boundary; authentication alone does not imply authorization.
- Use constant-time comparison for secrets where applicable, preferably through vetted standard/library functions.
- Do not weaken password, token, or authorization checks to make tests pass.

For request-scoped operations, propagate the request context. Avoid `context.Background()` inside a service to query the database when a caller context is available.

## 9. Configuration, logging, and middleware

- Read configuration through `internal/core/config` and the established configuration mechanism.
- Use `.env.example` to document required environment variable names and safe example values.
- Never commit real secrets or copy `.env` values into source code, tests, logs, or documentation.
- Keep defaults explicit and safe.
- Use `internal/core/logger` rather than introducing a second logging library.
- Add middleware through `internal/core/middleware` and wire it through `internal/core/router`.
- Middleware should be cross-cutting (authentication, recovery, request IDs, CORS, etc.), not a place for feature-specific workflows.
- Ensure errors and panics are handled according to the application's established policy.

## 10. Go coding standards

- Follow idiomatic Go and the repository's formatting and naming conventions.
- Run `gofmt`; do not manually align code.
- Keep packages cohesive and avoid vague package names.
- Prefer small interfaces defined near the consumer when an abstraction is needed.
- Accept interfaces and return concrete types unless local conventions or API design justify otherwise.
- Avoid unnecessary getters, setters, wrappers, and one-method abstractions.
- Avoid global mutable state.
- Handle errors explicitly; do not use `_` to discard meaningful errors.
- Use `errors.Is` / `errors.As` for error inspection.
- Avoid `panic` for normal application errors.
- Do not create goroutines without a clear lifecycle, cancellation, and error-handling strategy.
- Avoid premature concurrency and premature optimization.
- Add comments for exported identifiers and non-obvious behavior.
- Keep functions short enough to understand, but do not split code into meaningless fragments.

## 11. Testing expectations

Add or update tests for behavior changed.

### Service tests

- Test business rules and edge cases.
- Prefer deterministic tests.
- Use a test database or controlled persistence abstraction consistent with the project.
- Cover not-found, duplicate/conflict, invalid input, and unexpected persistence errors where relevant.

### Controller/API tests

- Test successful responses and error mapping.
- Test validation failures and relevant status codes.
- Verify response envelopes and avoid exposing internal error details.

### Database tests

- Test transaction behavior and important constraints where practical.
- Do not make tests depend on a developer's local database or production data.
- Clean up test data and isolate tests.

Do not claim tests passed unless they were actually executed. If the repository has no test pattern yet, propose a minimal one consistent with the current dependencies rather than adding a large testing framework by default.

## 12. Adding a new feature: recommended sequence

For a new feature named `<feature>`:

1. Inspect a comparable existing feature module (such as `internal/module/auth` or `internal/module/health`).
2. Create `internal/module/<feature>/` and only the files needed.
3. Define request/response DTOs and validation.
4. Implement the use case in the service.
5. Add persistence/model code in the location consistent with existing database ownership.
6. Implement Huma controller operations using the shared contracts.
7. Register routes through the existing feature/router registration flow (`internal/core/router` and `main.go`).
8. Add migrations under the existing migration mechanism if schema changes are required.
9. Add tests for service and API behavior.
10. Format, test, vet, and inspect the diff.

Do not assume that creating a folder automatically registers it. Trace and update the actual route/module wiring.

## 13. Change-scope and compatibility rules

- Preserve existing public endpoints and response formats unless the task explicitly requests a breaking change.
- For schema changes, consider existing rows, defaults, nullability, indexes, and deployment order.
- For auth changes, consider existing tokens and active sessions.
- Do not rename packages, move directories, or introduce a new architectural layer as part of an unrelated feature.
- If a requested implementation conflicts with the established architecture, explain the conflict and offer the smallest compatible approach.
- If requirements are ambiguous, ask one focused question when the ambiguity affects data integrity, security, or public API behavior. Otherwise make a conservative assumption and state it.

## 14. Completion report

At the end of a coding task, report:

- What changed and why.
- Which files/modules were affected.
- Any API or schema changes.
- Tests and checks actually executed, including failures.
- Remaining risks, assumptions, or follow-up work.

Never claim that code was run, tested, or verified when it was not.

## 15. Final checklist

Before considering work complete, verify:

- [ ] The change is located in the correct feature/module under `internal/module/`.
- [ ] Controllers only handle HTTP/API concerns.
- [ ] Business logic lives in services.
- [ ] Huma and Gin integration follows existing project conventions.
- [ ] Shared response and error contracts are reused.
- [ ] Request context is propagated to I/O.
- [ ] GORM errors and transactions are handled correctly.
- [ ] No secrets or sensitive data are exposed.
- [ ] DTOs do not leak persistence models or sensitive fields.
- [ ] Migrations/seeds follow the existing process and are safe.
- [ ] Tests cover the changed behavior.
- [ ] `gofmt` and relevant tests/checks have been run.
- [ ] The final diff contains no unrelated changes.
