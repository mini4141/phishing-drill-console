<script lang="ts">
  import { invalidate } from '$app/navigation';
  import { onMount } from 'svelte';
  import { _ } from 'svelte-i18n';
  import StatusBadge from '$lib/features/campaigns/StatusBadge.svelte';
  import DeptHeatmap from '$lib/features/dashboard/DeptHeatmap.svelte';
  import ResultsFunnel from '$lib/features/dashboard/ResultsFunnel.svelte';
  import TimeToClick from '$lib/features/dashboard/TimeToClick.svelte';
  import { fmt } from '$lib/i18n';
  import { Card } from '$lib/ui';

  let { data } = $props();
  const r = $derived(data.results);
  const c = $derived(r.campaign);

  // Live results while the campaign is active.
  onMount(() => {
    const t = setInterval(() => {
      if (c.status !== 'completed') invalidate('app:campaign');
    }, 3000);
    return () => clearInterval(t);
  });
</script>

<svelte:head><title>{c.name} · {$_('app.name')}</title></svelte:head>

<div class="head">
  <div>
    <h1>{c.name}</h1>
    <p class="sub">
      {#if c.status === 'scheduled' && c.scheduled_at}
        {$_('campaigns.results.scheduledFor', { values: { when: $fmt.dateTime(c.scheduled_at) } })}
      {:else}
        {$_('campaigns.results.recipients', { values: { sent: r.funnel.sent, total: c.total } })}
      {/if}
      · {$_('campaigns.results.refresh')}
    </p>
  </div>
  <StatusBadge status={c.status} />
</div>

<div class="grid">
  <Card title={$_('campaigns.funnel.title')}>
    <ResultsFunnel funnel={r.funnel} />
    <p><a href="#by-dept">{$_('campaigns.funnel.cta')}</a></p>
  </Card>
  <Card title={$_('campaigns.ttc.title')}>
    <TimeToClick buckets={r.time_to_click} />
  </Card>
</div>
<div id="by-dept">
  <Card title={$_('campaigns.byDept.title')}>
    <DeptHeatmap rows={r.by_department} />
  </Card>
</div>

<style>
  .head {
    display: flex;
    justify-content: space-between;
    align-items: start;
    gap: var(--space-4);
  }
  .sub {
    margin: var(--space-1) 0 0;
    color: var(--color-muted);
  }
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(24rem, 1fr));
    gap: var(--space-4);
  }
</style>
