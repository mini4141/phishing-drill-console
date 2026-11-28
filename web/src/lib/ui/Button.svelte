<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { HTMLButtonAttributes } from 'svelte/elements';

  interface Props extends HTMLButtonAttributes {
    variant?: 'primary' | 'secondary' | 'danger' | 'ghost';
    loading?: boolean;
    children: Snippet;
  }
  let { variant = 'primary', loading = false, disabled, children, type = 'button', ...rest }: Props = $props();
</script>

<button {type} class="btn {variant}" disabled={disabled || loading} aria-busy={loading} {...rest}>
  {#if loading}<span class="spin" aria-hidden="true"></span>{/if}
  {@render children()}
</button>

<style>
  .btn {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-4);
    border-radius: var(--radius);
    border: 1px solid transparent;
    font: inherit;
    font-weight: 600;
    cursor: pointer;
  }
  .btn:disabled {
    opacity: 0.55;
    cursor: not-allowed;
  }
  .primary {
    background: var(--color-primary);
    color: var(--color-primary-text);
  }
  .secondary {
    background: var(--color-surface);
    color: var(--color-text);
    border-color: var(--color-border);
  }
  .danger {
    background: var(--color-danger);
    color: var(--color-surface);
  }
  .ghost {
    background: transparent;
    color: var(--color-primary);
  }
  .spin {
    width: 0.9em;
    height: 0.9em;
    border: 2px solid currentColor;
    border-right-color: transparent;
    border-radius: 50%;
    animation: r 0.7s linear infinite;
  }
  @keyframes r {
    to {
      transform: rotate(360deg);
    }
  }
</style>
