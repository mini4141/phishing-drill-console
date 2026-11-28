# Decisions

One line each: date, decision, reason.

- 2026-11-28 Node 24.12, pnpm 12.3, Go 1.27.4 (toolchain; `go.mod` targets 1.25), Docker 29.7, Terraform 1.17.2, AWS CLI 2.42 were already installed; nothing installed.
- 2026-11-28 Go API uses chi + hand-written handlers; `api/openapi.yaml` is the contract and the web client types are generated from it with `openapi-typescript`. Reason: keeps the Go side small; the typed client is the part that matters for the frontend.
- 2026-11-28 Charts use Chart.js (allowed alternative) for the trend; funnel and heatmap are plain SVG/CSS components. Reason: LayerChart tracks Svelte 5 pre-releases; Chart.js is stable.
- 2026-11-28 i18n uses `svelte-i18n` (allowed alternative to Paraglide). Reason: no compiler step, simple runtime switching.
- 2026-11-28 Storybook interaction tests run as Playwright checks against the static Storybook build (play functions execute when the story iframe renders; failures show the error overlay). Reason: avoids a second test-runner stack; also gives the visual snapshots required when no Chromatic token exists.
- 2026-11-28 Scheduled launches: EventBridge Scheduler one-time schedule targets the SQS queue with a `launch` job (locally an in-process timer enqueues the same job). Reason: one worker code path for local and cloud.
- 2026-11-28 Campaign stores `base_url` (the console origin at creation time) used for tracking links. Reason: avoids a CloudFront ↔ Lambda env cycle in Terraform.
- 2026-11-28 Wizard draft autosaves to `localStorage`. Reason: simplest option that satisfies "draft autosaves".
- 2026-11-28 SPA fallback on CloudFront is a viewer-request CloudFront Function, not custom error responses. Reason: custom error responses are distribution-wide and would rewrite API 404s.
- 2026-11-28 Demo history for dashboards is seeded by `api/cmd/seed` writing straight to the store. Reason: no dev-only HTTP endpoints in the API.
- 2026-11-28 SvelteKit 2 / Vite 7 / TypeScript 5 pinned (latest majors installed SvelteKit 3 / Vite 8 / TS 7, which the spec and tooling do not target).
- 2026-11-28 API request contexts are detached from client cancellation (`context.WithoutCancel`). Reason: Vite's dev proxy on Node 24 cancelled in-flight writes.
- 2026-11-28 CloudFront SPA function serves only known static extensions as files. Reason: tokens and employee ids contain dots.
- 2026-11-28 Lambda zips are built by Terraform `archive_file` with mode 0755 from `bootstrap` binaries built by `scripts/deploy.sh`.
- 2026-11-28 Playwright visual snapshots are Windows-only; CI runs e2e + Storybook checks without snapshot comparison.
- 2026-11-28 Lighthouse attaches to a Chromium started with a debugging port (Playwright's pipe transport is not usable by Lighthouse).
