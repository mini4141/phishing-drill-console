<script lang="ts">
  import { goto } from '$app/navigation';
  import { navigating, page } from '$app/state';
  import { _, locale } from 'svelte-i18n';
  import { session } from '$lib/features/auth/session.svelte';
  import { LOCALES, setLocale, type Locale } from '$lib/i18n';
  import { Button } from '$lib/ui';
  import { theme } from '$lib/ui/theme.svelte';

  let { children } = $props();

  const links = [
    { href: '/', key: 'nav.dashboard' },
    { href: '/campaigns', key: 'nav.campaigns' },
    { href: '/templates', key: 'nav.templates' },
    { href: '/directory', key: 'nav.directory' },
    { href: '/mailbox', key: 'nav.mailbox' }
  ];
  const active = (href: string) => (href === '/' ? page.url.pathname === '/' : page.url.pathname.startsWith(href));

  async function logout() {
    session.logout();
    await goto('/login');
  }
</script>

<a class="skip" href="#main">{$_('nav.skip')}</a>
<header class="top">
  <strong class="brand">{$_('app.name')}</strong>
  <nav aria-label="Main">
    {#each links as l (l.href)}
      <a href={l.href} aria-current={active(l.href) ? 'page' : undefined}>{$_(l.key)}</a>
    {/each}
  </nav>
  <div class="tools">
    <label class="sr-only" for="lang">{$_('nav.language')}</label>
    <select id="lang" value={$locale} onchange={(e) => setLocale(e.currentTarget.value as Locale)}>
      {#each LOCALES as l}<option value={l}>{l === 'en' ? 'English' : '日本語'}</option>{/each}
    </select>
    <Button variant="secondary" onclick={() => theme.set(theme.value === 'dark' ? 'light' : 'dark')} aria-label={$_('nav.theme')}>
      {theme.value === 'dark' ? $_('nav.themeLight') : $_('nav.themeDark')}
    </Button>
    <Button variant="ghost" onclick={logout}>{$_('nav.logout')}</Button>
  </div>
</header>
{#if navigating.to}<div class="progress" role="progressbar" aria-label={$_('common.loading')}></div>{/if}
<main id="main">{@render children()}</main>

<style>
  .skip {
    position: absolute;
    left: -999px;
  }
  .skip:focus {
    left: var(--space-2);
    top: var(--space-2);
    background: var(--color-surface);
    padding: var(--space-2);
    z-index: 10;
  }
  .top {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-4);
    padding: var(--space-3) var(--space-6);
    background: var(--color-surface);
    border-bottom: 1px solid var(--color-border);
  }
  .brand {
    margin-right: var(--space-2);
  }
  nav {
    display: flex;
    gap: var(--space-1);
    flex: 1;
    flex-wrap: wrap;
  }
  nav a {
    padding: var(--space-2) var(--space-3);
    border-radius: var(--radius);
    text-decoration: none;
    color: var(--color-text);
  }
  nav a[aria-current='page'] {
    background: var(--color-primary);
    color: var(--color-primary-text);
  }
  .tools {
    display: flex;
    gap: var(--space-2);
    align-items: center;
  }
  select {
    padding: var(--space-2);
    border-radius: var(--radius);
    border: 1px solid var(--color-border);
    background: var(--color-surface);
    color: var(--color-text);
    font: inherit;
  }
  .progress {
    height: 3px;
    background: var(--color-primary);
    animation: p 1s ease-in-out infinite alternate;
  }
  @keyframes p {
    from {
      width: 10%;
    }
    to {
      width: 90%;
    }
  }
  main {
    max-width: 72rem;
    margin: 0 auto;
    padding: var(--space-6);
    display: grid;
    gap: var(--space-6);
  }
</style>
