# SPECS.md: Phishing Drill Console

## 1. Summary

A **security-awareness training platform** focused on phishing. Security admins:

- import employees and departments;
- pick or author **simulation templates** (fictional brands, merge tags, difficulty levels);
- build **campaigns** with a wizard and launch them now or on a schedule.

Here is what employees experience:

| Employee action | Outcome |
|---|---|
| Receives the simulated email | — |
| Clicks the link | Lands on a "this was a drill" page with a **2-minute micro-lesson + quiz**; the click is recorded |
| Reports the email with the **Outlook add-in** "Report phishing" button | Earns positive credit |

**Dashboards** show the funnel (sent → opened → clicked → submitted → reported), a department heatmap, trends across campaigns and an employee risk score, each with actionable insights.

**Demo story:**
1. Import 50 employees in 5 departments.
2. Launch "Package delivery notice (medium)" to Finance and Sales.
3. Open the emails in Mailpit.
4. One employee clicks and takes the lesson; another reports through the add-in.
5. The dashboard updates: Finance's click rate is flagged, and the "Assign refresher" CTA queues lessons.

## 2. Requirement coverage matrix

| Requirement | Covered by | Proof |
|---|---|---|
| Lead frontend: design, build, ship features with high-quality UX | SvelteKit console, landing, lesson, add-in | Screenshots |
| Architect a high-scale, self-managed framework | `docs/frontend-architecture.md`, feature slices, tokens, typed client, UI lib | Doc + code |
| Complex security data → actionable insights via dashboards | F6 dashboards with insights + CTAs | Screenshots |
| Monitor, test, improve codebase for speed/stability | Sentry, web-vitals, Playwright, visual tests, perf budget | Reports |
| Optimisation across the lifecycle | Bundle analysis, route-level code splitting, Lighthouse | Report |
| Code reviews, docs, maintainability; mentoring | PR template, CONTRIBUTING, ADRs | Repo |
| Svelte w/ SvelteKit, TypeScript, Playwright, Chromatic, Sentry, Go, AWS | All | CI + proof |
| B2B SaaS stability and user trust | Error states, optimistic UI with rollback, audit trail | UI |
| Cybersecurity domain (phishing simulation, awareness training) | Product | — |
| Gmail add-ons / Outlook add-ins (preferred) | Outlook add-in task pane + manifest (Gmail documented as out of scope) | Screenshot |
| Go / cloud / distributed (preferred) | Go API + worker, SQS, Scheduler | Logs |

## 3. Architecture

```mermaid
flowchart LR
  admin[Security admin] --> ui[SvelteKit console<br/>CloudFront]
  ui -->|typed client| api[Go API Lambda]
  api --> ddb[(DynamoDB)]
  api -->|launch| sched[EventBridge Scheduler] -->|at time| api
  api -->|jobs| sqs[[SQS]] --> worker[Go delivery worker]
  worker -->|SMTP local| mailpit[Mailpit]
  worker -->|cloud| mbox[(S3 simulated mailbox)]
  emp[Employee] -->|click / pixel| api
  emp --> landing[Svelte landing + lesson]
  outlook[Outlook add-in task pane] -->|report| api
```

## 4. Repository layout

```
web/                    SvelteKit app (src/routes/(app)/…, src/routes/drill/…, src/lib/{ui,features,api,i18n})
web/.storybook/  web/src/stories/
addin/                  Outlook add-in (Svelte + Vite task pane, manifest.xml)
api/                    Go (cmd/api, cmd/worker, internal/{campaigns,templates,tracking,risk,store})
api/openapi.yaml
local/                  docker-compose.yml (mailpit, dynamodb-local, elasticmq)
infra/                  Terraform
docs/                   frontend-architecture.md, adr/, PORTFOLIO.md
```

## 5. Features (end-to-end)

### F1: Org admin login and directory import
- Demo admin login (simple JWT). CSV import of employees (name, email @corp.test, department, manager) with a preview and error rows, plus a groups view.
- **Accept:** 50 employees in 5 departments after import.

### F2: Template library and editor
- A template grid (fictional brand, category, difficulty 1–3, language). The editor has a subject, HTML body with merge tags (`{{first_name}}`, `{{tracking_link}}`) and red-flag annotations (the "teachable cues" shown later in the lesson). The live preview renders in a sandboxed iframe.
- **Accept:** create a template, and the preview renders the merge tags with sample data.

### F3: Campaign wizard
- Steps: template → targets (departments/groups, count preview) → schedule (now / date-time) → landing and lesson choice → review and launch. There are step validations, and the draft autosaves.
- "Launch now" enqueues delivery. "Schedule" creates an EventBridge one-time schedule (locally, an in-process scheduler).
- **Accept:** a launched campaign shows its status `sending` → `running`.

### F4: Delivery and tracking
- The worker renders the per-recipient email with a signed tracking link and pixel. It sends via SMTP to Mailpit (local) or writes the rendered `.eml`/HTML into the S3 simulated mailbox (cloud).
- Events are recorded as `sent`, `opened`, `clicked`, `submitted` (a fake form posts only a boolean) and `reported`.
- **Accept:** opening an email in Mailpit and clicking it records `opened` and `clicked`.

