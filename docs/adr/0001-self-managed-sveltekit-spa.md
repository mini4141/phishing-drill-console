# ADR 0001: SvelteKit as a static SPA on a Go API

**Status:** accepted

**Context.** The console, drill landing page and add-in task pane are all Svelte. The backend is Go on Lambda. Server-side rendering would add a Node runtime to operate for no user benefit in an authenticated console.

**Decision.** Build SvelteKit with `adapter-static` and `ssr = false`, served from S3 + CloudFront. Data comes from `load` functions using a typed client generated from `api/openapi.yaml`. CloudFront routes `/api/*` and `/t/*` to the API.

**Consequences.** One origin for the app and API (no CORS). Deep links rely on an SPA fallback. Tracking links are served by the API, so they work without the web app.
