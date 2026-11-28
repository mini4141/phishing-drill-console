import { setupI18n } from '$lib/i18n';
import type { LayoutLoad } from './$types';

// SPA: the app is served from S3 + CloudFront and talks to the Go API on the same origin.
export const ssr = false;
export const prerender = false;

export const load: LayoutLoad = async () => {
  await setupI18n();
};
