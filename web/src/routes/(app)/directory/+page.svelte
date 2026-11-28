<script lang="ts">
  import { _ } from 'svelte-i18n';
  import CsvImport from '$lib/features/directory/CsvImport.svelte';
  import { Badge, Card } from '$lib/ui';

  let { data } = $props();
  const groups = $derived(
    Object.entries(Object.groupBy(data.employees, (e) => e.department))
      .map(([department, list]) => ({ department, count: list?.length ?? 0 }))
      .sort((a, b) => a.department.localeCompare(b.department))
  );
</script>

<svelte:head><title>{$_('directory.title')} · {$_('app.name')}</title></svelte:head>

<h1>{$_('directory.title')}</h1>
<CsvImport />
<Card title={$_('directory.groups')}>
  <div class="groups" data-testid="groups">
    {#each groups as g (g.department)}<Badge tone="info">{g.department}: {g.count}</Badge>{/each}
  </div>
</Card>
<Card title="{$_('directory.people')} ({data.employees.length})">
  <table data-testid="employee-table">
    <thead>
      <tr>
        <th scope="col">{$_('directory.col.name')}</th>
        <th scope="col">{$_('directory.col.email')}</th>
        <th scope="col">{$_('directory.col.department')}</th>
        <th scope="col">{$_('directory.col.manager')}</th>
      </tr>
    </thead>
    <tbody>
      {#each data.employees as e (e.id)}
        <tr>
          <td><a href="/employees/{e.id}">{e.name}</a></td>
          <td>{e.email}</td>
          <td>{e.department}</td>
          <td>{e.manager}</td>
        </tr>
      {/each}
    </tbody>
  </table>
</Card>

<style>
  .groups {
    display: flex;
    gap: var(--space-2);
    flex-wrap: wrap;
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
