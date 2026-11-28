import { browser } from '$app/environment';

export type Theme = 'light' | 'dark';

function initial(): Theme {
  if (!browser) return 'light';
  const saved = localStorage.getItem('drill.theme');
  if (saved === 'light' || saved === 'dark') return saved;
  return matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

let current = $state<Theme>(initial());

/** Light/dark theme (runes state). Applying it sets data-theme on <html>, which swaps the design tokens. */
export const theme = {
  get value() {
    return current;
  },
  apply() {
    document.documentElement.dataset.theme = current;
  },
  set(t: Theme) {
    current = t;
    localStorage.setItem('drill.theme', t);
    this.apply();
  }
};
