import { handleErrorWithSentry } from '@sentry/sveltekit';
import { initSentry, logWebVitals } from '$lib/monitoring';

initSentry();
logWebVitals();

export const handleError = handleErrorWithSentry(({ error, status }) => {
  console.error(error);
  return { message: status === 404 ? 'Not found' : 'Unexpected error' };
});
