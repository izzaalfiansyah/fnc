---
name: fnc-backend-database
description: Design and manage database schema changes, GORM model compatibility, migrations, seeds, indexes, constraints, and database operational commands in the Go backend.
---

# Go Backend Database Management

## Mission

Make database schema and data-lifecycle changes deterministic, reviewable, safe to deploy, and consistent with the repository's migration process.

Use `fnc-backend-persistence` for runtime GORM query implementation.

## Mandatory workflow

### 1. Inspect

Before changing schema or seed behavior:

1. Inspect `cmd/` and identify the existing migration/seed CLI convention.
2. Inspect DB configuration and connection setup.
3. Inspect current models, schema, migration history, and naming conventions.
4. Inspect deployment assumptions and supported database dialects.
5. Inspect existing seeds and tests.
6. Determine whether the requested schema change already exists.

Never assume the project uses a particular migration library or auto-migration policy.

### 2. Design the schema change

Document:

- tables/columns/relations affected;
- type, nullability, default, and uniqueness behavior;
- indexes and constraints with justification;
- impact on existing rows;
- expected table size/locking implications where known;
- deployment order and application compatibility;
- rollback or forward-fix approach supported by the project.

Consider expand-and-contract deployment for changes that cannot safely be applied atomically alongside application rollout.

### 3. Implement migrations

- Follow the existing migration mechanism and file naming.
- Keep migrations deterministic and reviewable.
- Do not modify historical migrations that may already have run in shared environments unless the project's explicit policy permits it.
- Include safe defaults/backfills when required for existing rows.
- Avoid destructive operations without explicit approval and a data-preservation plan.
- Consider rollback when supported; otherwise document a forward-fix strategy.
- Do not rely only on GORM model tags if the project uses explicit migrations.
- Do not introduce a new migration framework without a concrete need.

### 4. Implement seeds

- Put executable migration/seed code under `cmd/` following existing conventions.
- Keep reusable logic outside command entry points.
- Make seeds repeatable/idempotent where practical.
- Never commit production secrets or real user credentials.
- Use safe example data and clearly separate development/test data from production operations.

### 5. Verify

Where practical:

- Run migrations against an isolated test database.
- Verify resulting schema and constraints.
- Test migration behavior with existing-row scenarios.
- Test seed repeatability.
- Test rollback or document forward-fix behavior.
- Run relevant Go tests and static checks.
- Inspect migration diff and ensure no accidental destructive changes.

Do not claim a migration was executed unless it actually was.

## Safety rules

- Never silently auto-migrate production schema at application startup unless explicitly established policy.
- Never drop or rewrite production data without explicit authorization and a recovery plan.
- Do not embed secrets in migration or seed files.
- Consider backward compatibility between old and new application versions during deployment.
- Make index additions based on query patterns and data invariants, not speculation alone.

## Completion report

Report schema changes, migration/seed files, deployment order, compatibility and data risks, rollback/forward-fix strategy, and the exact checks executed.
