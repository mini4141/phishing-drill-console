import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

// Storybook interaction tests + visual snapshots (local stand-in for Chromatic).
// Play functions run when a story renders; a failing play function shows Storybook's error overlay.
interface Entry {
  id: string;
  type: string;
  title: string;
}

test('every story renders, passes its play function and axe, and matches its snapshot', async ({ page, request }) => {
  const index = (await (await request.get('/index.json')).json()) as { entries: Record<string, Entry> };
  const stories = Object.values(index.entries).filter((e) => e.type === 'story');
  expect(stories.length).toBeGreaterThan(15);

  for (const theme of ['light', 'dark']) {
    for (const s of stories) {
      if (theme === 'dark' && !/^ui-(button|badge|alert)|results|heatmap/.test(s.id)) continue;
      await page.goto(`/iframe.html?id=${s.id}&viewMode=story&globals=theme:${theme}`);
      await page.locator('body.sb-show-main').waitFor();
      await page.waitForTimeout(600); // let play functions finish
      expect(await page.locator('body.sb-show-errordisplay').count(), `play function failed: ${s.id}`).toBe(0);
      const axe = await new AxeBuilder({ page }).include('#storybook-root').analyze();
      expect(axe.violations.filter((v) => v.impact === 'serious' || v.impact === 'critical'), `axe: ${s.id}`).toEqual([]);
      // Snapshots are platform specific, so CI checks play functions and axe only.
      if (!process.env.CI) await expect(page.locator('#storybook-root')).toHaveScreenshot(`${s.id}-${theme}.png`, { animations: 'disabled' });
    }
  }
});
