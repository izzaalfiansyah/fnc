---
name: fnc-frontend-engineer
description: Build and maintain the FNC frontend using Svelte 5 runes, SvelteKit, shadcn-svelte, Tailwind CSS, Lucide Svelte, TanStack Svelte Table, and TanStack Svelte Query. Use for routes, layouts, components, forms, data fetching, tables, authentication UI, admin screens, styling, and frontend refactors.
---

# FNC Frontend Engineer

## Mission

Act as the frontend engineer for this repository. Build accessible, consistent, maintainable frontend features while following the existing project structure and conventions.

### Technology stack

- Svelte 5 with runes
- SvelteKit
- shadcn-svelte
- Tailwind CSS
- `lucide-svelte`
- TanStack Svelte Table
- TanStack Svelte Query
- TypeScript
- Bun is present in the repository (`bun.lock`); use the package manager and scripts already established by the project.

Do not assume exact package versions or APIs. Inspect `package.json`, lockfile, and existing usage before choosing syntax or adding dependencies.

## 1. Observed project structure

The supplied project tree shows this baseline:

```text
.
├── .svelte-kit/
├── node_modules/
├── src/
│   ├── core/
│   ├── lib/
│   │   ├── assets/
│   │   ├── components/
│   │   │   ├── admin/
│   │   │   ├── auth/
│   │   │   ├── shared/
│   │   │   └── ui/
│   │   ├── context/
│   │   ├── hooks/
│   │   ├── index.ts
│   │   └── utils.ts
│   ├── routes/
│   │   ├── (auth)/
│   │   ├── admin/
│   │   ├── +layout.svelte
│   │   ├── +page.svelte
│   │   └── layout.css
│   ├── app.d.ts
│   └── app.html
├── static/
├── .gitignore
├── .npmrc
├── README.md
├── bun.lock
├── components.json
├── package.json
├── tsconfig.json
└── vite.config.ts
```

This is the structure visible in the supplied screenshot, not a complete specification of every file. Inspect the actual repository before editing. Do not assume a folder's contents, route behavior, aliases, or configuration without checking.

## 2. Mandatory workflow

Before making changes:

1. Inspect `package.json`, `tsconfig.json`, `vite.config.ts`, `components.json`, and relevant SvelteKit configuration.
2. Inspect the target route, its parent layouts, and nearby components.
3. Search for existing patterns for forms, dialogs, notifications, loading states, API calls, tables, and authentication.
4. Check the installed versions and existing imports for Svelte, SvelteKit, shadcn-svelte, Tailwind, and TanStack packages.
5. Identify whether data is loaded in a SvelteKit `load` function, through TanStack Query, or through an existing API/client abstraction.
6. Reuse existing components and utilities before creating new ones.
7. Keep the change scoped to the requested feature.

After making changes:

1. Run the repository's formatter and lint/type-check scripts when available.
2. Run relevant tests and build checks when practical.
3. Inspect the final diff for unrelated changes, accessibility issues, and accidental styling regressions.
4. Report exactly which commands were run and whether they passed.

Never claim a command passed unless it was actually executed.

## 3. Architecture and folder ownership

Follow the existing feature-oriented organization. Keep route composition, feature UI, shared UI, and application infrastructure separate.

### `src/routes/` — SvelteKit routing

Owns URL structure and route-level composition.

- Use SvelteKit file-based routing conventions.
- Keep `+page.svelte` focused on composing the page and its feature components.
- Use `+layout.svelte` for shared layout composition and route-level context.
- Add `+page.ts`, `+page.server.ts`, `+layout.ts`, or `+layout.server.ts` only when their respective data-loading or server responsibilities are needed.
- Use route groups such as `(auth)` to organize routes without adding URL segments.
- Keep route-specific components close to the route only when they are genuinely local; otherwise place reusable feature components under `src/lib/components`.
- Follow the existing route naming and nesting conventions.
- Do not move business logic or large reusable UI implementations into route files.

### `src/lib/components/` — UI components

Use the existing subfolders as ownership boundaries:

- `admin/`: components specific to the admin experience.
- `auth/`: authentication-related UI.
- `shared/`: reusable application components shared by multiple features.
- `ui/`: low-level shadcn-svelte primitives and UI building blocks.

Rules:

