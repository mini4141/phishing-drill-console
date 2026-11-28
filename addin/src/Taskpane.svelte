<script lang="ts">
  import { readDrillHeaders } from './office';

  const ja = navigator.language.startsWith('ja');
  const t = ja
    ? { title: 'フィッシングを報告', lead: 'このメールを不審だと思う場合は報告してください。', button: 'フィッシングを報告', busy: '送信中…', drill: 'ありがとうございます。これは訓練でした。+1ポイント', real: 'セキュリティチームに転送しました。', error: '報告できませんでした。もう一度お試しください。' }
    : { title: 'Report phishing', lead: 'If this message looks suspicious, report it to your security team.', button: 'Report phishing', busy: 'Sending…', drill: 'Thanks, this was a drill. +1 point', real: 'Forwarded to security.', error: 'Could not send the report. Please try again.' };

  type State = 'idle' | 'busy' | 'drill' | 'real' | 'error';
  let state = $state<State>('idle');

  async function report() {
    state = 'busy';
    try {
      const h = await readDrillHeaders();
      const res = await fetch('/api/reports', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-Drill-Campaign': h.campaign },
        body: JSON.stringify({ campaign: h.campaign, recipient: h.recipient })
      });
      if (!res.ok) throw new Error(String(res.status));
      state = (await res.json()).drill ? 'drill' : 'real';
    } catch {
      state = 'error';
    }
  }
</script>

<main>
  <h1>{t.title}</h1>
  <p>{t.lead}</p>
  <button type="button" onclick={report} disabled={state === 'busy' || state === 'drill' || state === 'real'}>
    {state === 'busy' ? t.busy : t.button}
  </button>
  <div role="status" aria-live="polite" data-testid="report-status" data-state={state}>
    {#if state === 'drill'}<p class="ok">{t.drill}</p>{/if}
    {#if state === 'real'}<p class="ok">{t.real}</p>{/if}
    {#if state === 'error'}<p class="err">{t.error}</p>{/if}
  </div>
</main>

<style>
  :global(body) {
    margin: 0;
    font-family: 'Segoe UI', system-ui, sans-serif;
    color: #161a2b;
    background: #fff;
  }
  main {
    padding: 16px;
    max-width: 320px;
  }
  h1 {
    font-size: 18px;
    margin: 0 0 8px;
  }
  button {
    background: #2748c9;
    color: #fff;
    border: 0;
    border-radius: 6px;
    padding: 10px 16px;
    font: inherit;
    font-weight: 600;
    cursor: pointer;
  }
  button:disabled {
    opacity: 0.6;
    cursor: default;
  }
  button:focus-visible {
    outline: 3px solid #ff9f1c;
    outline-offset: 2px;
  }
  .ok {
    color: #0b7a43;
    font-weight: 600;
  }
  .err {
    color: #b3261e;
  }
</style>
