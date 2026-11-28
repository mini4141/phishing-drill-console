<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import { expect, fn, userEvent, within } from 'storybook/test';
  import InsightCard from '$lib/features/dashboard/InsightCard.svelte';

  const { Story } = defineMeta({
    title: 'Features/InsightCard',
    component: InsightCard,
    tags: ['autodocs'],
    args: { text: 'Finance clicked 2× more than average.', ctaLabel: 'Assign refresher lesson to Finance', onaction: fn() }
  });
</script>

<Story
  name="Idle"
  play={async ({ canvasElement, args }) => {
    await userEvent.click(within(canvasElement).getByRole('button', { name: /Assign refresher/ }));
    await expect(args.onaction).toHaveBeenCalled();
  }}
/>
<Story name="Busy" args={{ state: 'busy' }} />
<Story name="Done" args={{ state: 'done', doneText: 'Assigned to 10 employees' }} />
<Story name="Error (rolled back)" args={{ state: 'error', errorText: 'Could not assign the lesson. Nothing was changed.' }} />
