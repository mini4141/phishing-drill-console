<script lang="ts">
  import { _, locale } from 'svelte-i18n';
  import type { TrendPoint } from '$lib/api/types';
  import { theme } from '$lib/ui/theme.svelte';

  interface Props {
    points: TrendPoint[];
  }
  let { points }: Props = $props();

  let canvas: HTMLCanvasElement;

  // Chart.js is loaded on demand so the dashboard's first paint stays small.
  $effect(() => {
    void theme.value;
    const l = $locale ?? 'en';
    const labels = points.map((p) => p.name);
    const data = [points.map((p) => p.click_rate * 100), points.map((p) => p.report_rate * 100)];
    const names = [$_('dashboard.trend.click'), $_('dashboard.trend.report')];
    let chart: { destroy(): void } | undefined;
    let cancelled = false;
    import('chart.js/auto').then(({ default: Chart }) => {
      if (cancelled) return;
      const css = getComputedStyle(document.documentElement);
      const v = (n: string) => css.getPropertyValue(n).trim();
      const colors = [v('--color-danger'), v('--color-success')];
      chart = new Chart(canvas, {
        type: 'line',
        data: {
          labels,
          datasets: names.map((label, i) => ({
            label,
            data: data[i],
            borderColor: colors[i],
            backgroundColor: colors[i],
            tension: 0.25
          }))
        },
        options: {
          responsive: true,
          maintainAspectRatio: false,
          animation: false,
          scales: {
            y: { min: 0, max: 100, ticks: { color: v('--color-muted'), callback: (x) => new Intl.NumberFormat(l).format(Number(x)) + '%' }, grid: { color: v('--color-border') } },
            x: { ticks: { color: v('--color-muted') }, grid: { color: v('--color-border') } }
          },
          plugins: { legend: { labels: { color: v('--color-text') } } }
        }
      });
    });
    return () => {
      cancelled = true;
      chart?.destroy();
    };
  });
</script>

<div class="chart" role="img" aria-label={$_('dashboard.trend.aria')}>
  <canvas bind:this={canvas}></canvas>
</div>

<style>
  .chart {
    position: relative;
    height: 16rem;
  }
</style>
