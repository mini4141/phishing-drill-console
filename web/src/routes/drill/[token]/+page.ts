import { error } from '@sveltejs/kit';
import { getApi } from '$lib/api/client';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, params }) => {
  const { data } = await getApi(fetch).GET('/api/drill/{token}', { params: { path: { token: params.token } } });
  if (!data) error(404, 'Not found');
  return { drill: data, token: params.token };
};
