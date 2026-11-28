import { getApi, unwrap } from '$lib/api/client';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, params, depends }) => {
  depends('app:campaign');
  const results = unwrap(await getApi(fetch).GET('/api/campaigns/{id}/results', { params: { path: { id: params.id } } }));
  return { results };
};