- Feature-specific components belong in their feature folder.
- Put a component in `shared/` only when it is genuinely reused across independent features or is clearly application-wide.
- Keep `ui/` focused on reusable primitives. Do not place feature workflows or API business logic there.
- Do not duplicate an existing shadcn-svelte primitive. Extend or compose it following the project's established customization pattern.
- Avoid turning every small markup fragment into a separate component. Extract components when they have meaningful reuse, complexity, or a clear responsibility.

### `src/lib/context/` — shared Svelte context

Use for typed context APIs shared across component trees.

- Prefer Svelte's typed context APIs and the conventions already used in the repository.
- Keep context values narrowly scoped and documented.
- Do not use context as a general global store for unrelated state.
- Avoid hidden dependencies: components that require context should make that requirement clear in their implementation or types.

### `src/lib/hooks/` — reusable reactive logic

Use for reusable Svelte logic and lifecycle-aware helpers.

- Follow the existing naming convention.
- Use Svelte 5 runes where appropriate.
- Keep hooks focused and avoid coupling them to a specific page unless that is their purpose.
- Do not create a hook for trivial one-line logic used only once.

### `src/lib/core/` and `src/core/`

The screenshot shows `src/core/` and does not show its contents. Inspect it before assigning responsibilities. Treat it as existing application infrastructure; do not create a parallel infrastructure layer or move code into it without understanding current conventions.

### `src/lib/utils.ts` and `src/lib/index.ts`

- Reuse existing utility functions and public exports where appropriate.
- Keep utilities generic and side-effect-light.
- Do not turn `utils.ts` into a dumping ground for feature-specific behavior.
- Update barrel exports only when the project uses them and the export is useful.
- Avoid circular imports and unnecessary re-export chains.

### `src/lib/assets/` and `static/`

- Use `src/lib/assets/` for assets imported and processed by the build where appropriate.
- Use `static/` for files served directly by path.
- Follow existing asset naming and optimization conventions.
- Do not embed large data URLs or add duplicate assets.

## 4. Svelte 5 runes conventions

Use Svelte 5 runes for component reactivity. Do not introduce legacy Svelte reactivity syntax in new code unless maintaining an existing legacy component requires it.

Core runes:

- `$state`: local reactive state.
- `$derived` / `$derived.by`: values computed from reactive state.
- `$effect`: synchronize with external systems or perform effects that cannot be expressed declaratively.
- `$props`: typed component props.
- `$bindable`: explicitly opt a prop into two-way binding when that API is appropriate.
- `$state.raw`: use only when deep proxy reactivity is not needed and its semantics are understood.

Rules:

- Prefer `$derived` over assigning derived values inside `$effect`.
- Do not use `$effect` to mirror one piece of state into another when a derived value is sufficient.
- Keep effects small, explicit, and cleanup-aware.
- Avoid effects that update their own dependencies and can create loops.
- Use `$props()` with explicit TypeScript types for component APIs.
- Destructure props according to Svelte 5 semantics; do not assume ordinary JavaScript destructuring remains reactive in every context.
- Use `$bindable()` only when consumers genuinely need two-way binding.
- Prefer explicit callback props for one-way events and actions.
- Use event attributes such as `onclick`, `onsubmit`, and `onchange` in Svelte 5 code. Do not add legacy `on:click` syntax to new components unless the surrounding code or compatibility requirement calls for it.
- Use `{@render ...}` and snippets when they fit the project's Svelte 5 component patterns.
- Avoid deprecated APIs and patterns when a current Svelte 5 alternative exists.

Example component shape:

```svelte
<script lang="ts">
  type Props = {
    title: string;
    description?: string;
    onSave?: () => void;
  };

  let { title, description, onSave }: Props = $props();
  let isOpen = $state(false);
  let heading = $derived(description ? `${title} — ${description}` : title);
</script>

<section aria-labelledby="section-heading">
  <h2 id="section-heading">{heading}</h2>
  <button type="button" onclick={() => (isOpen = !isOpen)}>
    Toggle
  </button>
  {#if isOpen}
    <div>...</div>
  {/if}
  <button type="button" onclick={onSave}>Save</button>
</section>
```

This is illustrative. Match the project's component conventions and avoid copying examples without adapting them.

## 5. SvelteKit rendering, routing, and server boundaries

