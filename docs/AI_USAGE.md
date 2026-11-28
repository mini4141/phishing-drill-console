# AI usage

This project was built with Claude Code working autonomously from `SPECS.md` and `CLAUDE.md`.

- **What the AI did:** scaffolding, Go API and worker, SvelteKit console, Outlook add-in, Terraform, scripts and docs.
- **How output was reviewed:** every phase ends with the full test suite (Go unit, Vitest, Storybook checks, Playwright e2e and visual), a green CI run, and screenshots captured by script from the running system.
- **Guard rails:** the safety rules in `CLAUDE.md` §11 (fictional brands, no credential capture, no real email) are covered by code paths and tests rather than trusted to review alone.
