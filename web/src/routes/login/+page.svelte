<script lang="ts">
  import { goto } from '$app/navigation';
  import { _ } from 'svelte-i18n';
  import { getApi } from '$lib/api/client';
  import { session } from '$lib/features/auth/session.svelte';
  import { Alert, Button, Card, Field } from '$lib/ui';

  let email = $state('admin@corp.test');
  let password = $state('');
  let failed = $state(false);
  let busy = $state(false);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    failed = false;
    const { data } = await getApi().POST('/api/auth/login', { body: { email, password } });
    busy = false;
    if (!data) {
      failed = true;
      return;
    }
    session.login(data.token);
    await goto('/');
  }
</script>

<svelte:head><title>{$_('login.title')} · {$_('app.name')}</title></svelte:head>

<main class="login">
  <h1>{$_('app.name')}</h1>
  <Card title={$_('login.title')}>
    <p class="sub">{$_('login.subtitle')}</p>
    <form onsubmit={submit}>
      <Field label={$_('login.email')} type="email" bind:value={email} required autocomplete="username" />
      <Field label={$_('login.password')} type="password" bind:value={password} required autocomplete="current-password" hint={$_('login.hint')} />
      {#if failed}<Alert tone="danger">{$_('login.error')}</Alert>{/if}
      <Button type="submit" loading={busy}>{$_('login.submit')}</Button>
    </form>
  </Card>
</main>

<style>
  .login {
    max-width: 24rem;
    margin: 6rem auto;
    padding: 0 var(--space-4);
  }
  form {
    display: grid;
    gap: var(--space-4);
  }
  h1 {
    font-size: 1.4rem;
    margin-bottom: var(--space-4);
  }
  .sub {
    color: var(--color-muted);
    margin-top: 0;
  }
</style>
