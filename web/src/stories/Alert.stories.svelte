<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import Alert from '$lib/ui/Alert.svelte';

  const { Story } = defineMeta({ title: 'UI/Alert', component: Alert, tags: ['autodocs'] });
</script>

<Story name="Tones">
  {#snippet template()}
    <div style="display:grid;gap:8px">
      <Alert tone="info">Information</Alert><Alert tone="success">Saved</Alert>
      <Alert tone="warning">Careful</Alert><Alert tone="danger">Something failed</Alert>
    </div>
  {/snippet}
</Story>
