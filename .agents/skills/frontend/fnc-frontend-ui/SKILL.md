---
name: fnc-frontend-ui
description: "Svelte 5 runes components, shadcn-svelte, Tailwind CSS and Lucide icons in FNC. Use for creating, styling, refactoring or fixing components, dialogs, layouts, responsive design, dark mode and icons."
---

# FNC UI

## Steps

1. Reuse an installed primitive (`components.json` gives the path). If missing, add it with the project's shadcn-svelte CLI workflow and inspect the output.
2. Place the component in its ownership folder. Extract only for real reuse, complexity, or clear responsibility.
3. Type props with `$props()`; add state and derivations.
4. Style with existing tokens and the existing `cn` helper.
5. Check narrow, medium, wide, keyboard, and dark mode (if supported).

## Runes

- `$state` local state; `$state.raw` only when deep reactivity is not wanted.
- `$derived` / `$derived.by` for computed values. Never mirror state with `$effect`.
- `$effect` only to sync with external systems; keep it small, clean up, avoid loops.
- `$bindable` only when two-way binding is truly needed; otherwise callback props.
- Use `onclick`, `onsubmit`, snippets and `{@render}`; no legacy `on:click` in new code.

## shadcn-svelte and Tailwind

- Use the installed Svelte API, not React examples.
- Compose or wrap primitives instead of editing them for one-off needs.
- Use the existing toast system.
- Semantic theme classes over hard-coded colors; avoid arbitrary values and conflicting classes.
- No global CSS or token changes for local problems.

## Icons

Use the installed Lucide package (`lucide-svelte`). Import only what is used, label icon-only buttons, hide decorative icons from assistive tech, no emoji icons.

## Gate

Semantic HTML, visible focus, works by keyboard. Next: `fnc-frontend-table`, `fnc-frontend-form`, or `fnc-frontend-verify`.