### F5: Landing page + micro-lesson
- `/drill/:token` says "This was a phishing drill by your security team" and highlights the red flags of *this* email (from the template annotations). A 3-question quiz follows; completion is recorded.
- **Accept:** quiz completion appears on the employee timeline.

### F6: Dashboards
- **Campaign results:** a funnel with rates and time-to-click distribution.
- **Org overview:** a department × metric heatmap, a trend over campaigns, and the top risky behaviours.
- **Employee risk score:** a weighted score from recent clicks, submits, reports and lessons.
- Each chart has an insight line and a CTA (Assign refresher lesson → creates lesson assignments).
- **Accept:** after the e2e test, the funnel numbers match the events, and the CTA creates assignments.

### F7: Outlook add-in "Report phishing"
- The task pane (Svelte) reads the current message's headers through Office.js (`X-Drill-Campaign`, `X-Drill-Recipient`) and posts the report. It shows a "Thanks, this was a drill, +1 point" or "Forwarded to security" message.
- For automated tests the task pane also runs standalone at `/addin/taskpane.html?mock=1` with a mocked Office context.
- **Accept:** the Playwright test in mock mode reports and the dashboard `reported` count increments. `docs/addin-sideload.md` explains sideloading into Outlook on the web.

### F8: Quality and monitoring
- Storybook stories for all `lib/ui` components and the key feature components, plus Chromatic (or the local visual snapshots). Sentry is wired (a test error page in dev). A Lighthouse budget runs on the dashboard.

## 6. Data model (DynamoDB single table)

| Item | PK | SK |
|---|---|---|
| Org | `ORG#1` | `META` |
| Employee | `ORG#1` | `EMP#<id>` |
| Template | `ORG#1` | `TPL#<id>` |
| Campaign | `ORG#1` | `CMP#<id>` |
| Recipient state | `CMP#<id>` | `RCP#<empId>` |
| Event | `CMP#<id>` | `EVT#<ts>#<empId>#<kind>` |
| Lesson | `EMP#<id>` | `LESSON#<id>` |

GSI1 indexes events by employee (`GSI1PK = EMP#<id>`) for timelines and risk.

## 7. Interfaces

See `api/openapi.yaml`:

| Group | Endpoints |
|---|---|
| Auth | `/api/auth/login` |
| Directory | `/api/employees` (+ `/import`) |
| Templates | `/api/templates` |
| Campaigns | `/api/campaigns` (+ `/:id/launch`, `/:id/results`) |
| Dashboards | `/api/dashboard/overview`, `/api/employees/:id/timeline` |
| Lessons | `/api/lessons/assign` |
| Reports | `/api/reports` |
| Simulated mailbox | `/api/mailbox` (cloud viewer) |
| Tracking | `/t/c/:token`, `/t/o/:token.png`, `/t/s/:token` |
| Health | `/healthz` |

## 8. Test plan

See CLAUDE.md §7.

## 9. Phase 1: Local

`docker compose up` (mailpit :8025, dynamodb-local, elasticmq) → Go API + worker → SvelteKit dev → add-in dev server → seed.

- [ ] `tests/`: Vitest, Storybook test-runner, Playwright (+ visual), Go tests, Lighthouse
- [ ] `screenshots/01-dashboard-overview.png`, `02-template-editor.png`, `03-campaign-wizard.png`, `04-mailpit-inbox.png`, `05-drill-landing-lesson.png`, `06-campaign-funnel.png`, `07-dept-heatmap.png`, `08-employee-risk.png`, `09-outlook-taskpane.png`, `10-storybook.png`, `11-dashboard-ja.png`
- [ ] `logs/delivery-worker.log`, `logs/tracking-events.json`, `docs/frontend-architecture.md`

## 10. Phase 2: AWS

| Local | AWS |
|---|---|
| SvelteKit dev | `adapter-static` build → S3 + CloudFront (SPA fallback) |
| Go servers | Lambda (API) + Lambda (worker, SQS trigger) + API Gateway HTTP API (CloudFront behaviours `/api/*`, `/t/*`) |
| dynamodb-local | DynamoDB |
| elasticmq | SQS |
| in-process scheduler | EventBridge Scheduler |
| Mailpit | S3 simulated mailbox + in-app viewer |

`scripts/deploy.sh`:
1. `terraform apply`.
2. Build and upload the web app and add-in.
3. Seed.
4. Playwright against CloudFront, using the mailbox viewer instead of Mailpit.
5. Launch one scheduled campaign 2 minutes ahead and capture it firing.

- [ ] `screenshots/01-cf-dashboard.png`, `02-cf-mailbox-viewer.png`, `03-cf-landing.png`, `04-cf-funnel.png`
- [ ] `logs/eventbridge-schedule-fired.log`, `logs/sqs-worker.log`, `resources.txt`
- [ ] `tests/playwright-cloud/`

## 11. Phase 3: Destroy

`terraform destroy` (after deleting the schedules and emptying the buckets).

`verify-destroyed.sh` checks for no CloudFront distribution, Lambdas, API Gateway API, DynamoDB table, SQS queues, schedules or S3 buckets.

## 12. Out of scope

Real email sending, Gmail add-on, SSO/SCIM, multi-org tenancy, and LMS integrations.
