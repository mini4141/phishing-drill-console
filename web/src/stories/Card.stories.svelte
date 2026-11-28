<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import Card from '$lib/ui/Card.svelte';

  const { Story } = defineMeta({ title: 'UI/Card', component: Card, tags: ['autodocs'] });
</script>

<Story name="Default" args={{ title: 'Card title' }}>
  {#snippet template({ children: _c, ...args })}<Card {...args}><p>Card content goes here.</p></Card>{/snippet}
</Story>
