---
name: fnc-frontend-routing
description: "SvelteKit routes, layouts, load functions, form actions, route guards and server/client boundaries in FNC. Use when adding or changing pages, URLs, +page/+layout files, authentication access, environment variables, or server-only code."
---

# FNC Routing and Server Boundaries

## Steps

1. Decide the URL and location. Route groups like `(auth)` add no URL segment.
2. Keep `+page.svelte` for composition; `+layout.svelte` for shared layout and context.
3. Add load files only when needed:
   - `+page.server.ts` / `+layout.server.ts`: secrets, server-only data, trusted authorization.
   - `+page.ts` / `+layout.ts`: code safe on both server and browser.
4. Enforce access on the server or API. Hiding a route in the client is not authorization.
5. Return correct status codes and handle errors in load functions and actions.
6. Cover loading, empty, error, and success states.

## Rules

- `$env/*/private` only in server-only modules. Public variables only for values safe to expose.
- Never import server-only modules into components or universal modules.
- No business logic or large UI in route files.
- Prefer server `load` over client fetching when it is simpler.
- Follow the existing auth design; no independent token storage. Do not put sensitive credentials in localStorage without a reviewed requirement.

## Gate

No secret reaches the browser and protected data is checked server-side. Next: `fnc-frontend-data` or `fnc-frontend-ui`.
