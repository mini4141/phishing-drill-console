<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    tone?: 'neutral' | 'success' | 'warning' | 'danger' | 'info';
    children: Snippet;
  }
  let { tone = 'neutral', children }: Props = $props();
</script>

<span class="badge {tone}">{@render children()}</span>

<style>
  .badge {
    display: inline-block;
    padding: 0.1rem 0.6rem;
    border-radius: 999px;
    font-size: 0.8rem;
    font-weight: 600;
    white-space: nowrap;
  }
  .neutral {
    background: var(--color-surface-2);
    color: var(--color-text);
  }
  .success {
    background: var(--color-success-bg);
    color: var(--color-success);
  }
  .warning {
    background: var(--color-warning-bg);
    color: var(--color-warning);
  }
  .danger {
    background: var(--color-danger-bg);
    color: var(--color-danger);
  }
  .info {
    background: var(--color-info-bg);
    color: var(--color-info);
  }
</style>
