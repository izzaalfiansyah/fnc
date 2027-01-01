---
name: fnc-backend-api
description: Develop and maintain HTTP APIs using the repository's Huma v2 and Gin integration, including controllers, DTOs, validation, operation metadata, route registration, response envelopes, and error mapping.
---

# Go Backend API Development

## Mission

Implement stable, typed HTTP APIs using the project's existing Huma v2 + Gin setup. Do not replace Huma with raw Gin handlers, `net/http` handlers, or another router style unless explicitly requested.

## Mandatory workflow

### 1. Inspect

Before editing:

1. Read `go.mod` and identify the actual Huma/Gin versions and integration.
2. Inspect `internal/core/contract` and `internal/shared/util/api`.
3. Inspect router composition and route registration.
4. Read a comparable controller and its DTO/service calls.
5. Inspect error mapping, response envelopes, validation tags, and API tests.
6. Check whether the endpoint or behavior already exists.

Do not copy illustrative signatures until the actual generic contracts and helper APIs have been read.

### 2. Design the contract

Define:

- HTTP method and resource-oriented path;
- operation summary and tags;
- typed request and response DTOs;
- required fields, formats, lengths, ranges, and dependent-field validation;
- expected success status and response envelope;
- expected client-safe error cases;
- authentication/authorization requirements.

Preserve existing public contracts unless a breaking change is explicitly requested.

### 3. Implement DTOs

- Keep feature transport DTOs in the module's `dto.go` unless local conventions differ.
- Use separate request and response types when responsibilities differ.
- Use Huma-supported schema/validation tags in the style already used.
- Do not expose GORM models directly.
- Do not expose password hashes, internal secrets, or sensitive fields.
- Treat API validation as user feedback; enforce business invariants again in the service.

### 4. Implement controller operations

Controllers should:

- Receive typed input through Huma operation input.
- Pass the incoming `context.Context` to the service.
- Delegate business workflows to the service.
- Translate service errors using established error contracts/helpers.
- Return the standard response envelope.
- Avoid complex database queries and business logic.
- Avoid returning raw internal errors, SQL details, credentials, tokens, or stack traces.

Use `huma.Register`, `huma.NewGroup`, and operation metadata according to the actual router conventions in the repository.

### 5. Register and integrate routes

- Register the feature route near its controller/module where that is the local convention.
- Connect the feature registration through the actual application router and startup wiring.
- Do not assume a new directory is automatically registered.
- Preserve middleware/group behavior and route prefixes.

### 6. Verify

- Add/update controller or API tests for success, validation, and error mapping.
- Verify response envelope and status codes.
- Verify internal errors are not exposed.
- Run focused tests, then `go test ./...` when practical.
- Run `gofmt` and `go vet ./...` when practical.
- Inspect generated OpenAPI/schema behavior if the project has a convention for doing so.

## API design rules

- Use explicit HTTP methods and stable, resource-oriented paths.
- Use typed DTOs and clear operation metadata.
- Keep response formats consistent across endpoints.
- Do not silently rename fields, change status codes, or change envelope shapes.
- Do not make controllers inspect database error strings.
- Avoid account-enumeration leaks in authentication-related responses.
- Pass request context through all request-driven I/O.

## Completion report

List routes/methods added or changed, DTOs, validation rules, response/error behavior, route wiring, tests/checks run, and compatibility impact. State explicitly if there were no schema changes.
