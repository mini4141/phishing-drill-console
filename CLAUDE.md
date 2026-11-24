# CLAUDE.md — phishing-drill-console

These are the engineering rules for Claude Code on this repository. You work **fully autonomously**. Don't stop to ask the user questions. When something is ambiguous, pick the simplest option that keeps every stack item in §2 covered. Record it in `docs/DECISIONS.md` (one line: date, decision, reason) and keep going. Read `SPECS.md` end to end before writing any code. It is the source of truth for features, architecture and proof.

## 1. Project at a glance

| | |
|---|---|
| Project | Phishing Drill Console: a SvelteKit security-awareness platform with phishing simulations, e-learning and reporting dashboards |
| Repo | public GitHub repo `phishing-drill-console`. `origin` is already configured and the default branch is `main` |
| Target role | Senior Frontend Engineer (Svelte/SvelteKit, B2B SaaS, cybersecurity) |
| Pitch | Security teams build phishing-drill campaigns from templates, target departments and schedule them. Employees who click get a just-in-time micro-lesson, and those who report the email through the Outlook add-in get credit. Dashboards turn the results into risk insights. The front end is a SvelteKit app built as a self-managed framework, on a Go API. |
| Priority | **Breadth of the tech stack beats depth of business logic.** Every technology in §2 must appear in running code and be visible in the proof. Full validation, edge cases and complete domain rules are out of scope. |

## 2. Mandatory tech stack

| Area | Technology |
|---|---|
| Frontend | **Svelte 5 (runes) + SvelteKit 2**, **TypeScript**, Vite, svelte-i18n or Paraglide (EN/JA), LayerChart (or Chart.js) for dashboards, a typed API client generated from OpenAPI (`openapi-typescript` + `openapi-fetch`) |
| Frontend architecture | Feature-sliced folders, design tokens (CSS variables, light/dark), a shared component library in `src/lib/ui`, route-level data loading, error boundaries (`+error.svelte`), performance budgets |
| Quality | **Playwright** (e2e + visual), Vitest + `@testing-library/svelte`, **Storybook** (Svelte CSF) + **Chromatic** (publishes only when `CHROMATIC_PROJECT_TOKEN` is set; otherwise a local Storybook build + Playwright visual snapshots of the stories), axe a11y checks |
| Monitoring | **Sentry** (`@sentry/sveltekit`; initialised only when `PUBLIC_SENTRY_DSN` is set), web-vitals logging |
| Email add-in | **Outlook add-in** (Office.js task pane, built with Svelte + Vite, `manifest.xml`) with a "Report phishing" button that calls the API; sideloading steps documented. Gmail add-on is out of scope (it would need Google Apps Script) |
| Backend | **Go 1.25** API (chi or `net/http` + oapi-codegen), delivery worker, click/open tracking endpoints |
| Mail (simulated) | Local: **Mailpit** SMTP + web UI receives the simulated phishing emails. AWS: **simulated delivery** (rendered emails stored in S3 and shown in an in-app 'mailbox' viewer). No real email is ever sent |
| AWS | S3 + **CloudFront** (SvelteKit `adapter-static` SPA build), API Gateway HTTP API + **Lambda** (Go, `provided.al2023`, arm64), **DynamoDB** single table, **SQS** (delivery jobs), **EventBridge Scheduler** (scheduled campaign launches), CloudWatch |
| IaC / CI | **Terraform** · GitHub Actions (svelte-check, lint, Vitest, Storybook build, Chromatic step if the token exists, Playwright, Go tests) |

Don't swap an item for an alternative. If a library is unavailable or broken, use the closest equivalent and log the swap in `docs/DECISIONS.md`.

## 3. Environment

- The host is a **Windows 11 PC**. Claude Code's shell is Git Bash, and the container runtime is Docker Desktop (WSL2 backend). Write automation as POSIX `bash` scripts under `scripts/` and use forward-slash paths. Add a `.gitattributes` with `* text=auto eol=lf` so scripts keep LF line endings.
- Prerequisites: Node.js 24 + pnpm, Go 1.25, Docker Desktop (Mailpit, DynamoDB Local, ElasticMQ/moto for SQS), Terraform, AWS CLI v2. If one is missing, install it with `winget` or the official installer and record the version in `docs/DECISIONS.md`.
- The `gh` CLI is logged in to the owner's GitHub account, and AWS CLI v2 is installed.
- Don't use Bitnami charts or images (their free catalogue has been retired). Use official upstream images and charts.

## 4. AWS account rules