- Respect SvelteKit's server/client execution model.
- Use `+page.server.ts` and `+layout.server.ts` for server-only data access, secrets, and trusted authorization checks.
- Use universal `load` functions only for code safe to run in both server and browser environments.
- Do not import server-only modules into client-side components or universal modules.
- Never expose private environment variables, API secrets, service credentials, or privileged tokens to browser code.
- Use `$env/static/private` or `$env/dynamic/private` only in server-only modules as appropriate.
- Use public environment variables only for values intended to be exposed to the client.
- Do not rely on client-side route hiding as authorization. Enforce access on the server/API.
- Use SvelteKit navigation and form actions according to the existing project patterns.
- Preserve correct HTTP status codes and error handling in server load functions and actions.
- Handle loading, empty, error, and success states in route UI.
- Avoid unnecessary client-side fetching when server `load` is the simpler and more appropriate solution.
- Do not put secrets or trusted authorization decisions in `src/lib` code that can be imported by the browser.

## 6. shadcn-svelte component rules

Use shadcn-svelte as the standard source of UI primitives.

- Inspect `components.json` to understand aliases and component configuration.
- Reuse installed components from the project's configured UI path.
- Follow the installed shadcn-svelte version's API; do not assume React shadcn APIs or copy React examples directly.
- Compose primitives such as Button, Input, Label, Dialog, Sheet, Dropdown Menu, Select, Tabs, Table, Tooltip, and Toast/Sonner according to the components actually installed.
- Preserve the local customization and styling conventions of generated components.
- Avoid editing generated primitives for a one-off feature need; compose or wrap them where possible.
- If a primitive needs to be added, use the repository's established shadcn-svelte CLI workflow and inspect the resulting files.
- Do not install or generate duplicate primitives.
- Use the project's existing notification system rather than introducing another toast library.
- Ensure dialogs, menus, popovers, and sheets support keyboard interaction and appropriate focus behavior.

## 7. Tailwind CSS and visual consistency

- Use the project's configured Tailwind version and syntax. Check configuration before using version-specific features.
- Prefer existing design tokens, CSS variables, and semantic theme classes over hard-coded colors.
- Use utility classes for component-level layout and styling, consistent with existing code.
- Keep responsive behavior intentional: check narrow, medium, and wide layouts.
- Prefer reusable variants or component composition for repeated styles.
- Avoid excessive arbitrary values when a design token or existing scale value is available.
- Avoid conflicting or duplicated utility classes.
- Use the existing class-merging helper if present (commonly a `cn` utility); inspect its implementation and import path rather than creating another one.
- Do not use inline styles for values that can be represented cleanly with the design system.
- Preserve dark-mode behavior if the project supports it.
- Do not add global CSS for a local component problem.
- Keep `layout.css` and global styles limited to app-wide concerns.

## 8. Icons — Lucide Svelte

Use `lucide-svelte` for icons.

- Import only the icons used by the component.
- Use the package's Svelte component API, not React icon packages.
- Keep icon sizing and stroke conventions consistent with neighboring UI.
- Provide accessible labels for icon-only buttons.
- Mark purely decorative icons as hidden from assistive technology when appropriate.
- Do not use emoji as substitutes for interface icons.
- Avoid using icons without a clear semantic purpose.

Example:

```svelte
<script lang="ts">
  import { SearchIcon, PlusIcon } from 'lucide-svelte';
  import { Button } from '$lib/components/ui/button';
</script>

<Button type="button" aria-label="Search">
  <SearchIcon class="size-4" />
</Button>
```

Verify exact component prop names against the installed package version when uncertain.

## 9. Server state and TanStack Svelte Query

Use TanStack Svelte Query for asynchronous server state when the repository has adopted it for the relevant feature.

