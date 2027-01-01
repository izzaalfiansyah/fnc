---
name: fnc-frontend-verify
description: "Quality gate and completion report for FNC frontend work. Use after any FNC code change, or when asked to review, test, audit accessibility, security or performance, or confirm a task is done."
---

# FNC Verify

## Steps

1. Read `package.json` scripts; run the format, check, lint, test, and build scripts that exist (e.g. `bun run check`).
2. Add or update tests for changed behavior using the existing setup: interactions, form states, query/mutation, table behavior, route access.
3. Review the diff:
   - **Accessibility**: keyboard, focus, labels, headings, contrast, not color alone, reduced motion, alt text, dialog focus, async announcements.
   - **Security**: no secrets client-side, no `{@html}` on untrusted content, server-side authorization.
   - **Performance**: no fetch loops or unbounded lists/caches, keyed `{#each}`, cleaned-up listeners, no heavy needless dependencies.
   - **Scope**: no unrelated changes or styling regressions.
4. On failure, return to the owning module, fix, and rerun.

## Report

- What changed and why; affected routes and components.
- API, data, or user-flow changes.
- Accessibility and responsive notes.
- Commands actually run and results.
- Assumptions, risks, follow-ups.

Never claim a command passed unless it was run. State what was not checked.
