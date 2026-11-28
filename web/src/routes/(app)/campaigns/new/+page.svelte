<script lang="ts">
  import { goto } from '$app/navigation';
  import { _ } from 'svelte-i18n';
  import { getApi, unwrap } from '$lib/api/client';
  import CampaignWizard from '$lib/features/campaigns/CampaignWizard.svelte';
  import type { Draft } from '$lib/features/campaigns/wizardSteps';

  let { data } = $props();

  async function launch(d: Draft) {
    const api = getApi();
    const created = unwrap(
      await api.POST('/api/campaigns', {
        body: {
          name: d.name,
          template_id: d.templateId,
          departments: d.departments,
          lesson_id: d.lessonId,
          // Tracking links in emails point back at this console's origin.
          base_url: location.origin,
          scheduled_at: d.mode === 'later' ? new Date(d.scheduledAt).toISOString() : ''
        }
      })
    );
    unwrap(await api.POST('/api/campaigns/{id}/launch', { params: { path: { id: created.id } } }));
    await goto(`/campaigns/${created.id}`);
  }
</script>

<svelte:head><title>{$_('wizard.title')} · {$_('app.name')}</title></svelte:head>

<h1>{$_('wizard.title')}</h1>
<CampaignWizard templates={data.templates} employees={data.employees} onlaunch={launch} />