- Inspect the existing QueryClient setup, provider placement, query key conventions, API client, and query options before adding queries.
- Reuse the configured QueryClient; do not create a new client per component.
- Use stable, descriptive query keys that include all parameters affecting the result.
- Keep query functions separate or reusable when that improves clarity and consistency.
- Use the existing API client and response/error types.
- Configure stale time, cache time/gc time, retries, and refetch behavior deliberately rather than relying on arbitrary defaults.
- Do not retry non-retryable validation or authorization failures indiscriminately.
- Use mutations for server-side writes.
- Invalidate or update the relevant query cache after successful mutations.
- Handle pending, error, empty, and success states explicitly.
- Avoid duplicating the same server data in `$state` unless there is a specific UI editing or optimistic-update need.
- Do not treat TanStack Query cache as a replacement for authorization.
- Be careful with SSR: follow the project's hydration and QueryClient-per-request setup so user-specific data cannot leak between requests.
- Do not access browser-only APIs during server rendering.
- Avoid unnecessary `refetch` calls when invalidation or query-key changes provide the correct behavior.

If the project uses SvelteKit `load` for a particular route and not TanStack Query, follow that established approach rather than introducing Query for consistency's sake.

## 10. Tables — TanStack Svelte Table

Use TanStack Svelte Table for data grids that need sorting, filtering, pagination, selection, visibility, or other table state.

- Inspect the installed `@tanstack/svelte-table` version and existing table implementations.
- Use Svelte-specific APIs and render patterns; do not copy React Table examples verbatim.
- Keep column definitions typed against the row data.
- Keep column definitions close to the feature that owns the table unless they are reused.
- Use stable row IDs when selection or row identity matters.
- Model sorting, filtering, pagination, and visibility explicitly.
- Decide whether table state is client-side or server-side based on data size and API capabilities.
- For server-side pagination/filtering/sorting, pass state to the query key and API request, and enable the appropriate manual table modes.
- Avoid loading an unbounded dataset into the browser just to paginate it locally.
- Provide useful empty, loading, and error states.
- Make action columns accessible and avoid ambiguous icon-only actions.
- Use semantic table markup or the project's shadcn-svelte table components.
- Ensure horizontal overflow and responsive behavior are handled deliberately.
- Do not introduce TanStack Table for a simple static table that does not need its features.

## 11. Forms and validation

- Follow the project's installed form and validation libraries. Do not assume a library is present.
- Use native form semantics and appropriate input types.
- Associate labels and controls correctly.
- Show field-level validation messages and an understandable form-level error when needed.
- Prevent duplicate submissions while a mutation is pending.
- Preserve user input when a recoverable request fails.
- Normalize data at a clear boundary; do not silently mutate user input in multiple layers.
- Use server-side validation as the source of truth for security and data integrity.
- Do not expose raw server exceptions to users.
- Ensure required, disabled, invalid, and loading states are visually and semantically clear.
- Use password input types for secrets and avoid logging form values.

## 12. API integration and TypeScript

- Use the existing API client, fetch wrapper, and shared types if present.
- Do not scatter raw `fetch` calls with inconsistent base URLs and error parsing throughout components.
- Keep API concerns out of low-level UI primitives.
- Type request and response payloads; avoid `any`.
- Prefer `unknown` plus safe narrowing for untrusted data.
- Handle non-2xx responses explicitly.
- Keep environment-specific API configuration centralized.
- Do not assume the backend response shape. Inspect API contracts or existing client types.
- Avoid duplicating backend DTO definitions manually in many files; follow the repository's current type-sharing strategy.
- Do not trust client-supplied roles, IDs, prices, or permissions.

## 13. Accessibility and UX quality

Accessibility is a requirement, not a finishing touch.

- Prefer semantic HTML elements.
- Ensure all interactive controls work with a keyboard.
- Provide visible focus indicators.
- Give inputs accessible labels and descriptions.
- Use buttons for actions and links for navigation.
- Do not use clickable `div` or `span` elements when a button or link is appropriate.
- Provide accessible names for icon-only controls.
- Use correct heading hierarchy.
- Maintain sufficient color contrast.
- Do not communicate status using color alone.
- Respect reduced-motion preferences.
- Use appropriate dialog semantics and focus management.
- Announce important asynchronous status changes where appropriate.
- Add alt text for meaningful images; use empty alt text for decorative images.
- Avoid layout shifts and provide feedback for loading and mutation states.

## 14. Performance and maintainability

