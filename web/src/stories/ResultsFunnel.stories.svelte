<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import { expect, within } from 'storybook/test';
  import ResultsFunnel from '$lib/features/dashboard/ResultsFunnel.svelte';

  const { Story } = defineMeta({
    title: 'Features/ResultsFunnel',
    component: ResultsFunnel,
    tags: ['autodocs'],
    args: { funnel: { sent: 10, opened: 7, clicked: 3, submitted: 1, reported: 2 } }
  });
</script>

<Story
  name="Default"
  play={async ({ canvasElement }) => {
    await expect(within(canvasElement).getByTestId('funnel-clicked')).toHaveTextContent('3');
  }}
/>
