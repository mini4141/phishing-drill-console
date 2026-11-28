<script lang="ts">
  import { _ } from 'svelte-i18n';
  import { Badge } from '$lib/ui';

  interface Props {
    status: string;
  }
  let { status }: Props = $props();
  const tone: Record<string, 'neutral' | 'info' | 'warning' | 'success'> = {
    draft: 'neutral',
    scheduled: 'info',
    sending: 'warning',
    running: 'success',
    completed: 'neutral'
  };
</script>

<span data-testid="campaign-status" data-status={status}><Badge tone={tone[status] ?? 'neutral'}>{$_(`campaigns.status.${status}`)}</Badge></span>