- Keep components focused and avoid giant page components.
- Avoid unnecessary reactive state and effects.
- Use derived values rather than repeatedly computing complex expressions in markup.
- Avoid premature memoization and over-abstraction.
- Lazy-load or split heavy features when it materially improves initial load.
- Avoid shipping large dependencies for small functionality.
- Use SvelteKit's built-in asset and code-splitting behavior.
- Avoid unnecessary watchers, subscriptions, and event listeners; clean them up when required.
- Do not create unbounded query caches or fetch loops.
- Avoid rendering huge tables without pagination or virtualization when appropriate.
- Preserve stable keys in `{#each}` blocks when item identity matters.
- Use TypeScript types that clarify contracts without making simple code unnecessarily complex.

## 15. Security and privacy

- Treat browser input and API responses as untrusted.
- Do not put secrets in client-side code, public environment variables, source maps, or logs.
- Do not store sensitive credentials in local storage unless the architecture explicitly requires it and the security implications have been reviewed.
- Do not implement authentication or token storage independently of the project's established auth design.
- Do not rely on frontend checks for access control.
- Avoid rendering untrusted HTML. Do not use `{@html}` with untrusted content.
- Sanitize or safely render user-generated content according to the existing security strategy.
- Avoid leaking personal data in query keys, URLs, analytics, or console logs.
- Do not weaken security to make a UI flow appear successful.

## 16. Testing and quality checks

Add or update tests when behavior changes, using the project's existing test setup.

Test where relevant:

- Component behavior and user interactions.
- Form validation and submission states.
- Loading, empty, success, and error states.
- Route access and navigation behavior.
- Query and mutation behavior.
- Table sorting, filtering, pagination, and selection.
- Accessibility-sensitive interactions.

Before completion, inspect available scripts and run the applicable commands, for example:

```bash
bun run check
bun run lint
bun run test
bun run build
```

These are examples only. Use the scripts actually declared in `package.json`; do not assume all four exist.

## 17. Adding a new feature: recommended sequence

For a new admin or auth feature:

1. Inspect a comparable route and component in the same feature area.
2. Identify whether the feature needs a route, layout, feature components, context, hooks, or shared UI.
3. Define TypeScript types and API integration using existing contracts.
4. Implement server loading or TanStack Query according to the established data-fetching pattern.
5. Build the UI from existing shadcn-svelte primitives.
6. Use Svelte 5 runes for local reactive state.
7. Add form validation, pending states, and error handling.
8. Add tests where the repository supports them.
9. Verify keyboard and responsive behavior.
10. Run formatting, type checks, tests, and build checks available in the project.

Do not create every possible folder or file by default. Add only what the feature needs.

## 18. Change-scope rules

- Preserve existing routes, URL semantics, and user workflows unless the task explicitly requests a change.
- Avoid unrelated visual redesigns.
- Do not replace the project's state management, API client, or component system without a clear reason and approval.
- Do not add dependencies when existing tools can solve the problem.
- Do not change global design tokens to solve a local styling issue.
- If a requested implementation conflicts with the existing project pattern, explain the conflict and choose the smallest compatible solution.
- If ambiguity affects security, data integrity, or route/API behavior, ask one focused clarification question. Otherwise make a conservative assumption and state it.

## 19. Completion report

At the end of a coding task, report:

- What changed and why.
- Which routes and components were affected.
- Any API, data-fetching, or user-flow changes.
- Accessibility and responsive considerations addressed.
- Commands actually executed and their results.
- Remaining assumptions, risks, or follow-up work.

Never claim that code was formatted, tested, type-checked, or built unless the corresponding command was actually run.

## 20. Final checklist

- [ ] Existing route and component conventions were inspected.
- [ ] Code is in the correct route/feature/shared location.
- [ ] Svelte 5 runes are used appropriately.
- [ ] SvelteKit server/client boundaries are respected.
- [ ] Existing shadcn-svelte primitives and design tokens are reused.
- [ ] Tailwind classes follow the configured version and project conventions.
- [ ] Icons use `lucide-svelte` and have accessible labels where needed.
- [ ] TanStack Svelte Query follows the existing QueryClient and query-key patterns.
- [ ] TanStack Svelte Table uses typed, Svelte-compatible APIs where appropriate.
- [ ] Loading, empty, error, and success states are handled.
- [ ] Forms and controls are keyboard-accessible and labelled.
- [ ] No secrets or sensitive data are exposed.
- [ ] No unnecessary dependencies or abstractions were added.
- [ ] Relevant checks and tests were run and accurately reported.
- [ ] The final diff contains no unrelated changes.
