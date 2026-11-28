<script lang="ts">
  import { _ } from 'svelte-i18n';
  import type { RiskyEmployee } from '$lib/api/types';
  import { Badge } from '$lib/ui';

  interface Props {
    rows: RiskyEmployee[];
  }
  let { rows }: Props = $props();
  const tone = { low: 'success', medium: 'warning', high: 'danger' } as const;
</script>

{#if rows.length === 0}
  <p>{$_('dashboard.risky.none')}</p>
{:else}
  <table>
    <thead>
      <tr>
        <th scope="col">{$_('directory.col.name')}</th>
        <th scope="col">{$_('directory.col.department')}</th>
        <th scope="col">{$_('dashboard.risky.score')}</th>
      </tr>
    </thead>
    <tbody>
      {#each rows as r (r.employee_id)}
        <tr>
          <td><a href="/employees/{r.employee_id}">{r.name}</a></td>
          <td>{r.department}</td>
          <td><Badge tone={tone[r.level]}>{r.score} · {$_(`employee.level.${r.level}`)}</Badge></td>
        </tr>
      {/each}
    </tbody>
  </table>
{/if}

<style>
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
