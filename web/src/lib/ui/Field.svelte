<script lang="ts">
  import type { HTMLInputAttributes } from 'svelte/elements';

  interface Props extends Omit<HTMLInputAttributes, 'value'> {
    label: string;
    value?: string;
    error?: string;
    hint?: string;
  }
  let { label, value = $bindable(''), error, hint, id, ...rest }: Props = $props();
  const uid = $props.id();
  const fid = $derived(id ?? `f-${uid}`);
</script>

<div class="field">
  <label for={fid}>{label}</label>
  <input id={fid} bind:value aria-invalid={error ? 'true' : undefined} aria-describedby={error || hint ? `${fid}-d` : undefined} {...rest} />
  {#if error || hint}<small id="{fid}-d" class:error={!!error}>{error ?? hint}</small>{/if}
</div>

<style>
  .field {
    display: grid;
    gap: var(--space-1);
  }
  label {
    font-weight: 600;
    font-size: 0.9rem;
  }
  input {
    padding: var(--space-2) var(--space-3);
    border: 1px solid var(--color-border);
    border-radius: var(--radius);
    background: var(--color-surface);
    color: var(--color-text);
    font: inherit;
  }
  input[aria-invalid='true'] {
    border-color: var(--color-danger);
  }
  small {
    color: var(--color-muted);
  }
  small.error {
    color: var(--color-danger);
  }
</style>
