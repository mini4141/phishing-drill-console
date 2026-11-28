<script lang="ts">
  import '$lib/ui/tokens.css';
  import { onMount } from 'svelte';
  import { theme } from '$lib/ui/theme.svelte';

  let { children } = $props();
  onMount(() => theme.apply());
</script>

{@render children()}
