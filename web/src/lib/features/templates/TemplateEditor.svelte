<script lang="ts">
  import { goto } from '$app/navigation';
  import { _ } from 'svelte-i18n';
  import { getApi } from '$lib/api/client';
  import type { Template } from '$lib/api/types';
  import { Alert, Button, Card, Field, Textarea } from '$lib/ui';
  import { MERGE_TAGS } from './merge';
  import TemplatePreview from './TemplatePreview.svelte';

  interface Props {
    template: Template;
    saved?: boolean; // true right after creating (the page is re-keyed on the new id)
  }
  let { template, saved = false }: Props = $props();

  // The editor is re-created per template (keyed in the page), so initial values are intended.
  /* svelte-ignore state_referenced_locally */
  let name = $state(template.name);
  /* svelte-ignore state_referenced_locally */
  let brand = $state(template.brand);
  /* svelte-ignore state_referenced_locally */
  let category = $state(template.category);
  /* svelte-ignore state_referenced_locally */
  let difficulty = $state(String(template.difficulty));
  /* svelte-ignore state_referenced_locally */
  let language = $state(template.language);
  /* svelte-ignore state_referenced_locally */
  let subject = $state(template.subject);
  /* svelte-ignore state_referenced_locally */
  let body = $state(template.body_html);
  /* svelte-ignore state_referenced_locally */
  let flags = $state(template.red_flags.map((f) => f.text).join('\n'));
  /* svelte-ignore state_referenced_locally */
  let status = $state<'idle' | 'saving' | 'saved' | 'error'>(saved ? 'saved' : 'idle');

  async function save(e: SubmitEvent) {
    e.preventDefault();
    status = 'saving';
    const payload: Template = {
      ...template,
      name,
      brand,
      category,
      difficulty: Number(difficulty),
      language,
      subject,
      body_html: body,
      red_flags: flags
        .split('\n')
        .map((t) => t.trim())
        .filter(Boolean)
        .map((text, i) => ({ text, hint: template.red_flags[i]?.hint ?? '' }))
    };
    const api = getApi();
    const res = template.id
      ? await api.PUT('/api/templates/{id}', { params: { path: { id: template.id } }, body: payload })
      : await api.POST('/api/templates', { body: payload });
    if (!res.data) {
      status = 'error';
      return;
    }
    status = 'saved';
    if (!template.id) await goto(`/templates/${res.data.id}?saved=1`, { invalidateAll: true });
  }
</script>

<form class="editor" onsubmit={save}>
  <Card title={$_('templates.editor.title')}>
    <div class="fields">
      <Field label={$_('templates.editor.name')} bind:value={name} required />
      <Field label={$_('templates.editor.brand')} bind:value={brand} required />
      <Field label={$_('templates.editor.category')} bind:value={category} />
      <Field label={$_('templates.editor.difficulty')} type="number" min="1" max="3" bind:value={difficulty} />
      <Field label={$_('templates.editor.language')} bind:value={language} />
      <Field label={$_('templates.editor.subject')} bind:value={subject} required />
    </div>
    <Textarea label={$_('templates.editor.body')} bind:value={body} rows={10} mono />
    <p class="tags">{$_('templates.editor.bodyHint')}: <code>{MERGE_TAGS.join(' ')}</code></p>
    <Textarea label={$_('templates.editor.flags')} bind:value={flags} rows={4} />
    <div class="actions">
      <Button type="submit" loading={status === 'saving'}>{$_('common.save')}</Button>
      {#if status === 'saved'}<Alert tone="success">{$_('templates.editor.saved')}</Alert>{/if}
      {#if status === 'error'}<Alert tone="danger">{$_('templates.editor.error')}</Alert>{/if}
    </div>
  </Card>
  <Card title={$_('templates.editor.preview')}>
    <TemplatePreview {subject} html={body} />
  </Card>
</form>

<style>
  .editor {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(26rem, 1fr));
    gap: var(--space-4);
    align-items: start;
  }
  .fields {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: var(--space-3);
    margin-bottom: var(--space-3);
  }
  .tags {
    color: var(--color-muted);
    font-size: 0.85rem;
  }
  .actions {
    display: flex;
    gap: var(--space-3);
    align-items: center;
    margin-top: var(--space-3);
  }
</style>
