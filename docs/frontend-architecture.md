# Frontend architecture

This is the contract for the SvelteKit app in `web/`. New features follow it; reviewers check against it.

## Stack and delivery

Svelte 5 (runes) + SvelteKit 2 + TypeScript + Vite. The app is a static SPA (`adapter-static`, `ssr = false`) served from S3 + CloudFront. The Go API is on the same origin (`/api/*`, `/t/*`), so there is no CORS and no frontend runtime to operate. See [ADR 0001](adr/0001-self-managed-sveltekit-spa.md).

## Folder conventions (feature-sliced)

```
src/
  routes/                 thin: load functions + layout, compose feature components
    (app)/                authenticated console (guard in +layout.ts)
    drill/[token]/        public landing + lesson (no auth)
    login/
  lib/
    ui/                   shared component library + design tokens (no feature knowledge)
    features/<slice>/     one folder per business slice: components, pure helpers, tests
      auth directory templates campaigns dashboard drill mailbox
    api/                  typed client (generated schema.d.ts + client.ts) and type aliases
    i18n/                 en.json, ja.json, setup + Intl formatters
    monitoring/           Sentry (only with PUBLIC_SENTRY_DSN) and web-vitals
  stories/                Storybook stories (Svelte CSF)
tests/{e2e,visual}/       Playwright
```

Rules:

- `lib/ui` never imports from `lib/features` or `routes`. Features may import `ui`, `api` and `i18n`. Slices do not import from each other, except through `api/types`.
- Routes contain no business logic: a `+page.ts` loads data, a `+page.svelte` lays out feature components.
- Pure logic (validation, merge, scoring) lives in plain `.ts` files next to the component so it can be unit tested without rendering (`wizardSteps.ts`, `merge.ts`, `quiz.ts`).

## State

Runes and context only; no global store library.

- Component state: `$state`, `$derived`, `$effect`. Effects return a cleanup function (see `TrendChart.svelte`).
- Cross-cutting singletons live in `*.svelte.ts` modules that expose a small getter/setter object: `session` (auth token), `theme`.
- Wizard-style local state stays inside the component (`CampaignWizard`); persistence (draft autosave) is a side effect via `$effect`.
- The only stores are `svelte-i18n`'s `$_`/`$locale` (library API); the formatters are a derived store (`$fmt`) so numbers and dates re-render when the locale changes.

## Data loading

- Server data enters through `load` functions in `+page.ts` using the **typed client**: `getApi(fetch).GET('/api/...')`. Types come from `api/openapi.yaml` via `pnpm gen:api` (`openapi-typescript` + `openapi-fetch`). Never hand-write request or response types.
- `unwrap(res)` turns a failed result into an `ApiError`, which SvelteKit routes to the nearest `+error.svelte`.
- Mutations happen in event handlers, not in `load`. After a mutation call `invalidateAll()` or `invalidate('app:key')` rather than patching local copies.
- Live data (campaign results) uses `depends('app:campaign')` plus a timer calling `invalidate`.
- Optimistic UI: the insight CTA shows `busy` immediately and rolls back to an explicit `error` state ("Nothing was changed") if the API call fails.

## Error and loading patterns

- Error boundaries: root `+error.svelte` (works before i18n is ready) and `handleError` in `hooks.client.ts`, which forwards to Sentry when it is initialised.
- Loading: `navigating.to` drives a progress bar in the app layout; component-level waits use `loading` on `Button` or `Skeleton`.
- Every network failure the user can cause shows an inline `Alert` with what happened and what is unchanged.

## Design tokens and theming

`lib/ui/tokens.css` defines every colour, spacing step, radius and shadow as CSS variables, with a `[data-theme='dark']` override. Components reference only tokens (no hex values). `theme` sets `data-theme` on `<html>`; Chart.js reads the tokens at render time. Colour is never the only signal: values always carry text.

## Component API guidelines

- Props are a typed `interface Props`; destructure from `$props()`; use `$bindable()` only for form controls (`Field`, `Select`, `Textarea`).
- Children are `Snippet`s (`children`, `actions`). Callbacks are plain props (`onaction`, `onlaunch`), not events.
- Extend native attributes (`HTMLButtonAttributes`) and spread `...rest` so `aria-*`, `data-*` and `type` pass through.
- Each component owns its scoped CSS. No global classes except `.sr-only`.
- Every `lib/ui` component and key feature component has a Storybook story; interaction stories carry a `play` function.
- Test ids (`data-testid`) are only for values asserted by e2e (funnel counts, statuses).

## Internationalisation

Every visible string is a key in `en.json` and `ja.json` (same tree). Dates and numbers go through `$fmt` (`Intl`). The merge-tag syntax `{{…}}` is kept out of messages because ICU treats braces as syntax.

## Security rules in the UI

Template and email HTML is only ever rendered inside `<iframe sandbox>` (`TemplatePreview`: empty sandbox; mailbox viewer: `allow-popups` only). No HTML from the API is injected with `{@html}`.

## Performance

`pnpm build` output is checked by `tests/bundle-report.mjs` (budget: total gzip 260 kB, largest chunk 120 kB). Chart.js is a dynamic import, so only the dashboard downloads it. Routes are code-split by SvelteKit. `tests/lighthouse.mjs` audits the signed-in dashboard against `tests/budget.json` plus score floors.

## Testing pyramid

1. **Unit** (Vitest): pure helpers and one happy path per component (`wizardSteps`, `CampaignWizard`, `ResultsFunnel`, `TemplatePreview`).
2. **Component** (Storybook): stories with `play` functions, axe checks and visual snapshots in light and dark (`tests/visual/stories.spec.ts`; Chromatic publishes the same stories when `CHROMATIC_PROJECT_TOKEN` is set).
3. **E2E** (Playwright): one flow from directory import to the dashboard funnel, using Mailpit locally or the mailbox viewer in the cloud; axe checks on the main screens.
4. **Visual** (Playwright): dashboard, wizard and template editor in light and dark with mocked API data.
5. **Go**: token signing, template merge and risk score.
