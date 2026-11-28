import { getApi, unwrap } from '$lib/api/client';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch }) => {
  const api = getApi(fetch);
  const [campaigns, templates] = await Promise.all([api.GET('/api/campaigns'), api.GET('/api/templates')]);
  return { campaigns: unwrap(campaigns), templates: unwrap(templates) };
};