- Profile: **`phishing-drill-console-deployer`**. Always pass it explicitly, either as `--profile phishing-drill-console-deployer` or by exporting `AWS_PROFILE=phishing-drill-console-deployer` inside the scripts. Never use the default profile or any other profile.
- Region: **`ap-southeast-2`** for everything except global services such as CloudFront and IAM.
- The profile has `PowerUserAccess` + `IAMFullAccess`. Start Phase 2 with `aws sts get-caller-identity --profile phishing-drill-console-deployer`. If that fails, stop and write the reason at the top of `PROGRESS.md`.
- Use AWS only. Where a requirement names Azure, GCP or another hyperscaler, use the AWS equivalent stated in `SPECS.md`.
- IaC: Terraform (`infra/`). Don't create resources by hand in the console: every cloud resource comes from code in `infra/`. Keep IaC state local and gitignored.
- Tag every resource with `Project=phishing-drill-console`, `Ephemeral=true`, `ManagedBy=<tool>` and `Owner=alvieirvansyah`.
- Deployment runs **from this PC via scripts** (`scripts/deploy.sh`, `scripts/destroy.sh`). GitHub Actions only builds and tests, and never holds AWS credentials.

## 5. Phases and gates

Work strictly in order. A phase is done only when its proof exists (§8) and its items are ticked in `PROGRESS.md`. Commit and push at the end of every phase.

1. **Phase 0, scaffold.** Set up the repo layout from `SPECS.md` §4. Create `README.md`, `PROGRESS.md` (copy every checklist item from `SPECS.md` §2 and §9–§11 into it), `docs/DECISIONS.md`, `.gitignore`, `.gitattributes`, `.env.example` and the CI workflow.
2. **Phase 1, local.** Build every feature in `SPECS.md` §5. Everything runs on this PC with Docker and local tooling, and makes **no AWS calls**: use the local stand-ins listed in `SPECS.md`. Run the full test suite, then capture proof into `proof/phase1-local/`. Phase 1 counts as "ready for next" only when `scripts/test-all.sh` is green, the CI run on `main` is green, and the proof index is complete.
3. **Phase 2, AWS showcase.** Deploy with `scripts/deploy.sh`, run the smoke/e2e tests against the cloud endpoints and capture proof into `proof/phase2-cloud/`. Keep the stack alive only as long as capturing takes, with a target of **under 2 hours**.
4. **Phase 3, destroy.** Right after capturing, run `scripts/destroy.sh` and then `scripts/verify-destroyed.sh`, and save the output to `proof/phase3-destroy/`. This phase is **mandatory even if Phase 2 partly failed**. Never end a session with cloud resources running.
5. **Phase 4, write-up.** Write `docs/PORTFOLIO.md`. It needs the problem, an architecture diagram (Mermaid), a stack → requirement table, the key screenshots (relative links into `proof/`), what was hard, the approximate AWS cost and how to reproduce. This file becomes a technical page on alvieirvansyah.com.

## 6. Engineering rules

- Keep it simple and conventional: idiomatic layout for each language, small modules, no premature abstraction, no dead code.
- Configure through environment variables, with a committed `.env.example`. Real `.env` files are gitignored.
- **Never commit secrets.** That includes credentials, IaC state, `.terraform/`, `cdk.out/`, kubeconfigs, private keys and certificates. Generate local dev keys and certs into a gitignored `.local/` folder.
- Every HTTP service exposes a health endpoint (`/healthz` or the framework idiom) and logs structured JSON to stdout.
- Pin versions: commit lockfiles and pin container images to at least a minor tag.
- Use one command for each job:
  - `scripts/dev-up.sh` starts everything locally and `scripts/dev-down.sh` stops it.
  - `scripts/seed.sh` loads demo data. Start-up may run it automatically so that demos never start empty.
  - `scripts/test-all.sh` runs every test layer.
  - `scripts/capture-proof.sh <phase>` captures the proof for a phase.
- Keep `README.md` current. It covers what the project is, the architecture diagram, a quickstart, deploy/destroy, a link to `proof/README.md` and `docs/PORTFOLIO.md`, and the CI badge.
- Don't put the hiring company's name anywhere in the repo. Describe the target role generically.
- `docs/AI_USAGE.md`: briefly note how AI coding tools were used and how their output was reviewed and tested.

## 7. Testing rules

- Tests are **shallow by design**: one happy-path test per feature or flow is enough. Don't write exhaustive validation or edge-case tests.
- Required layers: Vitest + Testing Library (CampaignWizard step validation, ResultsFunnel render, TemplatePreview sandbox), Storybook interaction tests, Playwright e2e (create campaign → launch → open the email in Mailpit (local) or the mailbox viewer (cloud) → click link → landing + lesson → report via the add-in task pane page → dashboard funnel), Playwright visual snapshots (dashboard, wizard, template editor in light and dark), Go unit (token signing, template merge, risk score).
- `scripts/test-all.sh` runs every local layer and exits non-zero on failure. CI runs every layer that doesn't need the cloud.
- Save test output as files (JUnit XML, an HTML report or a plain log) under the current phase's `proof/.../tests/`.

## 8. Proof rules

Proof is the deliverable. Use this folder layout:

