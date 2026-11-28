<script lang="ts">
  import { _ } from 'svelte-i18n';
  import type { Funnel } from '$lib/api/types';
  import { fmt } from '$lib/i18n';

  interface Props {
    funnel: Funnel;
  }
  let { funnel }: Props = $props();

  const stages = ['sent', 'opened', 'clicked', 'submitted', 'reported'] as const;
  const rate = (n: number) => (funnel.sent ? n / funnel.sent : 0);
</script>

<ol class="funnel" aria-label={$_('campaigns.funnel.title')}>
  {#each stages as s (s)}
    <li class={s}>
      <span class="label">{$_(`campaigns.funnel.${s}`)}</span>
      <span class="bar" style:width="{Math.max(rate(funnel[s]) * 100, 2)}%"></span>
      <span class="num" data-testid="funnel-{s}">{funnel[s]}</span>
      <span class="pct">{$fmt.percent(rate(funnel[s]))}</span>
    </li>
  {/each}
</ol>
<p class="so-what">
  {$_('campaigns.funnel.soWhat', {
    values: {
      clicked: funnel.clicked,
      sent: funnel.sent,
      clickRate: $fmt.percent(rate(funnel.clicked)),
      reported: funnel.reported,
      reportRate: $fmt.percent(rate(funnel.reported))
    }
  })}
</p>

<style>
  .funnel {
    list-style: none;
    padding: 0;
    margin: 0;
    display: grid;
    gap: var(--space-2);
  }
  li {
    display: grid;
    grid-template-columns: 6rem 1fr 3rem 3.5rem;
    align-items: center;
    gap: var(--space-3);
  }
  .bar {
    height: 1.2rem;
    border-radius: 4px;
    background: var(--color-primary);
    display: block;
  }
  .clicked .bar,
  .submitted .bar {
    background: var(--color-danger);
  }
  .reported .bar {
    background: var(--color-success);
  }
  .num {
    font-weight: 700;
    text-align: right;
  }
  .pct {
    color: var(--color-muted);
    text-align: right;
  }
  .so-what {
    margin: var(--space-3) 0 0;
    color: var(--color-muted);
  }
</style>
