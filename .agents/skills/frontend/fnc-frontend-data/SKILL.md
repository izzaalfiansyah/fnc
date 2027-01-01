---
name: fnc-frontend-data
description: "API integration, TanStack Svelte Query, mutations, caching and TypeScript contracts in FNC. Use for fetching or saving data, query keys, invalidation, API errors, response types, or stale data and refetch bugs."
---

# FNC Data

## Steps

1. Find the existing API client, shared types, QueryClient provider, and query key conventions.
2. Choose the route's established approach: SvelteKit `load` or TanStack Query. Do not add Query just for consistency.
3. Type requests and responses from existing contracts. No `any`; narrow `unknown`.
4. Write reads as queries with stable keys that include every parameter affecting the result.
5. Write changes as mutations, then invalidate or update the affected cache.
6. Handle pending, error, empty, and success, including non-2xx responses.

## Rules

- Reuse the configured QueryClient; never one per component.
- SSR: one QueryClient per request so user data cannot leak. No browser APIs during server render.
- Set stale time, gc time, retry, and refetch deliberately. Do not retry validation or authorization errors.
- Check the installed version's Svelte API (options and result access differ between versions).
- Do not copy server data into `$state` except for editing or optimistic updates.
- Keep base URLs and error parsing centralized; no scattered raw `fetch`.
- Never trust client-supplied roles, IDs, prices, or permissions. No personal data in keys, URLs, or logs.

## Gate

All four states handled and cache correct after writes. Next: `fnc-frontend-ui`, `fnc-frontend-table`, or `fnc-frontend-form`.