```
proof/
  README.md                 # index: each artifact on one line, with what it proves
  phase1-local/
    screenshots/            # PNG, named NN-what-it-shows.png
    logs/                   # captured service logs and CLI output
    tests/                  # test reports
  phase2-cloud/
    screenshots/  logs/  tests/
    resources.txt           # deployed AWS resources (from IaC outputs / describe calls)
  phase3-destroy/
    verify-destroyed.txt
```

- Capture screenshots with a script (`scripts/capture-proof.sh`, driving Playwright headless), never by hand, so they can be reproduced. The screenshots listed in `SPECS.md` are the minimum.
- There is no AWS console login, so render AWS-side visuals from the CLI. For example, `aws cloudwatch get-metric-widget-image` renders a metrics graph as a PNG. Otherwise save CLI `describe`/`get` output as logs.
- Before saving logs or CLI output, redact 12-digit AWS account IDs (`sed -E 's/[0-9]{12}/<ACCOUNT_ID>/g'`), access keys, tokens, passwords and the deployer's public IP.
- Proof must show the system **working**, with real data flowing through it, and not just "deployed".

## 9. Cost and safety guardrails (AWS)

- Use the smallest viable sizes: Lambda 256 MB arm64, DynamoDB on-demand, SQS standard, CloudFront PriceClass_100, EventBridge Scheduler (≤ 5 schedules).
- **No NAT gateways.** Also no multi-AZ databases, provisioned IOPS, reserved capacity or Savings Plans, Route 53 domains, or Marketplace subscriptions.
- Databases: `deletion_protection = false`, skip the final snapshot and keep backup retention minimal. S3 buckets are force-destroyable and ECR repos force-deletable. CloudWatch log groups get 1-day retention and are created by IaC, so they get destroyed with it.
- Public app endpoints are fine for the showcase. Keep databases private: their security groups admit only the app tier. Don't open SSH or database ports to `0.0.0.0/0` and don't use SSH at all. Use SSM if you need a shell.
- Don't send real emails or SMS, and don't call paid third-party APIs. Anything external is mocked unless `SPECS.md` says otherwise.
- `scripts/destroy.sh` must be idempotent and safe to re-run. It first deletes anything that would block the IaC destroy: delete the EventBridge schedules, empty the S3 buckets (site + simulated mailbox).
- `scripts/verify-destroyed.sh` lists anything still tagged `Project=phishing-drill-console` (`aws resourcegroupstaggingapi get-resources`) and runs the specific checks in `SPECS.md` §11. It exits non-zero if anything billable remains. The tagging API can show resources for a few minutes after deletion, so confirm each hit with a direct describe call before failing.

## 10. Git and CI

- Use Conventional Commits (`feat:`, `fix:`, `test:`, `docs:`, `infra:`, `chore:`). Commit small and often, and push to `origin main` at least at the end of every phase.
- `.github/workflows/ci.yml` runs build, lint and the cloud-free tests on every push and pull request. Keep it green.
- Never force-push `main`. Never commit build output, dependency folders (`node_modules`, `target`, `bin`, `obj`, `.venv`) or state files.

## 11. Project-specific rules

- **Ethics and safety first:** this is a *defensive training* tool for an organisation's own employees. Templates are clearly fictional brands (no impersonation of real companies), every landing page states "This was a phishing drill by your security team", no credentials are ever captured (a fake form records only *that* something was submitted, never the values), and nothing is ever sent outside the local Mailpit or the simulated mailbox.
- Frontend as a self-managed framework: write `docs/frontend-architecture.md` covering folder conventions, state (runes + context; no global store library), data loading (`load` functions with the typed client), error/loading patterns, design tokens, component API guidelines and the testing pyramid. New features must follow it, and reviewers check against it.
- Every visible string is translated (EN/JA). Dates and numbers go through `Intl`.
- Dashboards must turn complex security data into actions: each chart has a one-line 'so what' insight and a CTA (for example 'Finance clicked 3× more than average → Assign lesson to Finance').
- Tracking: links and pixels carry an HMAC-signed token `{campaign, recipient, kind}`. Click → `/t/c/:token` → record → redirect to the landing page. Open pixel → `/t/o/:token.png`. Reports → `POST /api/reports` (from the add-in, with the message's campaign header `X-Drill-Campaign`).
- Interview reality: the coding challenge must be in Svelte, so all UI (console, landing, add-in task pane) is Svelte.

## 12. Definition of done

- [ ] Every stack item in §2 is used in running code. Cross-check with the coverage matrix in `SPECS.md` §2 and tick each row in `PROGRESS.md`.
- [ ] Phase 1 proof is complete, and all tests are green locally and in CI.
- [ ] Phase 2 proof is complete: cloud screenshots, a cloud test run and the resource list.
- [ ] Phase 3: everything is destroyed and `verify-destroyed.txt` shows nothing billable left.
- [ ] `docs/PORTFOLIO.md` and `README.md` are written, and everything is committed and pushed.
