import type { Preview } from '@storybook/sveltekit';
import { addMessages, init } from 'svelte-i18n';
import en from '../src/lib/i18n/en.json';
import '../src/lib/ui/tokens.css';

addMessages('en', en);
init({ fallbackLocale: 'en', initialLocale: 'en' });

const preview: Preview = {
  globalTypes: {
    theme: { description: 'Design-token theme', toolbar: { icon: 'circlehollow', items: ['light', 'dark'], dynamicTitle: true } }
  },
  initialGlobals: { theme: 'light' },
  decorators: [
    (story, context) => {
      document.documentElement.dataset.theme = (context.globals.theme as string) ?? 'light';
      return story();
    }
  ],
  parameters: { layout: 'padded', a11y: { test: 'error' } }
};
export default preview;
