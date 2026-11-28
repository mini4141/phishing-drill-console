<script lang="ts">
  import { _ } from 'svelte-i18n';
  import TemplateCard from '$lib/features/templates/TemplateCard.svelte';
  import { Button } from '$lib/ui';

  let { data } = $props();
</script>

<svelte:head><title>{$_('templates.title')} · {$_('app.name')}</title></svelte:head>

<div class="head">
  <h1>{$_('templates.title')}</h1>
  <a href="/templates/new"><Button>{$_('templates.new')}</Button></a>
</div>
{#if data.templates.length === 0}
  <p>{$_('templates.empty')}</p>
{:else}
  <div class="grid">
    {#each data.templates as t (t.id)}<TemplateCard template={t} />{/each}
  </div>
{/if}

<style>
  .head {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(18rem, 1fr));
    gap: var(--space-4);
  }
</style>
