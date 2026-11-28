import { getApi, unwrap } from '$lib/api/client';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch }) => {
  const api = getApi(fetch);
  const [templates, employees] = await Promise.all([api.GET('/api/templates'), api.GET('/api/employees')]);
  return { templates: unwrap(templates), employees: unwrap(employees) };
};
