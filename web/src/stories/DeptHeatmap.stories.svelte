<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import DeptHeatmap from '$lib/features/dashboard/DeptHeatmap.svelte';

  const row = (department: string, sent: number, opened: number, clicked: number, submitted: number, reported: number) => ({
    department, employees: 10, sent, opened, clicked, submitted, reported, click_rate: clicked / sent, report_rate: reported / sent
  });

  const { Story } = defineMeta({
    title: 'Features/DeptHeatmap',
    component: DeptHeatmap,
    tags: ['autodocs'],
    args: { rows: [row('Finance', 30, 25, 15, 5, 4), row('Sales', 30, 23, 10, 1, 5), row('Engineering', 30, 16, 1, 0, 9)] }
  });
</script>

<Story name="Default" />
