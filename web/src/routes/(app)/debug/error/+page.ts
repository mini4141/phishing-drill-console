import { dev } from '$app/environment';
import { error } from '@sveltejs/kit';
import type { PageLoad } from './$types';

/** Dev-only route that throws, to verify the error boundary and Sentry capture. */
export const load: PageLoad = () => {
  if (!dev) error(404, 'Not found');
  throw new Error('Test error from /debug/error');
};
