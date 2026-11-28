<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import RiskTable from '$lib/features/dashboard/RiskTable.svelte';

  const { Story } = defineMeta({
    title: 'Features/RiskTable',
    component: RiskTable,
    tags: ['autodocs'],
    args: {
      rows: [
        { employee_id: 'e-1', name: 'Aiko Tanaka', department: 'Finance', score: 75, level: 'high' },
        { employee_id: 'e-2', name: 'Ben Sato', department: 'Sales', score: 40, level: 'medium' },
        { employee_id: 'e-3', name: 'Chen Lee', department: 'HR', score: 10, level: 'low' }
      ]
    }
  });
</script>

<Story name="Default" />
