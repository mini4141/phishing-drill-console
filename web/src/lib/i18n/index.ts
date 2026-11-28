import { browser } from '$app/environment';
import { addMessages, getLocaleFromNavigator, init, locale, waitLocale } from 'svelte-i18n';
import { derived } from 'svelte/store';
import en from './en.json';
import ja from './ja.json';

export const LOCALES = ['en', 'ja'] as const;
export type Locale = (typeof LOCALES)[number];

addMessages('en', en);
addMessages('ja', ja);

function initial(): Locale {
  const saved = browser ? localStorage.getItem('drill.locale') : null;
  if (saved === 'en' || saved === 'ja') return saved;
  return getLocaleFromNavigator()?.startsWith('ja') ? 'ja' : 'en';
}

export async function setupI18n() {
  await init({ fallbackLocale: 'en', initialLocale: initial() });
  await waitLocale();
}

export function setLocale(l: Locale) {
  locale.set(l);
  if (browser) {
    localStorage.setItem('drill.locale', l);
    document.documentElement.lang = l;
  }
}

/** Locale-aware formatters (always Intl). Use as `$fmt.percent(x)` so components re-render on locale change. */
export const fmt = derived(locale, ($l) => {
  const tag = $l ?? 'en';
  return {
    percent: (v: number) => new Intl.NumberFormat(tag, { style: 'percent', maximumFractionDigits: 0 }).format(v),
    number: (v: number) => new Intl.NumberFormat(tag).format(v),
    dateTime: (iso: string) =>
      new Intl.DateTimeFormat(tag, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(iso)),
    date: (iso: string) => new Intl.DateTimeFormat(tag, { dateStyle: 'medium' }).format(new Date(iso))
  };
});
