# Phishing Drill Console

A SvelteKit security-awareness platform: phishing simulations, just-in-time micro-lessons, an Outlook "Report phishing" add-in and dashboards that turn results into actions. The front end is a self-managed framework (feature slices, design tokens, typed API client, shared UI library) on a Go API. Everything runs locally on Docker stand-ins and on AWS.

## The problem

Security teams run phishing drills, but the results are usually a spreadsheet of click rates. People who click get no immediate teaching, people who do the right thing (report) get no credit, and nobody is told what to do next. This project closes that loop:

1. Build a campaign from a fictional-brand template, target departments, launch now or schedule it.
2. An employee who clicks lands on "This was a phishing drill by your security team", sees the red flags of *that* email and takes a 3-question quiz. An employee who reports through the Outlook add-in earns credit.
3. Dashboards show the funnel, a department heatmap, trend and risk scores. Each chart has a one-line "so what" and a CTA ("Finance clicked 1.4× more than average → Assign refresher lesson to Finance").

Ethics are built in: fictional brands only, a fake form that records *that* it was submitted and never the values, and no real email is ever sent (local Mailpit, or a simulated S3 mailbox in the cloud).

## Architecture

```mermaid
flowchart LR
  admin[Security admin] --> ui[SvelteKit SPA<br/>S3 + CloudFront]
  ui -->|typed client| api[Go API<br/>Lambda]
  api --> ddb[(DynamoDB<br/>single table)]
  api -->|schedule| sched[EventBridge Scheduler] -->|launch job| sqs
  api -->|jobs| sqs[[SQS]] --> worker[Go delivery worker<br/>Lambda]
  worker -->|local: SMTP| mailpit[Mailpit]
  worker -->|cloud: .eml| mbox[(S3 simulated mailbox)]
  emp[Employee] -->|click / pixel| api
  emp --> landing[Svelte landing + lesson]
  outlook[Outlook add-in task pane] -->|POST /api/reports| api
```

Tracking links and pixels carry an HMAC-signed token `{campaign, recipient, kind}`. A click goes to `/t/c/:token`, is recorded, then redirects to `/drill/:token`. The same Go code runs as a plain HTTP server locally and behind Lambda in AWS; one worker code path handles both `launch` and `deliver` jobs from SQS, whether the launch came from the API or from EventBridge Scheduler.

## Stack → requirement

| Requirement | Where it shows up | Proof |
|---|---|---|
| Svelte 5 (runes) + SvelteKit 2 + TypeScript | `web/` (SPA via `adapter-static`), runes state in `*.svelte.ts` | [dashboard](../proof/phase1-local/screenshots/01-dashboard-overview.png) |
| Typed API client from OpenAPI | `api/openapi.yaml` → `openapi-typescript` + `openapi-fetch`, used in every `load` function | `web/src/lib/api` |
| i18n EN/JA, Intl dates and numbers | `svelte-i18n`, same key tree in `en.json` / `ja.json` | [JA dashboard](../proof/phase1-local/screenshots/11-dashboard-ja.png) |
| Dashboards → actions | Insights with CTAs, heatmap, trend (Chart.js, lazy), funnel, risk score | [funnel](../proof/phase1-local/screenshots/06-campaign-funnel.png), [heatmap](../proof/phase1-local/screenshots/07-dept-heatmap.png) |
| Self-managed framework | Feature slices, tokens (light/dark), `lib/ui`, error boundaries, [rules](frontend-architecture.md) | doc + code |
| Playwright e2e + visual | One flow from CSV import to funnel, plus snapshots in light/dark | [reports](../proof/phase1-local/tests/) |
| Vitest + Testing Library | Wizard validation, funnel render, template preview sandbox | `vitest-junit.xml` |
| Storybook + Chromatic | 17 story files with play functions; Chromatic runs when the token exists, else local snapshots | [Storybook](../proof/phase1-local/screenshots/10-storybook.png) |
| axe accessibility | Every story and the six main screens | e2e + stories specs |
| Sentry + web-vitals | `@sentry/sveltekit` (only with `PUBLIC_SENTRY_DSN`), Core Web Vitals logged | `web/src/lib/monitoring` |
| Performance budget | Bundle budget script + Lighthouse (perf 95, a11y 100) | [summary](../proof/phase1-local/tests/lighthouse/summary.txt) |
| Outlook add-in | Svelte task pane, `manifest.xml`, mock mode for tests, [sideload guide](addin-sideload.md) | [task pane](../proof/phase1-local/screenshots/09-outlook-taskpane.png) |
| Go API + worker | chi API, SQS worker, HMAC tokens, template merge, risk score | `api/`, [worker log](../proof/phase1-local/logs/delivery-worker.log) |
| Simulated mail | Mailpit locally; rendered `.eml` in S3 + in-app viewer in the cloud | [Mailpit](../proof/phase1-local/screenshots/04-mailpit-inbox.png), [cloud viewer](../proof/phase2-cloud/screenshots/02-cf-mailbox-viewer.png) |
| AWS: S3, CloudFront, API Gateway, Lambda, DynamoDB, SQS, EventBridge Scheduler, CloudWatch | `infra/` (Terraform) | [resources](../proof/phase2-cloud/resources.txt), [schedule firing](../proof/phase2-cloud/logs/eventbridge-schedule-fired.log) |
| Terraform + GitHub Actions | Go vet/test, svelte-check, lint, Vitest, builds, Storybook checks, Playwright e2e | CI badge in the README |
| Clean teardown | `destroy.sh` + `verify-destroyed.sh` | [verify](../proof/phase3-destroy/verify-destroyed.txt) |

