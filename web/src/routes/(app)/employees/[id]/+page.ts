import { getApi, unwrap } from '$lib/api/client';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, params }) => ({
  timeline: unwrap(await getApi(fetch).GET('/api/employees/{id}/timeline', { params: { path: { id: params.id } } }))
});
