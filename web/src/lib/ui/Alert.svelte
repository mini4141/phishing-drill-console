<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    tone?: 'info' | 'success' | 'warning' | 'danger';
    children: Snippet;
  }
  let { tone = 'info', children }: Props = $props();
</script>

<div class="alert {tone}" role={tone === 'danger' ? 'alert' : 'status'}>{@render children()}</div>

<style>
  .alert {
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius);
    border: 1px solid currentColor;
  }
  .info {
    background: var(--color-info-bg);
    color: var(--color-info);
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
</style>
