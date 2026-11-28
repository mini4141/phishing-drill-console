<script lang="ts">
  import { _ } from 'svelte-i18n';
  import { fmt } from '$lib/i18n';
  import { Badge, Card, Stat } from '$lib/ui';

  let { data } = $props();
  const t = $derived(data.timeline);
  const tone = { low: 'success', medium: 'warning', high: 'danger' } as const;
  const events = $derived([...t.events].reverse());
</script>

<svelte:head><title>{t.employee.name} · {$_('app.name')}</title></svelte:head>

<div>
  <h1>{t.employee.name}</h1>
  <p class="sub">{t.employee.email} · {t.employee.department}</p>
</div>
<div class="top">
  <Stat label={$_('employee.score')} value={String(t.score)} hint={$_(`employee.level.${t.level}`)} />
  <Badge tone={tone[t.level]}>{$_(`employee.level.${t.level}`)}</Badge>
</div>
<div class="grid">
  <Card title={$_('employee.timeline')}>
    {#if events.length === 0}
      <p>{$_('employee.noEvents')}</p>
    {:else}
      <ul data-testid="timeline">
        {#each events as e (e.ts + e.kind + e.campaign_id)}
          <li data-kind={e.kind}><time>{$fmt.dateTime(e.ts)}</time> {$_(`employee.events.${e.kind}`)}</li>
        {/each}
      </ul>
    {/if}
  </Card>
  <Card title={$_('employee.lessons')}>
    {#if t.lessons.length === 0}
      <p>{$_('employee.noLessons')}</p>
    {:else}
      <ul>
        {#each t.lessons as l (l.id)}
          <li>{l.title} <Badge tone={l.status === 'completed' ? 'success' : 'info'}>{$_(`employee.lessonStatus.${l.status}`)}</Badge></li>
        {/each}
      </ul>
    {/if}
  </Card>
</div>

<style>
  .sub {
    color: var(--color-muted);
    margin: var(--space-1) 0 0;
  }
  .top {
    display: flex;
    gap: var(--space-4);
    align-items: center;
  }
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(22rem, 1fr));
    gap: var(--space-4);
  }
  ul {
    margin: 0;
    padding-left: var(--space-4);
    display: grid;
    gap: var(--space-2);
  }
  time {
    color: var(--color-muted);
    margin-right: var(--space-2);
  }
</style>
