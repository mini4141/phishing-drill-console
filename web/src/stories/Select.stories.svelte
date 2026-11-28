<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import Select from '$lib/ui/Select.svelte';

  const { Story } = defineMeta({
    title: 'UI/Select',
    component: Select,
    tags: ['autodocs'],
    args: { label: 'Department', options: [{ value: 'fin', label: 'Finance' }, { value: 'sal', label: 'Sales' }] }
  });
</script>

<Story name="Default" />
