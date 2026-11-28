<script lang="ts">
  import { _ } from 'svelte-i18n';
  import { getApi } from '$lib/api/client';
  import Lesson from '$lib/features/drill/Lesson.svelte';
  import { Card } from '$lib/ui';

  let { data } = $props();

  async function complete(score: number) {
    await getApi().POST('/api/lessons/complete', { body: { token: data.token, score } });
  }
</script>

<svelte:head><title>{$_('drill.banner')}</title></svelte:head>

<div class="banner" role="banner"><h1>{$_('drill.banner')}</h1></div>
<main class="drill">
  <p>{$_('drill.hello', { values: { name: data.drill.first_name } })}</p>
  <Card title={$_('drill.email')}>
    <p><strong>{data.drill.brand}</strong>: {data.drill.subject}</p>
    <h3>{$_('drill.flagsTitle')}</h3>
    <ul data-testid="red-flags">
      {#each data.drill.red_flags as f (f.text)}
        <li><strong>{f.text}</strong><br /><span>{f.hint}</span></li>
      {/each}
    </ul>
  </Card>
  <Lesson oncomplete={complete} />
</main>

<style>
  .banner {
    background: var(--color-warning-bg);
    color: var(--color-warning);
    padding: var(--space-4) var(--space-6);
    border-bottom: 3px solid var(--color-warning);
  }
  .drill {
    max-width: 44rem;
    margin: var(--space-6) auto;
    padding: 0 var(--space-4);
    display: grid;
    gap: var(--space-4);
  }
  li {
    margin-bottom: var(--space-3);
  }
  span {
    color: var(--color-muted);
  }
</style>
