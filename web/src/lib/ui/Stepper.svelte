<script lang="ts">
  interface Props {
    steps: string[];
    current: number;
  }
  let { steps, current }: Props = $props();
</script>

<ol class="stepper">
  {#each steps as s, i}
    <li class:done={i < current} class:current={i === current} aria-current={i === current ? 'step' : undefined}>
      <span class="n">{i + 1}</span>{s}
    </li>
  {/each}
</ol>

<style>
  .stepper {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-3);
    list-style: none;
    padding: 0;
    margin: 0;
  }
  li {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    color: var(--color-muted);
  }
  .n {
    display: grid;
    place-items: center;
    width: 1.6rem;
    height: 1.6rem;
    border-radius: 50%;
    border: 1px solid var(--color-border);
    font-size: 0.8rem;
  }
  .current {
    color: var(--color-text);
    font-weight: 700;
  }
  .current .n {
    background: var(--color-primary);
    color: var(--color-primary-text);
    border-color: var(--color-primary);
  }
  .done .n {
    background: var(--color-success-bg);
    color: var(--color-success);
  }
</style>
