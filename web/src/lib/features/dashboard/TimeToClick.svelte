<script lang="ts">
  import { _ } from 'svelte-i18n';

  interface Props {
    buckets: { bucket: string; count: number }[];
  }
  let { buckets }: Props = $props();

  const total = $derived(buckets.reduce((a, b) => a + b.count, 0));
  const max = $derived(Math.max(1, ...buckets.map((b) => b.count)));
  const early = $derived((buckets[0]?.count ?? 0) + (buckets[1]?.count ?? 0));
</script>

{#if total === 0}
  <p class="so-what">{$_('campaigns.ttc.empty')}</p>
{:else}
  <ul>
    {#each buckets as b (b.bucket)}
      <li>
        <span>{$_(`campaigns.ttc.${b.bucket}`)}</span>
        <span class="bar" style:width="{(b.count / max) * 100}%"></span>
        <strong>{b.count}</strong>
      </li>
    {/each}
  </ul>
  <p class="so-what">{$_('campaigns.ttc.soWhat', { values: { when: $_(early * 2 >= total ? 'campaigns.ttc.early' : 'campaigns.ttc.late') } })}</p>
{/if}

<style>
  ul {
    list-style: none;
    padding: 0;
    margin: 0;
    display: grid;
    gap: var(--space-2);
  }
  li {
    display: grid;
    grid-template-columns: 6rem 1fr 2rem;
    gap: var(--space-3);
    align-items: center;
  }
  .bar {
    height: 1rem;
    border-radius: 4px;
    background: var(--color-warning);
    min-width: 2px;
  }
  .so-what {
    color: var(--color-muted);
    margin-bottom: 0;
  }
</style>
