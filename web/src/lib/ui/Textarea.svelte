<script lang="ts">
  interface Props {
    label: string;
    value?: string;
    rows?: number;
    mono?: boolean;
    id?: string;
  }
  let { label, value = $bindable(''), rows = 8, mono = false, id }: Props = $props();
  const uid = $props.id();
  const fid = $derived(id ?? `t-${uid}`);
</script>

<div class="field">
  <label for={fid}>{label}</label>
  <textarea id={fid} bind:value {rows} class:mono></textarea>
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
  textarea {
    padding: var(--space-2) var(--space-3);
    border: 1px solid var(--color-border);
    border-radius: var(--radius);
    background: var(--color-surface);
    color: var(--color-text);
    font: inherit;
    resize: vertical;
  }
  .mono {
    font-family: var(--font-mono);
    font-size: 0.85rem;
  }
</style>