Cloud screenshots: [dashboard](../proof/phase2-cloud/screenshots/01-cf-dashboard.png), [landing](../proof/phase2-cloud/screenshots/03-cf-landing.png), [funnel](../proof/phase2-cloud/screenshots/04-cf-funnel.png), [Lambda invocations](../proof/phase2-cloud/screenshots/05-cloudwatch-lambda-invocations.png).

## What was hard

- **SPA fallback on CloudFront.** Custom error responses rewrite API 404s too, so deep links use a viewer-request CloudFront Function. The first version treated any path with a dot as a file, which broke `/drill/<token>` and `/employees/e-uma.okada`; the cloud e2e caught both. It now serves real static extensions as files and everything else as `index.html`.
- **A dev proxy that cancelled writes.** Behind Vite's proxy on Node 24 the upstream request was cancelled mid-write (a CSV import returned 500). The API detaches request contexts from client cancellation so writes complete.
- **Proxy prefix matching.** `'/t'` also matched `/templates`; the proxy key is now `^/t/`.
- **Scheduling without a second code path.** EventBridge Scheduler targets the SQS queue directly with a `launch` job, and locally an in-process timer enqueues the same job.
- **Cloud circularity.** Tracking links need the CloudFront domain, but Lambda environment variables would depend on it. Each campaign stores the console origin (`base_url`) at creation instead.
- **Eventual consistency.** DynamoDB GSIs are eventually consistent, so the employee timeline can lag a click by a moment; reads that must be exact use strongly consistent base-table queries.

## Cost

The stack was alive for roughly 75 minutes. Everything is on-demand (Lambda 256 MB arm64, DynamoDB pay-per-request, SQS, CloudFront PriceClass_100, no NAT gateway), so the AWS bill is estimated at well under US$1; most of the time was CloudFront propagation. Nothing remains: [verify-destroyed.txt](../proof/phase3-destroy/verify-destroyed.txt).

## Reproduce

```bash
bash scripts/dev-up.sh        # local stack: http://localhost:5173
bash scripts/test-all.sh      # every local test layer
bash scripts/capture-proof.sh phase1
bash scripts/deploy.sh        # AWS, profile phishing-drill-console-deployer, ap-southeast-2
bash scripts/destroy.sh && bash scripts/verify-destroyed.sh proof/phase3-destroy/verify-destroyed.txt
```

## Honest limits

Chromatic was not published (no project token; local Storybook snapshots stand in). Visual snapshots are Windows-specific, so CI runs the e2e and Storybook interaction/axe checks but not the snapshot comparison. The Outlook add-in was exercised in mock mode; sideloading into Outlook on the web is documented but was not performed. The tagging API check in `us-east-1` is blocked by an organisation policy, so teardown is confirmed by direct per-service list calls.
