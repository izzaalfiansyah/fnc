---
name: fnc-frontend-orchestrator
description: "Entry point for any FNC frontend task (SvelteKit, Svelte 5). Use first for building features, pages, admin or auth screens, bug fixes, and refactors in FNC, even if the user names no module. Classifies the task, picks the other fnc-* skills, and orders the work."
---

# FNC Workflow (orchestrator)

Stack: Svelte 5 runes, SvelteKit, shadcn-svelte, Tailwind CSS, lucide-svelte, TanStack Svelte Query and Table, TypeScript. The repo has `bun.lock`.

## Flow

1. **Discover**: `fnc-frontend-discovery` (always).
2. **Plan**: list affected files, chosen modules, and assumptions.
3. **Build**, in this order, only what applies:
   1. `fnc-frontend-routing` (route, layout, load, auth boundary)
   2. `fnc-frontend-data` (API, query, mutation)
   3. `fnc-frontend-ui` (components, runes, styling)
   4. `fnc-frontend-table` (data grid)
   5. `fnc-frontend-form` (input and validation)
4. **Verify**: `fnc-frontend-verify` (always). On failure, return to the owning module, then verify again.

## Routing by task

| Task | Modules (between discovery and verify) |
| --- | --- |
| New admin list page | routing, data, ui, table |
| Create/edit screen | routing, data, ui, form |
| Login/auth screen | routing, data, ui, form |
| Styling or component change | ui |
| API or cache bug | data |
| Refactor | whichever modules own the touched files |

If a listed skill is not installed, say so and apply the ground rules below.

## Ground rules (all modules)

- Follow existing conventions and reuse before creating.
- Do not assume versions, APIs, or backend response shapes; check the repo.
- Keep the change scoped. Preserve routes and user flows unless asked to change them.
- No new dependencies when existing tools suffice. Ask before replacing the API client, state management, or component system.
- Ask one focused question only if ambiguity affects security, data integrity, or route/API behavior. Otherwise assume conservatively and state it.
