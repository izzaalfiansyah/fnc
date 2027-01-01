---
name: fnc-frontend-discovery
description: "Inspect the FNC repository before editing. Use at the start of every FNC frontend task, and whenever unsure where code belongs, which versions are installed, or which existing pattern to follow."
---

# FNC Discovery

## Steps

1. Read `package.json` (versions, scripts), `bun.lock`, `tsconfig.json`, `vite.config.ts`, `components.json`, and SvelteKit config.
2. Read the target route, parent layouts, and nearby components.
3. Search for existing patterns: forms, dialogs, notifications, loading states, API calls, tables, authentication.
4. Determine how data is loaded: `load` function, TanStack Query, or an API client abstraction.
5. Inspect `src/core/` before assigning it any responsibility.

## Folder ownership

- `src/routes/`: URLs and page composition. Groups include `(auth)` and `admin/`.
- `src/lib/components/{admin,auth}/`: feature UI.
- `src/lib/components/shared/`: genuinely reused, app-wide components.
- `src/lib/components/ui/`: shadcn-svelte primitives; no business logic.
- `src/lib/context/`: narrowly scoped typed context, not a global store.
- `src/lib/hooks/`: reusable reactive logic.
- `src/core/`: existing infrastructure; do not create a parallel layer.
- `src/lib/utils.ts`, `index.ts`: generic utilities and useful exports only; avoid cycles.
- `src/lib/assets/`: build-processed assets. `static/`: served by path.

This layout came from a screenshot. The actual repo wins if it differs.

## Output

A short note: relevant files, patterns to reuse, installed versions, data-fetching approach, unknowns. Next: the build modules chosen in `fnc-frontend-workflow`.
