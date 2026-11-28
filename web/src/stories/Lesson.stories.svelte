<script module lang="ts">
  import { defineMeta } from '@storybook/addon-svelte-csf';
  import { expect, fn, userEvent, within } from 'storybook/test';
  import Lesson from '$lib/features/drill/Lesson.svelte';

  const { Story } = defineMeta({ title: 'Features/Lesson quiz', component: Lesson, tags: ['autodocs'], args: { oncomplete: fn(async () => {}) } });
</script>

<Story
  name="Answer all correctly"
  play={async ({ canvasElement, args }) => {
    const c = within(canvasElement);
    await userEvent.click(c.getByLabelText('Stop, verify through a channel you already trust'));
    await userEvent.click(c.getByLabelText('The real destination when you hover over the link'));
    await userEvent.click(c.getByLabelText('Use the Report phishing button'));
    await userEvent.click(c.getByRole('button', { name: 'Check my answers' }));
    await expect(await c.findByTestId('quiz-result')).toHaveTextContent('3 of 3');
    await expect(args.oncomplete).toHaveBeenCalledWith(3);
  }}
/>
