---
name: fnc-frontend-table
description: "TanStack Svelte Table data grids in FNC. Use for tables with sorting, filtering, pagination, row selection, column visibility or row actions, including server-side tables."
---

# FNC Table

## Steps

1. Confirm a data grid is needed; a static table uses plain shadcn-svelte table markup.
2. Inspect the installed `@tanstack/svelte-table` version and existing tables. Check that its Svelte adapter supports the installed Svelte version.
3. Define typed columns near the owning feature, with stable row IDs.
4. Choose client or server mode by data size and API capability.
5. Server mode: put sorting, filters, and page in the query key and request (`fnc-frontend-data`), and enable manual modes.
6. Render with shadcn-svelte table components and Svelte render helpers.
7. Add loading, empty, and error states, accessible row actions, and horizontal overflow handling.

## Rules

- Never load unbounded data just to paginate locally.
- Do not copy React Table examples.
- Reset the page index when filters change.

## Gate

Sorting, filtering, pagination, and selection behave correctly. Next: `fnc-frontend-verify`.
