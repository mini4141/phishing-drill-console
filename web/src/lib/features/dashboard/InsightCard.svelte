<script lang="ts">
  import { Alert, Button } from '$lib/ui';

  interface Props {
    text: string;
    ctaLabel: string;
    state?: 'idle' | 'busy' | 'done' | 'error';
    doneText?: string;
    errorText?: string;
    onaction: () => void;
  }
  let { text, ctaLabel, state = 'idle', doneText = '', errorText = '', onaction }: Props = $props();
</script>

<div class="insight">
  <p>{text}</p>
  {#if state === 'done'}
    <Alert tone="success">{doneText}</Alert>
  {:else}
    <Button variant="primary" loading={state === 'busy'} onclick={onaction}>{ctaLabel}</Button>
    {#if state === 'error'}<Alert tone="danger">{errorText}</Alert>{/if}
  {/if}
</div>

<style>
  .insight {
    display: grid;
    gap: var(--space-2);
    justify-items: start;
    padding: var(--space-3);
    border-left: 4px solid var(--color-warning);
    background: var(--color-surface-2);
    border-radius: var(--radius);
  }
  p {
    margin: 0;
    font-weight: 600;
  }
</style>
