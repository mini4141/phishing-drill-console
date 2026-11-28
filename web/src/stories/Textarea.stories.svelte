<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import Textarea from '$lib/ui/Textarea.svelte';

  const { Story } = defineMeta({ title: 'UI/Textarea', component: Textarea, tags: ['autodocs'], args: { label: 'HTML body', rows: 4 } });
</script>

<Story name="Default" />
<Story name="Monospace" args={{ mono: true, value: '<p>Hi {{first_name}}</p>' }} />
