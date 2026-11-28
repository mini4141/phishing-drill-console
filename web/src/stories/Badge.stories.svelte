<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import Badge from '$lib/ui/Badge.svelte';

  const { Story } = defineMeta({ title: 'UI/Badge', component: Badge, tags: ['autodocs'] });
</script>

<Story name="Tones">
  {#snippet template()}
    <div style="display:flex;gap:8px">
      <Badge tone="neutral">Neutral</Badge><Badge tone="success">Success</Badge><Badge tone="warning">Warning</Badge>
      <Badge tone="danger">Danger</Badge><Badge tone="info">Info</Badge>
    </div>
  {/snippet}
</Story>
