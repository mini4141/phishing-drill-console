<script lang="ts">
  import { _ } from 'svelte-i18n';
  import StatusBadge from '$lib/features/campaigns/StatusBadge.svelte';
  import { fmt } from '$lib/i18n';
  import { Button, Card } from '$lib/ui';

  let { data } = $props();
  const tplName = (id: string) => data.templates.find((t) => t.id === id)?.name ?? id;
  const rows = $derived([...data.campaigns].reverse());
</script>

<svelte:head><title>{$_('campaigns.title')} · {$_('app.name')}</title></svelte:head>

<div class="head">
  <h1>{$_('campaigns.title')}</h1>
  <a href="/campaigns/new"><Button>{$_('campaigns.new')}</Button></a>
</div>
<Card>
  {#if rows.length === 0}
    <p>{$_('campaigns.empty')}</p>
  {:else}
    <table>
      <thead>
        <tr>
          <th scope="col">{$_('campaigns.col.name')}</th>
          <th scope="col">{$_('campaigns.col.status')}</th>
          <th scope="col">{$_('campaigns.col.template')}</th>
          <th scope="col">{$_('campaigns.col.targets')}</th>
          <th scope="col">{$_('campaigns.col.created')}</th>
        </tr>
      </thead>
      <tbody>
        {#each rows as c (c.id)}
          <tr>
            <td><a href="/campaigns/{c.id}">{c.name}</a></td>
            <td><StatusBadge status={c.status} /></td>
            <td>{tplName(c.template_id)}</td>
            <td>{c.departments.join(', ')}</td>
            <td>{$fmt.dateTime(c.created_at)}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</Card>

<style>
  .head {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  table {
    width: 100%;
    border-collapse: collapse;
  }
  th,
  td {
    text-align: left;
    padding: var(--space-2);
    border-bottom: 1px solid var(--color-border);
  }
</style>
