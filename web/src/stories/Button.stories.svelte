<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import { expect, fn, userEvent, within } from 'storybook/test';
  import Button from '$lib/ui/Button.svelte';

  const { Story } = defineMeta({ title: 'UI/Button', component: Button, tags: ['autodocs'], args: { onclick: fn() } });
</script>

<Story
  name="Primary"
  play={async ({ canvasElement, args }) => {
    await userEvent.click(within(canvasElement).getByRole('button', { name: 'Save' }));
    await expect(args.onclick).toHaveBeenCalled();
  }}
>
  {#snippet template({ children: _c, ...args })}<Button {...args}>Save</Button>{/snippet}
</Story>
<Story name="Secondary" args={{ variant: 'secondary' }}>
  {#snippet template({ children: _c, ...args })}<Button {...args}>Cancel</Button>{/snippet}
</Story>
<Story name="Danger" args={{ variant: 'danger' }}>
  {#snippet template({ children: _c, ...args })}<Button {...args}>Delete</Button>{/snippet}
</Story>
<Story name="Loading" args={{ loading: true }}>
  {#snippet template({ children: _c, ...args })}<Button {...args}>Saving</Button>{/snippet}
</Story>
