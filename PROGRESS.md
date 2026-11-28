# PROGRESS

Resume from the first unticked item. Phase gates are in `CLAUDE.md` §5.

## Phase 0: scaffold
- [x] repo layout, README, PROGRESS, docs/DECISIONS.md, .gitignore, .gitattributes, .env.example, CI workflow

## SPECS §2 coverage matrix (tick when running code + proof exist)
- [ ] Lead frontend: design, build, ship features with high-quality UX (SvelteKit console, landing, lesson, add-in)
- [ ] Self-managed framework (`docs/frontend-architecture.md`, feature slices, tokens, typed client, UI lib)
- [ ] Complex security data → actionable insights via dashboards (F6 insights + CTAs)
- [ ] Monitor/test/improve for speed and stability (Sentry, web-vitals, Playwright, visual tests, perf budget)
- [ ] Optimisation across lifecycle (bundle analysis, route code splitting, Lighthouse)
- [ ] Code reviews, docs, maintainability (PR template, CONTRIBUTING, ADRs)
- [ ] Svelte/SvelteKit, TypeScript, Playwright, Chromatic, Sentry, Go, AWS (CI + proof)
- [ ] B2B SaaS stability and trust (error states, optimistic UI with rollback, audit trail)
- [ ] Cybersecurity domain (phishing simulation, awareness training)
- [ ] Outlook add-in task pane + manifest (Gmail documented as out of scope)
- [ ] Go / cloud / distributed (Go API + worker, SQS, Scheduler)

## Phase 1: local
- [ ] F1 login + CSV directory import (50 employees, 5 departments)
- [ ] F2 template library + editor + sandboxed preview
- [ ] F3 campaign wizard, launch now / schedule
- [ ] F4 delivery worker + tracking (Mailpit)
- [ ] F5 landing + micro-lesson + quiz
- [ ] F6 dashboards (funnel, heatmap, trend, risk, insights + CTA)
- [ ] F7 Outlook add-in (task pane, manifest, mock mode, sideload doc)
- [ ] F8 Storybook + visual snapshots + Sentry + Lighthouse budget
- [ ] `tests/`: Vitest, Storybook checks, Playwright (+ visual), Go tests, Lighthouse
- [ ] screenshots 01-dashboard-overview, 02-template-editor, 03-campaign-wizard, 04-mailpit-inbox, 05-drill-landing-lesson, 06-campaign-funnel, 07-dept-heatmap, 08-employee-risk, 09-outlook-taskpane, 10-storybook, 11-dashboard-ja
- [ ] `logs/delivery-worker.log`, `logs/tracking-events.json`, `docs/frontend-architecture.md`
- [ ] `scripts/test-all.sh` green, CI green on `main`, proof index complete

## Phase 2: AWS
- [ ] `aws sts get-caller-identity` ok
- [ ] `scripts/deploy.sh` ok (terraform apply, upload web + add-in, seed, cloud e2e, scheduled launch)
- [ ] screenshots 01-cf-dashboard, 02-cf-mailbox-viewer, 03-cf-landing, 04-cf-funnel
- [ ] `logs/eventbridge-schedule-fired.log`, `logs/sqs-worker.log`, `resources.txt`
- [ ] `tests/playwright-cloud/`

## Phase 3: destroy
- [ ] `scripts/destroy.sh` ok
- [ ] `scripts/verify-destroyed.sh` ok, output in `proof/phase3-destroy/verify-destroyed.txt`

## Phase 4: write-up
- [ ] `docs/PORTFOLIO.md`, `README.md`, `docs/AI_USAGE.md`, everything pushed
