import { browser } from '$app/environment';
import createClient, { type Middleware } from 'openapi-fetch';
import { session } from '$lib/features/auth/session.svelte';
import type { paths } from './schema';

const auth: Middleware = {
  onRequest({ request }) {
    if (session.token) request.headers.set('Authorization', `Bearer ${session.token}`);
    return request;
  },
  onResponse({ response }) {
    if (response.status === 401 && browser && session.token) {
      session.logout();
      location.assign('/login');
    }
    return response;
  }
};

/** Typed API client. In `load` functions pass SvelteKit's `fetch`. */
export function getApi(fetch: typeof globalThis.fetch = globalThis.fetch) {
  const client = createClient<paths>({ baseUrl: browser ? location.origin : 'http://localhost', fetch: (r) => fetch(r) });
  client.use(auth);
  return client;
}

export class ApiError extends Error {
  constructor(
    message: string,
    public status: number
  ) {
    super(message);
  }
}

/** Unwrap an openapi-fetch result or throw an ApiError. */
export function unwrap<T>(res: { data?: T; error?: unknown; response: Response }): T {
  if (res.data === undefined) {
    const msg = (res.error as { error?: string } | undefined)?.error ?? res.response.statusText;
    throw new ApiError(msg, res.response.status);
  }
  return res.data;
}
