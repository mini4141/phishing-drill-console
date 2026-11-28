<script lang="ts">
  interface Props {
    label: string;
    value?: string;
    options: { value: string; label: string }[];
    id?: string;
  }
  let { label, value = $bindable(''), options, id }: Props = $props();
  const uid = $props.id();
  const fid = $derived(id ?? `s-${uid}`);
</script>

<div class="field">
  <label for={fid}>{label}</label>
  <select id={fid} bind:value>
    {#each options as o (o.value)}<option value={o.value}>{o.label}</option>{/each}
  </select>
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
  select {
    padding: var(--space-2) var(--space-3);
    border: 1px solid var(--color-border);
    border-radius: var(--radius);
    background: var(--color-surface);
    color: var(--color-text);
    font: inherit;
  }
</style>
