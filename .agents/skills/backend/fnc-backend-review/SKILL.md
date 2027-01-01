---
name: fnc-backend-review
description: Review Go backend changes for correctness, architecture, security, API/schema compatibility, maintainability, and verification. Use before completing backend coding tasks or when asked to audit a change.
---

# Go Backend Code Review & Verification

## Mission

Find actionable defects and compatibility risks in the actual diff. Review evidence, not assumptions. Do not silently rewrite unrelated code during a review.

## Mandatory workflow

### 1. Establish review scope

- Inspect `git status` and the complete diff.
- Identify requested behavior and affected modules.
- Read surrounding code and comparable implementations.
- Inspect `go.mod` and relevant configuration when dependencies or startup are affected.
- Distinguish pre-existing issues from regressions introduced by the change.

If no diff is available, state that a change-specific review cannot be completed and perform only the requested static inspection.

### 2. Review architecture and correctness

Check:

- feature ownership and package boundaries;
- dependency direction and import cycles;
- controller/service separation;
- explicit dependency wiring;
- route registration and startup integration;
- request context propagation;
- business invariants and edge cases;
- error wrapping and handling;
- transaction boundaries and partial-write risks;
- GORM query correctness and N+1 risks;
- nil handling, concurrency, and lifecycle concerns.

### 3. Review API and compatibility

Check:

- HTTP method/path stability;
- request/response DTO compatibility;
- response envelope and status codes;
- validation behavior;
- OpenAPI/schema changes where relevant;
- authentication and authorization behavior;
- database migration compatibility with existing rows and deployment order.

Call out breaking changes explicitly. Do not label an intentional, approved breaking change as a defect.

### 4. Review security

Check:

- plaintext passwords or custom password algorithms;
- JWT signature/type/expiry/claims validation;
- authorization and ownership enforcement;
- secret hardcoding or leakage;
- sensitive values in logs/errors/responses;
- unsafe raw SQL or user-input concatenation;
- overly broad updates or destructive migrations;
- account enumeration risks.

Never suggest weakening security controls to make implementation or tests easier.

### 5. Verify mechanically

When practical, run:

```bash
gofmt -w <changed-go-files>
go test ./...
go vet ./...
```

Run focused tests before the full suite when useful. Inspect command output and final diff. Do not claim checks passed if they were not run. Do not modify files during review unless the user requested fixes; if fixes are requested, make the smallest targeted changes and rerun relevant checks.

### 6. Report findings

Prioritize findings:

- **Critical**: exploitable security issue, data loss, or severe production failure.
- **High**: major correctness, authorization, data integrity, or compatibility defect.
- **Medium**: likely bug or meaningful maintainability/performance issue.
- **Low**: minor issue or improvement.

For each finding include:

- severity;
- file and line/location when available;
- concrete scenario;
- impact;
- recommended correction.

Do not invent findings to fill a category. If no findings are identified, state the scope and checks that support that conclusion, while noting any unverified areas.

## Final verification checklist

- [ ] Changed files are in appropriate modules.
- [ ] Controllers contain only API concerns.
- [ ] Business rules live in services.
- [ ] Huma/Gin conventions are preserved.
- [ ] Shared response/error contracts are reused.
- [ ] Context reaches I/O operations.
- [ ] GORM errors and transactions are handled.
- [ ] No secrets or sensitive data are exposed.
- [ ] DTOs do not leak persistence models.
- [ ] Migrations/seeds follow project process.
- [ ] Tests cover changed behavior.
- [ ] Formatting, tests, and vet were run where practical.
- [ ] Final diff contains no unrelated changes.

## Completion report

Provide prioritized findings first, then positive observations, files reviewed, commands actually executed and results, limitations, and unresolved risks.
