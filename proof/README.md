# Proof index

Every artifact is produced by a script (`scripts/test-all.sh`, `scripts/capture-proof.sh`, `scripts/deploy.sh`, `scripts/verify-destroyed.sh`) and shows the system working with real data flowing through it. AWS account IDs, keys and tokens are redacted.

## Phase 1: local (Docker stand-ins, no AWS calls)

| Artifact | What it proves |
|---|---|
| [`screenshots/01-dashboard-overview.png`](phase1-local/screenshots/01-dashboard-overview.png) | Org dashboard: stats, insights with "assign refresher" CTAs, heatmap, trend, behaviours, risky employees |
| [`screenshots/02-template-editor.png`](phase1-local/screenshots/02-template-editor.png) | Template editor with merge tags rendered in the sandboxed live preview |
| [`screenshots/03-campaign-wizard.png`](phase1-local/screenshots/03-campaign-wizard.png) | Campaign wizard (targets step with live recipient count) |
| [`screenshots/04-mailpit-inbox.png`](phase1-local/screenshots/04-mailpit-inbox.png) | Simulated phishing emails delivered by the worker to Mailpit |
| [`screenshots/05-drill-landing-lesson.png`](phase1-local/screenshots/05-drill-landing-lesson.png) | "This was a phishing drill" landing page, red flags of this email, completed quiz |
| [`screenshots/06-campaign-funnel.png`](phase1-local/screenshots/06-campaign-funnel.png) | Campaign funnel sent → opened → clicked → reported with time-to-click |
| [`screenshots/07-dept-heatmap.png`](phase1-local/screenshots/07-dept-heatmap.png) | Department × metric heatmap |
| [`screenshots/08-employee-risk.png`](phase1-local/screenshots/08-employee-risk.png) | Employee risk score and timeline including quiz completion |
| [`screenshots/09-outlook-taskpane.png`](phase1-local/screenshots/09-outlook-taskpane.png) | Outlook add-in task pane (mock Office context) after "Report phishing" |
| [`screenshots/10-storybook.png`](phase1-local/screenshots/10-storybook.png) | Storybook (static build) |
| [`screenshots/11-dashboard-ja.png`](phase1-local/screenshots/11-dashboard-ja.png) | The same dashboard in Japanese |
| [`logs/delivery-worker.log`](phase1-local/logs/delivery-worker.log) | Structured JSON log of the delivery worker (launch, deliver, running) |
| [`logs/tracking-events.json`](phase1-local/logs/tracking-events.json) | Events recorded for the captured campaign (sent, opened, clicked, reported, lesson_completed) |
| [`logs/campaign-results.json`](phase1-local/logs/campaign-results.json) | Funnel numbers that match those events |
| [`logs/api.log`](phase1-local/logs/api.log) | API access log (tokens are never logged) |
| [`tests/go-test.log`](phase1-local/tests/go-test.log) | Go unit tests: token signing, template merge, risk score |
| [`tests/vitest-junit.xml`](phase1-local/tests/vitest-junit.xml) | Vitest + Testing Library: wizard validation, funnel, template preview sandbox |
| [`tests/playwright-e2e-junit.xml`](phase1-local/tests/playwright-e2e-junit.xml) + [report](phase1-local/tests/playwright-report/index.html) | E2E: import → template → wizard → Mailpit → click → lesson → add-in report → funnel → CTA, plus axe checks |
| [`tests/playwright-visual-junit.xml`](phase1-local/tests/playwright-visual-junit.xml) | Visual snapshots (dashboard, wizard, editor in light and dark) and every Storybook story: play functions, axe, snapshots |
| [`tests/lighthouse/summary.txt`](phase1-local/tests/lighthouse/summary.txt) | Lighthouse on the signed-in dashboard (performance, accessibility, budget) |
| [`tests/bundle-report.txt`](phase1-local/tests/bundle-report.txt) | Bundle analysis and performance budget (Chart.js is a lazy chunk) |
| `tests/svelte-check.log`, `lint.log`, `web-build.log`, `storybook-build.log` | Type check, lint and builds |

## Phase 2: AWS (ap-southeast-2)

| Artifact | What it proves |
|---|---|
| [`resources.txt`](phase2-cloud/resources.txt) | Deployed CloudFront, Lambda, API Gateway, DynamoDB, SQS, Scheduler, S3, log groups |
| [`screenshots/01-cf-dashboard.png`](phase2-cloud/screenshots/01-cf-dashboard.png) | Console served by CloudFront with real data |
| [`screenshots/02-cf-mailbox-viewer.png`](phase2-cloud/screenshots/02-cf-mailbox-viewer.png) | Simulated delivery: emails rendered from the S3 mailbox |
| [`screenshots/03-cf-landing.png`](phase2-cloud/screenshots/03-cf-landing.png) | Drill landing + lesson through CloudFront |
| [`screenshots/04-cf-funnel.png`](phase2-cloud/screenshots/04-cf-funnel.png) | Campaign funnel computed from DynamoDB events |
| [`screenshots/05-cloudwatch-lambda-invocations.png`](phase2-cloud/screenshots/05-cloudwatch-lambda-invocations.png) | CloudWatch metric graph rendered from the CLI |
| [`logs/eventbridge-schedule-fired.log`](phase2-cloud/logs/eventbridge-schedule-fired.log) | One-time schedule created, fired, campaign went to running |
| [`logs/sqs-worker.log`](phase2-cloud/logs/sqs-worker.log) | Worker Lambda handling launch and deliver jobs from SQS |
| [`logs/terraform-apply.log`](phase2-cloud/logs/terraform-apply.log) | Terraform apply output |
| [`tests/playwright-cloud/`](phase2-cloud/tests/playwright-cloud/run.log) | The e2e flow against CloudFront (mailbox viewer instead of Mailpit) |

## Phase 3: destroy

See [`phase3-destroy/verify-destroyed.txt`](phase3-destroy/verify-destroyed.txt).
