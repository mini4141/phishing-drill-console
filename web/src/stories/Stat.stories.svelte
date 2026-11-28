<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import Stat from '$lib/ui/Stat.svelte';

  const { Story } = defineMeta({ title: 'UI/Stat', component: Stat, tags: ['autodocs'], args: { label: 'Click rate', value: '25%', hint: 'Last 3 campaigns' } });
</script>

<Story name="Default" />
