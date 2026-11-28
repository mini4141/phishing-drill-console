# Phishing Drill Console

[![ci](https://github.com/mini4141/phishing-drill-console/actions/workflows/ci.yml/badge.svg)](https://github.com/mini4141/phishing-drill-console/actions/workflows/ci.yml)

A security-awareness platform for phishing drills. Security teams build campaigns from templates, target departments and launch now or on a schedule. Employees who click get a just-in-time micro-lesson; those who report the email through the Outlook add-in get credit. Dashboards turn the results into actions ("Finance clicked 2× more than average → Assign refresher lesson").

**Defensive training only.** Templates use fictional brands, every landing page says "This was a phishing drill by your security team", the fake form records *that* something was submitted and never the values, and nothing is ever sent outside the local Mailpit or the simulated S3 mailbox.

- Proof of the running system: [`proof/README.md`](proof/README.md)
- Write-up (architecture, decisions, cost): [`docs/PORTFOLIO.md`](docs/PORTFOLIO.md)
- Frontend rules: [`docs/frontend-architecture.md`](docs/frontend-architecture.md)
- Spec and status: [`SPECS.md`](SPECS.md), [`PROGRESS.md`](PROGRESS.md), [`docs/DECISIONS.md`](docs/DECISIONS.md)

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

| Folder | What |
|---|---|
| `web/` | SvelteKit 2 + Svelte 5 console, drill landing page, Storybook, Playwright, Vitest |
| `addin/` | Outlook add-in task pane (Svelte + Vite) and `manifest.xml` ([sideloading](docs/addin-sideload.md)) |
| `api/` | Go API (`cmd/api`), delivery worker (`cmd/worker`), demo seeder (`cmd/seed`), `openapi.yaml` |
| `local/` | Docker Compose: Mailpit, DynamoDB Local, ElasticMQ (SQS) |
| `infra/` | Terraform for the AWS showcase |
| `scripts/` | One command per job (below) |

## Quickstart (Windows + Git Bash, Docker Desktop, Node 24 + pnpm, Go)

```bash
bash scripts/dev-up.sh      # Docker stand-ins, Go API + worker, add-in build, SvelteKit dev server, seed
```

- Console: http://localhost:5173 (admin `admin@corp.test` / `drill-demo`, from `.env.example`)
- Mailpit (simulated emails): http://localhost:8025
- Stop everything: `bash scripts/dev-down.sh`

Demo story: import the 50 employees (Directory → `local/seed/employees.csv`), launch "Package delivery notice" to Finance and Sales, open the emails in Mailpit, click one link and take the lesson, report another through the add-in task pane (`/addin/taskpane.html?mock=1&campaign=<id>&recipient=<id>`), then watch the dashboard.

| Job | Command |
|---|---|
| Start / stop locally | `scripts/dev-up.sh` / `scripts/dev-down.sh` |
| Load demo data | `scripts/seed.sh` |
| Every test layer | `scripts/test-all.sh` |
| Capture proof | `scripts/capture-proof.sh phase1` |
| Deploy to AWS | `scripts/deploy.sh` |
| Destroy + verify | `scripts/destroy.sh` then `scripts/verify-destroyed.sh` |

## Deploy and destroy (AWS, ap-southeast-2)

Deployment runs from this PC with the `phishing-drill-console-deployer` profile; CI never holds AWS credentials.

```bash
bash scripts/deploy.sh                                               # terraform apply, upload web + add-in, seed, cloud e2e, scheduled launch
bash scripts/destroy.sh && bash scripts/verify-destroyed.sh proof/phase3-destroy/verify-destroyed.txt
```

The stack is meant to live for under two hours: S3 + CloudFront (SPA), API Gateway HTTP API + Lambda (Go, arm64), DynamoDB on-demand, SQS, EventBridge Scheduler and CloudWatch. All resources are tagged `Project=phishing-drill-console`, `Ephemeral=true`.

## Configuration

Everything is environment variables; see [`.env.example`](.env.example). Sentry starts only when `PUBLIC_SENTRY_DSN` is set. Chromatic publishes only when `CHROMATIC_PROJECT_TOKEN` is set; otherwise `tests/visual/stories.spec.ts` snapshots every story locally.
