<script lang="ts">
  import { _ } from 'svelte-i18n';
  import { Alert, Button, Card } from '$lib/ui';
  import { QUESTIONS, score } from './quiz';

  interface Props {
    oncomplete: (score: number) => Promise<void>;
  }
  let { oncomplete }: Props = $props();

  let answers = $state<Record<string, string>>({});
  let result = $state<number | null>(null);
  let missing = $state(false);
  let busy = $state(false);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (QUESTIONS.some((q) => !answers[q.id])) {
      missing = true;
      return;
    }
    missing = false;
    busy = true;
    const s = score(answers);
    await oncomplete(s);
    result = s;
    busy = false;
  }
</script>

<Card title={$_('drill.quizTitle')}>
  <form onsubmit={submit}>
    {#each QUESTIONS as q (q.id)}
      <fieldset disabled={result !== null}>
        <legend>{$_(`drill.${q.id}`)}</legend>
        {#each q.options as o (o)}
          <label><input type="radio" name={q.id} value={o} bind:group={answers[q.id]} /> {$_(`drill.${q.id}${o}`)}</label>
        {/each}
      </fieldset>
    {/each}
    {#if missing}<Alert tone="warning">{$_('drill.pickAll')}</Alert>{/if}
    {#if result !== null}
      <Alert tone="success"><span data-testid="quiz-result">{$_('drill.result', { values: { score: result } })}</span> {$_('drill.done')}</Alert>
    {:else}
      <Button type="submit" loading={busy}>{$_('drill.submit')}</Button>
    {/if}
  </form>
</Card>

<style>
  form {
    display: grid;
    gap: var(--space-4);
  }
  fieldset {
    border: 1px solid var(--color-border);
    border-radius: var(--radius);
    display: grid;
    gap: var(--space-2);
  }
  legend {
    font-weight: 600;
  }
</style>
