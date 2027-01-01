---
name: fnc-frontend-form
description: "Forms and validation in FNC. Use for login, register, create/edit screens, field errors, submit states, password inputs and form actions."
---

# FNC Form

## Steps

1. Find the installed form and validation libraries and an existing form; do not assume any.
2. Choose submission: form action (`fnc-frontend-routing`) or mutation (`fnc-frontend-data`), matching the project.
3. Build with native semantics, correct input types, and associated labels.
4. Normalize input at one clear boundary.
5. Show field errors and a form-level error; never raw server exceptions.
6. Disable resubmission while pending; keep input after recoverable failures.

## Rules

- Server validation is the source of truth.
- Required, disabled, invalid, and loading states are clear visually and semantically (`aria-invalid`, `aria-describedby`).
- Password inputs for secrets; never log form values.

## Gate

Invalid, pending, server-error, and success paths all work by keyboard. Next: `fnc-frontend-verify`.
