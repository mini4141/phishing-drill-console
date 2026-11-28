<script lang="ts">
  import { onMount } from 'svelte';
  import { _ } from 'svelte-i18n';
  import type { Employee, Template } from '$lib/api/types';
  import { Alert, Button, Card, Field, Stepper } from '$lib/ui';
  import { clearDraft, emptyDraft, loadDraft, saveDraft, STEP_KEYS, validateStep, type Draft } from './wizardSteps';

  interface Props {
    templates: Template[];
    employees: Employee[];
    onlaunch: (draft: Draft) => Promise<void>;
  }
  let { templates, employees, onlaunch }: Props = $props();

  let step = $state(0);
  let draft = $state<Draft>(emptyDraft());
  let error = $state<string | null>(null);
  let restored = $state(false);
  let busy = $state(false);
  let launchFailed = $state(false);

  const departments = $derived([...new Set(employees.map((e) => e.department))].sort());
  const targetCount = $derived(employees.filter((e) => draft.departments.includes(e.department)).length);
  const template = $derived(templates.find((t) => t.id === draft.templateId));
  const LESSONS = ['default', 'quick'] as const;

  onMount(() => {
    const saved = loadDraft();
    if (saved && (saved.name || saved.templateId)) {
      draft = saved;
      restored = true;
    }
  });

  // Autosave the draft on every change.
  $effect(() => {
    saveDraft($state.snapshot(draft));
  });

  function next() {
    error = validateStep(step, draft);
    if (!error) step += 1;
  }

  function toggleDept(d: string) {
    draft.departments = draft.departments.includes(d) ? draft.departments.filter((x) => x !== d) : [...draft.departments, d];
  }

  function discard() {
    clearDraft();
    draft = emptyDraft();
    step = 0;
    restored = false;
  }

  async function launch() {
    busy = true;
    launchFailed = false;
    try {
      await onlaunch($state.snapshot(draft));
      clearDraft();
    } catch {
      launchFailed = true;
    } finally {
      busy = false;
    }
  }
</script>

<Card title={$_('wizard.title')}>
  <div class="wizard">
    <Stepper steps={STEP_KEYS.map((k) => $_(`wizard.steps.${k}`))} current={step} />

    {#if restored}
      <Alert tone="info">
        {$_('wizard.draftRestored')}
        <Button variant="ghost" onclick={discard}>{$_('wizard.discard')}</Button>
      </Alert>
    {/if}

    {#if step === 0}
      <Field label={$_('wizard.name')} placeholder={$_('wizard.namePlaceholder')} bind:value={draft.name} />
      <fieldset>
        <legend>{$_('wizard.pickTemplate')}</legend>
        {#each templates as t (t.id)}
          <label class="opt">
            <input type="radio" name="template" value={t.id} bind:group={draft.templateId} />
            <span><strong>{t.name}</strong> · {t.brand} · {$_('templates.difficulty', { values: { level: t.difficulty } })}</span>
          </label>
        {/each}
      </fieldset>
    {:else if step === 1}
      <fieldset>
        <legend>{$_('wizard.pickTargets')}</legend>
        {#each departments as d (d)}
          <label class="opt">
            <input type="checkbox" checked={draft.departments.includes(d)} onchange={() => toggleDept(d)} />
            <span>{d} ({employees.filter((e) => e.department === d).length})</span>
          </label>
        {/each}
      </fieldset>
      <p class="count" data-testid="target-count">{$_('wizard.targetCount', { values: { count: targetCount } })}</p>
    {:else if step === 2}
      <fieldset>
        <label class="opt"><input type="radio" name="mode" value="now" bind:group={draft.mode} /><span>{$_('wizard.scheduleNow')}</span></label>
        <label class="opt"><input type="radio" name="mode" value="later" bind:group={draft.mode} /><span>{$_('wizard.scheduleLater')}</span></label>
      </fieldset>
      {#if draft.mode === 'later'}
        <Field label={$_('wizard.scheduleAt')} type="datetime-local" bind:value={draft.scheduledAt} />
      {/if}
    {:else if step === 3}
      <fieldset>
        <legend>{$_('wizard.lessonLabel')}</legend>
        {#each LESSONS as l (l)}
          <label class="opt"><input type="radio" name="lesson" value={l} bind:group={draft.lessonId} /><span>{$_(`wizard.lesson.${l}`)}</span></label>
        {/each}
      </fieldset>
      <Alert tone="info">{$_('wizard.landingNote')}</Alert>
    {:else}
      <dl class="review">
        <dt>{$_('wizard.name')}</dt><dd>{draft.name}</dd>
        <dt>{$_('wizard.steps.template')}</dt><dd>{template?.name} ({template?.brand})</dd>
        <dt>{$_('wizard.steps.targets')}</dt><dd>{draft.departments.join(', ')} · {$_('wizard.targetCount', { values: { count: targetCount } })}</dd>
        <dt>{$_('wizard.steps.schedule')}</dt><dd>{draft.mode === 'now' ? $_('wizard.scheduleNow') : draft.scheduledAt}</dd>
        <dt>{$_('wizard.steps.lesson')}</dt><dd>{$_(`wizard.lesson.${draft.lessonId}`)}</dd>
      </dl>
      {#if launchFailed}<Alert tone="danger">{$_('wizard.error.launch')}</Alert>{/if}
    {/if}

    {#if error}<Alert tone="danger">{$_(`wizard.error.${error}`)}</Alert>{/if}

    <div class="nav">
      <Button variant="secondary" disabled={step === 0} onclick={() => ((step -= 1), (error = null))}>{$_('common.back')}</Button>
      {#if step < STEP_KEYS.length - 1}
        <Button onclick={next}>{$_('common.next')}</Button>
      {:else}
        <Button loading={busy} onclick={launch}>{draft.mode === 'now' ? $_('wizard.launch') : $_('wizard.schedule')}</Button>
      {/if}
    </div>
  </div>
</Card>

<style>
  .wizard {
    display: grid;
    gap: var(--space-4);
  }
  fieldset {
    border: 1px solid var(--color-border);
    border-radius: var(--radius);
    display: grid;
    gap: var(--space-2);
    padding: var(--space-3) var(--space-4);
  }
  legend {
    font-weight: 600;
    padding: 0 var(--space-2);
  }
  .opt {
    display: flex;
    gap: var(--space-2);
    align-items: center;
  }
  .nav {
    display: flex;
    justify-content: space-between;
  }
  .count {
    font-weight: 600;
    margin: 0;
  }
  .review {
    display: grid;
    grid-template-columns: 10rem 1fr;
    gap: var(--space-2) var(--space-4);
    margin: 0;
  }
  dt {
    color: var(--color-muted);
  }
  dd {
    margin: 0;
  }
</style>
