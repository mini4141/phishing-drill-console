import { getApi, unwrap } from '$lib/api/client';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch }) => ({ employees: unwrap(await getApi(fetch).GET('/api/employees')) });
