<script lang="ts">
  import { _ } from 'svelte-i18n';
  import { getApi } from '$lib/api/client';
  import type { MailEntry } from '$lib/api/types';
  import { fmt } from '$lib/i18n';
  import { Alert, Card } from '$lib/ui';

  let { data } = $props();
  let selected = $state<MailEntry | null>(null);

  async function open(key: string) {
    const res = await getApi().GET('/api/mailbox/message', { params: { query: { key } } });
    selected = res.data ?? null;
  }
</script>

<svelte:head><title>{$_('mailbox.title')} · {$_('app.name')}</title></svelte:head>

<h1>{$_('mailbox.title')}</h1>
<Alert tone="info">{$_('mailbox.note')}</Alert>
{#if data.mailbox.mode === 'smtp'}
  <Alert tone="warning">{$_('mailbox.local')}</Alert>
{:else}
  <div class="split">
    <Card>
      {#if data.mailbox.items.length === 0}
        <p>{$_('mailbox.empty')}</p>
      {:else}
        <ul data-testid="mailbox-list">
          {#each data.mailbox.items as m (m.key)}
            <li>
              <button type="button" onclick={() => open(m.key)} aria-pressed={selected?.key === m.key}>
                <strong>{m.subject}</strong>
                <small>{$_('mailbox.to')}: {m.to}{m.received_at ? ' · ' + $fmt.dateTime(m.received_at) : ''}</small>
              </button>
            </li>
          {/each}
        </ul>
      {/if}
    </Card>
    <Card>
      {#if selected}
        <p><strong>{selected.subject}</strong> → {selected.to}</p>
        <!-- allow-popups so a click in the simulated email opens the tracking link in a new tab -->
        <iframe title={selected.subject} sandbox="allow-popups allow-popups-to-escape-sandbox" srcdoc={'<base target="_blank">' + selected.html}></iframe>
      {:else}
        <p>{$_('mailbox.pick')}</p>
      {/if}
    </Card>
  </div>
{/if}

<style>
  .split {
    display: grid;
    grid-template-columns: minmax(18rem, 1fr) 2fr;
    gap: var(--space-4);
    align-items: start;
  }
  ul {
    list-style: none;
    padding: 0;
    margin: 0;
    display: grid;
    gap: var(--space-2);
  }
  button {
    width: 100%;
    text-align: left;
    display: grid;
    padding: var(--space-2) var(--space-3);
    border: 1px solid var(--color-border);
    border-radius: var(--radius);
    background: var(--color-surface);
    color: var(--color-text);
    font: inherit;
    cursor: pointer;
  }
  button[aria-pressed='true'] {
    border-color: var(--color-primary);
  }
  small {
    color: var(--color-muted);
  }
  iframe {
    width: 100%;
    min-height: 22rem;
    border: 1px solid var(--color-border);
    border-radius: var(--radius);
    background: #fff;
  }
</style>
