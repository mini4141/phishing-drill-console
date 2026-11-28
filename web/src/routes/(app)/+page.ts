import { getApi, unwrap } from '$lib/api/client';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch }) => {
  const overview = unwrap(await getApi(fetch).GET('/api/dashboard/overview'));
  return { overview };
};
