import '@testing-library/jest-dom/vitest';
import { addMessages, init } from 'svelte-i18n';
import en from './src/lib/i18n/en.json';

addMessages('en', en);
init({ fallbackLocale: 'en', initialLocale: 'en' });
