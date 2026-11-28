<script lang="ts">
  import { page } from '$app/state';
  import { _, isLoading } from 'svelte-i18n';
  import { Alert, Button } from '$lib/ui';
</script>

<main class="wrap">
  <h1>{$isLoading ? 'Something went wrong' : $_('error.title')}</h1>
  <Alert tone="danger">
    {#if $isLoading}
      {page.status}
    {:else if page.status === 404}
      {$_('error.notFound')}
    {:else}
      {$_('error.generic')}
    {/if}
    <small>({page.status})</small>
  </Alert>
  <p><a href="/"><Button variant="secondary">{$isLoading ? 'Home' : $_('error.home')}</Button></a></p>
</main>

<style>
  .wrap {
    max-width: 36rem;
    margin: 4rem auto;
    padding: 0 var(--space-4);
    display: grid;
    gap: var(--space-4);
  }
</style>
