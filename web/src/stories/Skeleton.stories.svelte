<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import Skeleton from '$lib/ui/Skeleton.svelte';

  const { Story } = defineMeta({ title: 'UI/Skeleton', component: Skeleton, tags: ['autodocs'], args: { height: '2rem', width: '16rem' } });
</script>

<Story name="Default" />
