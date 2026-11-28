import { getApi, unwrap } from '$lib/api/client';
import type { Template } from '$lib/api/types';
import type { PageLoad } from './$types';

const blank: Template = {
  name: '',
  brand: '',
  category: '',
  difficulty: 1,
  language: 'en',
  subject: '',
  body_html: '<p>Hi {{first_name}},</p>\n<p><a href="{{tracking_link}}">Open</a></p>',
  red_flags: []
};

export const load: PageLoad = async ({ fetch, params }) => ({
  template: params.id === 'new' ? blank : unwrap(await getApi(fetch).GET('/api/templates/{id}', { params: { path: { id: params.id } } }))
});
