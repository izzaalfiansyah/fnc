---
name: fnc-backend-auth-security
description: Implement and review authentication, authorization, JWT handling, password workflows, security middleware, secret handling, and sensitive-data protections in the Go backend.
---

# Go Backend Authentication & Security

## Mission

Preserve or strengthen security behavior while implementing authentication and authorization features. Never weaken security controls to make tests pass.

## Mandatory workflow

### 1. Inspect

Before editing:

1. Inspect `internal/module/auth` and related feature modules.
2. Read auth constants, DTOs, controllers, services, and utilities.
3. Inspect `internal/shared/util/password`.
4. Inspect configured JWT implementation and key/config management.
5. Inspect authentication and authorization middleware.
6. Trace token claims, expiry, token types, refresh semantics, and route protection.
7. Inspect security tests and configuration examples.

Do not invent a new token or password mechanism before understanding the existing implementation.

### 2. Threat and behavior analysis

Identify:

- authentication versus authorization requirements;
- protected resources and ownership rules;
- token type, signature, expiry, and claim validation;
- refresh/access-token separation, if supported;
- account enumeration risks;
- replay/session invalidation concerns where relevant;
- secret storage and rotation assumptions;
- sensitive data exposure in responses, logs, and errors.

Ask one focused question if ambiguity could weaken access control, expose accounts, or invalidate active sessions.

### 3. Design

- Reuse the existing password utility.
- Reuse configured JWT libraries and key management.
- Keep feature-specific auth logic in the auth module unless genuinely cross-cutting.
- Put cross-cutting enforcement in the established middleware/service boundary.
- Keep service logic independent of Huma/Gin types.
- Define generic external error behavior where detailed errors would leak account existence or security state.

### 4. Implement securely

Passwords:
- Hash passwords using the existing shared password implementation.
- Verify passwords through the shared utility.
- Never store or log plaintext passwords or password hashes.
- Never implement a custom password algorithm.

Tokens:
- Never hardcode signing secrets.
- Validate token signature, type, expiry, and relevant claims.
- Keep access and refresh semantics separate if the project supports both.
- Do not log raw tokens or authorization headers.
- Use constant-time comparison for secrets where applicable, preferably vetted standard/library functions.

Authorization:
- Authentication does not imply authorization.
- Enforce roles, permissions, ownership, and resource scope at the correct boundary.
- Fail closed when required authorization context is absent.
- Do not bypass middleware or service checks for convenience.

General:
- Do not expose credentials, tokens, password hashes, or internal security details.
- Keep secrets and personal data out of logs.
- Read configuration through the established config mechanism.
- Document required environment variable names with safe example values in `.env.example`; never copy real `.env` values.

### 5. Test

Cover relevant cases:

- valid and invalid credentials;
- expired, malformed, wrong-signature, or wrong-type tokens;
- missing required claims;
- unauthorized and forbidden access;
- resource ownership boundaries;
- generic failure responses and absence of sensitive fields;
- password hashing/verification through the existing utility;
- refresh/access behavior if supported.

Tests must not weaken security or use real secrets.

### 6. Verify

Run focused auth/security tests, broader tests when practical, `gofmt`, and `go vet ./...` when practical. Inspect configuration changes and final diff for secret leakage.

## Completion report

Report security behavior changed, affected auth/middleware/config files, token/session compatibility, authorization rules, tests executed, and remaining threat assumptions. Never claim a security guarantee beyond what was actually inspected and tested.
