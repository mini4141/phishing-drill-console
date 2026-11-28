import { getApi, unwrap } from '$lib/api/client';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch }) => ({ templates: unwrap(await getApi(fetch).GET('/api/templates')) });
