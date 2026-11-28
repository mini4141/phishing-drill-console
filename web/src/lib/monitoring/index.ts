import * as Sentry from '@sentry/sveltekit';
import { onCLS, onINP, onLCP } from 'web-vitals';

/** Sentry is initialised only when PUBLIC_SENTRY_DSN is set at build time. */
export function initSentry() {
  const dsn = import.meta.env.PUBLIC_SENTRY_DSN as string | undefined;
  if (dsn) Sentry.init({ dsn, tracesSampleRate: 0.1, environment: import.meta.env.MODE });
  return Boolean(dsn);
}

/** Log Core Web Vitals to the console (and to Sentry as breadcrumbs when enabled). */
export function logWebVitals() {
  const report = (m: { name: string; value: number; rating: string }) => {
    console.info('[web-vitals]', m.name, Math.round(m.value * 100) / 100, m.rating);
    Sentry.addBreadcrumb({ category: 'web-vitals', message: m.name, data: { value: m.value, rating: m.rating } });
  };
  onLCP(report);
  onCLS(report);
  onINP(report);
}

export const captureError = (e: unknown) => Sentry.captureException(e);
