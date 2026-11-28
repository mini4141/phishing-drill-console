<script lang="ts">
  import { _ } from 'svelte-i18n';
  import type { DeptRow } from '$lib/api/types';
  import { fmt } from '$lib/i18n';

  interface Props {
    rows: DeptRow[];
  }
  let { rows }: Props = $props();

  const cols = [
    { key: 'opened', tone: 'info' },
    { key: 'clicked', tone: 'danger' },
    { key: 'submitted', tone: 'danger' },
    { key: 'reported', tone: 'success' }
  ] as const;

  const rate = (r: DeptRow, k: (typeof cols)[number]['key']) => (r.sent ? r[k] / r.sent : 0);
  // Capped so text stays readable on top of the tint in both themes.
  const tint = (tone: string, v: number) =>
    `background: color-mix(in srgb, var(--color-${tone}) ${Math.round(Math.min(v, 1) * 45)}%, var(--color-surface))`;
</script>

<table class="heat">
  <thead>
    <tr>
      <th scope="col">{$_('common.department')}</th>
      {#each cols as c (c.key)}<th scope="col">{$_(`dashboard.heatmap.${c.key}`)}</th>{/each}
    </tr>
  </thead>
  <tbody>
    {#each rows as r (r.department)}
      <tr>
        <th scope="row">{r.department}</th>
        {#each cols as c (c.key)}
          <td style={tint(c.tone, rate(r, c.key))} data-testid="heat-{r.department}-{c.key}">{$fmt.percent(rate(r, c.key))}</td>
        {/each}
      </tr>
    {/each}
  </tbody>
</table>

<style>
  .heat {
    width: 100%;
    border-collapse: separate;
    border-spacing: 3px;
  }
  th {
    text-align: left;
    font-weight: 600;
    padding: var(--space-1) var(--space-2);
  }
  td {
    text-align: center;
    padding: var(--space-2);
    border-radius: 6px;
    color: var(--color-text);
  }
</style>
