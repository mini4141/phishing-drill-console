# Contributing

- Conventional Commits (`feat:`, `fix:`, `test:`, `docs:`, `infra:`, `chore:`).
- Frontend changes follow [`docs/frontend-architecture.md`](docs/frontend-architecture.md); reviewers check against it.
- Every visible string goes through i18n (EN and JA). Dates and numbers go through `Intl`.
- One happy-path test per feature; run `scripts/test-all.sh` before pushing.
- Architecture decisions go in `docs/adr/` (one short file each); small choices go in `docs/DECISIONS.md`.
