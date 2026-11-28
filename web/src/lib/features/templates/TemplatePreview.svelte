<script lang="ts">
  import { _ } from 'svelte-i18n';
  import { mergeTags } from './merge';

  interface Props {
    subject: string;
    html: string;
  }
  let { subject, html }: Props = $props();

  // An empty sandbox attribute blocks scripts, forms, popups and same-origin access.
  const doc = $derived(
    `<!doctype html><meta charset="utf-8"><base target="_blank"><body style="font-family:system-ui,sans-serif;margin:12px">${mergeTags(html)}</body>`
  );
</script>

<div class="preview">
  <p class="subject"><strong>{mergeTags(subject)}</strong></p>
  <iframe title={$_('templates.editor.preview')} sandbox="" srcdoc={doc}></iframe>
  <small>{$_('templates.editor.previewNote')}</small>
</div>

<style>
  .preview {
    display: grid;
    gap: var(--space-2);
  }
  .subject {
    margin: 0;
  }
  iframe {
    width: 100%;
    min-height: 18rem;
    border: 1px solid var(--color-border);
    border-radius: var(--radius);
    background: #fff;
  }
  small {
    color: var(--color-muted);
  }
</style>
