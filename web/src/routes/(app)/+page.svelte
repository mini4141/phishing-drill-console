<script lang="ts">
  import { _ } from 'svelte-i18n';
  import { getApi } from '$lib/api/client';
  import type { Insight } from '$lib/api/types';
  import DeptHeatmap from '$lib/features/dashboard/DeptHeatmap.svelte';
  import InsightCard from '$lib/features/dashboard/InsightCard.svelte';
  import RiskTable from '$lib/features/dashboard/RiskTable.svelte';
  import TrendChart from '$lib/features/dashboard/TrendChart.svelte';
  import { fmt } from '$lib/i18n';
  import { Card, Stat } from '$lib/ui';

  let { data } = $props();
  const o = $derived(data.overview);

  type CtaState = { state: 'idle' | 'busy' | 'done' | 'error'; count: number };
  let cta = $state<Record<string, CtaState>>({});

  const insightText = (i: Insight) =>
    $_(`dashboard.insights.${i.kind}`, {
      values: { department: i.department ?? '', ratio: i.ratio ?? 0, rate: $fmt.percent(i.rate), average: $fmt.percent(i.average) }
    });

  // Optimistic: show the busy state at once; roll back to an error (nothing changed) if the API fails.
  async function assign(department: string) {
    cta[department] = { state: 'busy', count: 0 };
    const res = await getApi().POST('/api/lessons/assign', { body: { department } });
    cta[department] = res.data ? { state: 'done', count: res.data.assigned } : { state: 'error', count: 0 };
  }

  const behaviourTotal = $derived(Math.max(1, ...o.behaviours.map((b) => b.count)));
</script>

<svelte:head><title>{$_('nav.dashboard')} · {$_('app.name')}</title></svelte:head>

<div>
  <h1>{$_('dashboard.title')}</h1>
  <p class="sub">{$_('dashboard.subtitle')}</p>
</div>

<div class="stats">
  <Stat label={$_('dashboard.stat.employees')} value={$fmt.number(o.employees)} />
  <Stat label={$_('dashboard.stat.campaigns')} value={$fmt.number(o.campaigns)} />
  <Stat label={$_('dashboard.stat.clickRate')} value={$fmt.percent(o.click_rate)} />
  <Stat label={$_('dashboard.stat.reportRate')} value={$fmt.percent(o.report_rate)} />
</div>

<Card title={$_('dashboard.insights.title')}>
  <div class="insights" data-testid="insights">
    {#each o.insights as i (i.kind + (i.department ?? ''))}
      {#if i.kind === 'dept_high_click' && i.department}
        {@const dept = i.department}
        <InsightCard
          text={insightText(i)}
          ctaLabel={$_('dashboard.insights.assign', { values: { department: dept } })}
          state={cta[dept]?.state}
          doneText={$_('dashboard.insights.assigned', { values: { count: cta[dept]?.count ?? 0 } })}
          errorText={$_('dashboard.insights.assignFailed')}
          onaction={() => assign(dept)}
        />
      {:else}
        <div class="plain"><p>{insightText(i)}</p></div>
      {/if}
    {:else}
      <p>{$_('dashboard.insights.none')}</p>
    {/each}
  </div>
</Card>

<div class="grid">
  <Card title={$_('dashboard.heatmap.title')}>
    <DeptHeatmap rows={o.departments} />
    <p class="so-what">{$_('dashboard.heatmap.soWhat')}</p>
  </Card>
  <Card title={$_('dashboard.trend.title')}>
    <TrendChart points={o.trend} />
    <p class="so-what">{$_('dashboard.trend.soWhat')}</p>
  </Card>
  <Card title={$_('dashboard.behaviours.title')}>
    <ul class="bars">
      {#each o.behaviours as b (b.kind)}
        <li>
          <span>{$_(`dashboard.behaviours.${b.kind}`)}</span>
          <span class="bar" style:width="{(b.count / behaviourTotal) * 100}%"></span>
          <strong>{b.count}</strong>
        </li>
      {/each}
    </ul>
  </Card>
  <Card title={$_('dashboard.risky.title')}>
    <RiskTable rows={o.risky_employees} />
  </Card>
</div>

<style>
  .sub {
    color: var(--color-muted);
    margin: var(--space-1) 0 0;
  }
  .stats {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr));
    gap: var(--space-4);
  }
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(24rem, 1fr));
    gap: var(--space-4);
  }
  .insights {
    display: grid;
    gap: var(--space-3);
  }
  .plain p {
    margin: 0;
    font-weight: 600;
  }
  .so-what {
    color: var(--color-muted);
    margin-bottom: 0;
  }
  .bars {
    list-style: none;
    padding: 0;
    margin: 0;
    display: grid;
    gap: var(--space-2);
  }
  .bars li {
    display: grid;
    grid-template-columns: 11rem 1fr 3rem;
    gap: var(--space-3);
    align-items: center;
  }
  .bar {
    height: 1rem;
    background: var(--color-primary);
    border-radius: 4px;
    min-width: 2px;
  }
</style>
