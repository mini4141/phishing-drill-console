<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import Stepper from '$lib/ui/Stepper.svelte';

  const { Story } = defineMeta({ title: 'UI/Stepper', component: Stepper, tags: ['autodocs'], args: { steps: ['Template', 'Targets', 'Schedule', 'Review'], current: 1 } });
</script>

<Story name="Second step" />
