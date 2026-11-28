import { getApi, unwrap } from '$lib/api/client';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch }) => ({ mailbox: unwrap(await getApi(fetch).GET('/api/mailbox', { params: { query: {} } })) });
