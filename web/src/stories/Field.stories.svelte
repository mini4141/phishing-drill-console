<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import { expect, userEvent, within } from 'storybook/test';
  import Field from '$lib/ui/Field.svelte';

  const { Story } = defineMeta({ title: 'UI/Field', component: Field, tags: ['autodocs'], args: { label: 'Email' } });
</script>

<Story
  name="Default"
  play={async ({ canvasElement }) => {
    const input = within(canvasElement).getByLabelText('Email');
    await userEvent.type(input, 'a@corp.test');
    await expect(input).toHaveValue('a@corp.test');
  }}
/>
<Story name="With error" args={{ error: 'Enter a valid email.' }} />
