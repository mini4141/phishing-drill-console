import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { signIn } from './helpers';

// axe checks on the main screens (serious and critical violations fail).
for (const [name, path] of [['login', '/login'], ['dashboard', '/'], ['campaigns', '/campaigns'], ['wizard', '/campaigns/new'], ['templates', '/templates'], ['directory', '/directory']] as const) {
  test(`a11y: ${name}`, async ({ page, request }) => {
    if (name !== 'login') await signIn(page, request);
    await page.goto(path);
    await page.getByRole('heading', { level: 1 }).first().waitFor();
    await page.waitForTimeout(400);
    const results = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa']).analyze();
    const bad = results.violations.filter((v) => v.impact === 'serious' || v.impact === 'critical');
    expect(bad.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`)).toEqual([]);
  });
}
