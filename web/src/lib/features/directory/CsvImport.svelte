<script lang="ts">
  import { invalidateAll } from '$app/navigation';
  import { _ } from 'svelte-i18n';
  import { getApi } from '$lib/api/client';
  import type { ImportResult } from '$lib/api/types';
  import { Alert, Button, Card } from '$lib/ui';

  let csv = $state('');
  let preview = $state<ImportResult | null>(null);
  let done = $state<number | null>(null);
  let busy = $state(false);

  async function choose(e: Event) {
    const file = (e.currentTarget as HTMLInputElement).files?.[0];
    if (!file) return;
    csv = await file.text();
    done = null;
    const res = await getApi().POST('/api/employees/import', { body: { csv, dry_run: true } });
    preview = res.data ?? null;
  }

  async function run() {
    busy = true;
    const res = await getApi().POST('/api/employees/import', { body: { csv, dry_run: false } });
    busy = false;
    if (res.data) {
      done = res.data.imported;
      preview = null;
      await invalidateAll();
    }
  }
</script>

<Card title={$_('directory.import.title')}>
  <div class="box">
    <p class="hint">{$_('directory.import.hint')}</p>
    <label>
      {$_('directory.import.choose')}
      <input type="file" accept=".csv,text/csv" onchange={choose} data-testid="csv-input" />
    </label>

    {#if preview}
      <p data-testid="import-summary">{$_('directory.import.rows', { values: { ok: preview.imported, bad: preview.errors } })}</p>
      {#if preview.errors}
        <ul class="errors">
          {#each preview.rows.filter((r) => r.error) as r (r.line)}
            <li>{$_('directory.import.line', { values: { line: r.line } })}: {$_(`directory.import.err.${r.error}`)}</li>
          {/each}
        </ul>
      {/if}
      <Button loading={busy} disabled={preview.imported === 0} onclick={run}>
        {$_('directory.import.run', { values: { count: preview.imported } })}
      </Button>
    {/if}
    {#if done !== null}<Alert tone="success">{$_('directory.import.done', { values: { count: done } })}</Alert>{/if}
  </div>
</Card>

<style>
  .box {
    display: grid;
    gap: var(--space-3);
    justify-items: start;
  }
  .hint {
    margin: 0;
    color: var(--color-muted);
  }
  .errors {
    margin: 0;
    color: var(--color-danger);
  }
</style>
