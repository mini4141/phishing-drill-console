import { expect, test } from '@playwright/test';
import { mockApi } from './fixtures';

// Visual snapshots of the key screens in light and dark (data is mocked for stability).
for (const theme of ['light', 'dark'] as const) {
  test.describe(theme, () => {
    test.beforeEach(async ({ page }) => {
      await page.addInitScript((t) => localStorage.setItem('drill.theme', t), theme);
      await mockApi(page);
    });

    test('dashboard', async ({ page }) => {
      await page.goto('/');
      await expect(page.getByRole('heading', { name: 'Organisation overview' })).toBeVisible({ timeout: 30_000 });
      await page.waitForTimeout(500); // chart paints after its lazy import
      await expect(page).toHaveScreenshot(`dashboard-${theme}.png`, { animations: 'disabled', fullPage: true });
    });

    test('campaign wizard', async ({ page }) => {
      await page.goto('/campaigns/new');
      await page.evaluate(() => localStorage.removeItem('drill.campaignDraft'));
      await page.reload();
      await page.getByLabel('Campaign name').fill('Q1 parcel notice');
      await expect(page).toHaveScreenshot(`wizard-${theme}.png`, { animations: 'disabled', fullPage: true });
    });

    test('template editor', async ({ page }) => {
      await page.goto('/templates/new');
      await page.getByLabel('Name', { exact: true }).fill('Package delivery notice');
      await page.getByLabel('Fictional brand').fill('Parcelly');
      await expect(page.frameLocator('iframe[title="Live preview"]').getByText('Hi Aiko,')).toBeVisible();
      await expect(page).toHaveScreenshot(`template-editor-${theme}.png`, { animations: 'disabled', fullPage: true });
    });
  });
}
