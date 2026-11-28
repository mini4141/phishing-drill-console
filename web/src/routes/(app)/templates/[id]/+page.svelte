<script lang="ts">
  import { _ } from 'svelte-i18n';
  import TemplateEditor from '$lib/features/templates/TemplateEditor.svelte';

  let { data } = $props();
</script>

<svelte:head><title>{$_('templates.editor.title')} · {$_('app.name')}</title></svelte:head>

<h1>{data.template.name || $_('templates.new')}</h1>
{#key data.template.id}
  <TemplateEditor template={data.template} />
{/key}
