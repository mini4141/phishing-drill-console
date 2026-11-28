import { redirect } from '@sveltejs/kit';
import { session } from '$lib/features/auth/session.svelte';
import type { LayoutLoad } from './$types';

export const load: LayoutLoad = () => {
  if (!session.token) redirect(307, '/login');
};
