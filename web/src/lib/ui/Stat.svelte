<script lang="ts">
  interface Props {
    label: string;
    value: string;
    hint?: string;
  }
  let { label, value, hint }: Props = $props();
</script>

<div class="stat">
  <div class="label">{label}</div>
  <div class="value">{value}</div>
  {#if hint}<div class="hint">{hint}</div>{/if}
</div>

<style>
  .stat {
    background: var(--color-surface);
    border: 1px solid var(--color-border);
    border-radius: var(--radius);
    padding: var(--space-3) var(--space-4);
  }
  .label {
    color: var(--color-muted);
    font-size: 0.85rem;
  }
  .value {
    font-size: 1.8rem;
    font-weight: 700;
  }
  .hint {
    color: var(--color-muted);
    font-size: 0.8rem;
  }
</style>
