<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import TemplatePreview from '$lib/features/templates/TemplatePreview.svelte';

  const { Story } = defineMeta({
    title: 'Features/TemplatePreview',
    component: TemplatePreview,
    tags: ['autodocs'],
    args: { subject: 'Your parcel is waiting, {{first_name}}', html: '<p>Hi {{first_name}}, your parcel is on hold.</p><p><a href="{{tracking_link}}">Reschedule</a></p>' }
  });
</script>

<Story name="Default" />
