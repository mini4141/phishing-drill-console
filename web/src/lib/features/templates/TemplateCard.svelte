<script lang="ts">
  import { _ } from 'svelte-i18n';
  import type { Template } from '$lib/api/types';
  import { Badge, Card } from '$lib/ui';

  interface Props {
    template: Template;
  }
  let { template }: Props = $props();
  const tone = ['success', 'warning', 'danger'] as const;
</script>

<Card title={template.name}>
  <p class="brand">{template.brand} · {template.category}</p>
  <div class="row">
    <Badge tone={tone[template.difficulty - 1]}>{$_('templates.difficulty', { values: { level: template.difficulty } })}</Badge>
    <Badge tone="info">{template.language.toUpperCase()}</Badge>
    <a href="/templates/{template.id}">{$_('templates.edit')}</a>
  </div>
</Card>

<style>
  .brand {
    margin: 0 0 var(--space-3);
    color: var(--color-muted);
  }
  .row {
    display: flex;
    gap: var(--space-2);
    align-items: center;
    flex-wrap: wrap;
  }
  a {
    margin-left: auto;
  }
</style>
