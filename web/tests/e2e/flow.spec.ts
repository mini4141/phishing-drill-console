import { expect, test, type APIRequestContext } from '@playwright/test';
import { join } from 'node:path';
import { ADMIN, apiToken, decodeToken } from './helpers';

const cloud = Boolean(process.env.E2E_CLOUD);
const csv = join(import.meta.dirname, '../../../local/seed/employees.csv');
const MAILPIT = process.env.MAILPIT_URL ?? 'http://localhost:8025';

interface Mail {
  html: string;
  clickUrl: string;
  submitUrl: string;
  pixelUrl: string;
  recipient: string;
}

/** Fetch this campaign's delivered emails: Mailpit locally, the simulated S3 mailbox in the cloud. */
async function campaignMails(request: APIRequestContext, campaign: string): Promise<Mail[]> {
  let htmls: string[] = [];
  if (cloud) {
    const token = await apiToken(request);
    const h = { Authorization: `Bearer ${token}` };
    const list = await (await request.get(`/api/mailbox?campaign=${campaign}`, { headers: h })).json();
    for (const m of list.items) {
      const full = await (await request.get(`/api/mailbox/message?key=${encodeURIComponent(m.key)}`, { headers: h })).json();
      htmls.push(full.html);
    }
  } else {
    const list = await (await request.get(`${MAILPIT}/api/v1/messages?limit=100`)).json();
    for (const m of list.messages as { ID: string }[]) {
      const full = await (await request.get(`${MAILPIT}/api/v1/message/${m.ID}`)).json();
      if (full.HTML.includes('/t/o/') && decodeToken(/\/t\/o\/([^"]+)"/.exec(full.HTML)![1]).campaign === campaign) htmls.push(full.HTML);
    }
  }
  htmls = htmls.filter(Boolean);
  return htmls.map((html) => {
    const pick = (re: RegExp) => decodeURIComponent(re.exec(html)![1]).replace(/&amp;/g, '&');
    const pixelUrl = pick(/src="([^"]+\/t\/o\/[^"]+)"/);
    return {
      html,
      pixelUrl,
      clickUrl: pick(/href="([^"]+\/t\/c\/[^"]+)"/),
      submitUrl: pick(/action="([^"]+\/t\/s\/[^"]+)"/),
      recipient: decodeToken(pixelUrl).recipient
    };
  });
}

test('admin signs in, imports the directory, builds a template, runs a campaign and reads the funnel', async ({ page, request }) => {
  const stamp = Date.now().toString().slice(-8);
  const tplName = `E2E parcel ${stamp}`;

  // F1: login (UI) and CSV import with preview.
  await page.goto('/login');
  await page.getByLabel('Email').fill(ADMIN.email);
  await page.getByLabel('Password').fill(ADMIN.password);
  await page.getByRole('button', { name: 'Sign in' }).click();
  await expect(page.getByRole('heading', { name: 'Organisation overview' })).toBeVisible();

  await page.goto('/directory');
  await page.getByTestId('csv-input').setInputFiles(csv);
  await expect(page.getByTestId('import-summary')).toHaveText('50 valid, 0 with errors');
  await page.getByRole('button', { name: 'Import 50 employees' }).click();
  await expect(page.getByText('Imported 50 employees.')).toBeVisible();
  await expect(page.getByTestId('employee-table').locator('tbody tr')).toHaveCount(50);
  await expect(page.getByTestId('groups')).toContainText('Finance: 10');

  // F2: template editor with live sandboxed preview of merge tags.
  await page.goto('/templates/new');
  await page.getByLabel('Name', { exact: true }).fill(tplName);
  await page.getByLabel('Fictional brand').fill('Parcelly');
  await page.getByLabel('Category').fill('Delivery');
  await page.getByLabel('Subject').fill('Your parcel is waiting, {{first_name}}');
  await page.getByLabel('HTML body').fill(
    '<p>Hi {{first_name}}, your parcel is on hold.</p><p><a href="{{tracking_link}}">Reschedule delivery</a></p>' +
      '<form method="post" action="{{submit_link}}"><button>Confirm address</button></form>'
  );
  await page.getByLabel('Red flags').fill('Urgent tone\nUnexpected parcel');
  const frame = page.frameLocator('iframe[title="Live preview"]');
  await expect(frame.getByText('Hi Aiko, your parcel is on hold.')).toBeVisible();
  expect(await page.locator('iframe[title="Live preview"]').getAttribute('sandbox')).toBe('');
  await page.getByRole('button', { name: 'Save' }).click();
  await expect(page.getByText('Template saved.')).toBeVisible();

  // F3: campaign wizard → launch now.
  await page.goto('/campaigns/new');
  await page.evaluate(() => localStorage.removeItem('drill.campaignDraft'));
  await page.reload();
  await page.getByRole('button', { name: 'Next' }).click();
  await expect(page.getByText('Enter a campaign name.')).toBeVisible(); // step validation
  await page.getByLabel('Campaign name').fill(`E2E campaign ${stamp}`);
  await page.getByLabel(new RegExp(tplName)).check();
  await page.getByRole('button', { name: 'Next' }).click();
  await page.getByRole('checkbox', { name: /^Finance/ }).check();
  await expect(page.getByTestId('target-count')).toHaveText('10 employees will receive this email');
  await page.getByRole('button', { name: 'Next' }).click(); // schedule: now
  await page.getByRole('button', { name: 'Next' }).click(); // lesson
  await page.getByRole('button', { name: 'Next' }).click(); // review
  await page.getByRole('button', { name: 'Launch campaign' }).click();
  await page.waitForURL(/\/campaigns\/c-/);
  const campaign = page.url().split('/').pop()!;
  await expect(page.getByTestId('campaign-status')).toHaveAttribute('data-status', /sending|running/);
  await expect(page.getByTestId('campaign-status')).toHaveAttribute('data-status', 'running', { timeout: 60_000 });
  await expect(page.getByTestId('funnel-sent')).toHaveText('10');

  // F4: the email is delivered; load the pixel (opened), click the link (clicked).
  let mails: Mail[] = [];
  await expect.poll(async () => (mails = await campaignMails(request, campaign)).length, { timeout: 30_000 }).toBe(10);
  const [clicker, reporter] = mails;
  if (!cloud) {
    const view = await page.context().newPage();
    const id = (await (await request.get(`${MAILPIT}/api/v1/messages?limit=1`)).json()).messages[0].ID;
    await view.goto(`${MAILPIT}/view/${id}`);
    await expect(view.locator('body')).toContainText('Parcelly', { timeout: 15_000 });
    await view.close();
  }
  expect((await request.get(clicker.pixelUrl)).ok()).toBeTruthy();

  // F5: click → landing + lesson (3-question quiz).
  const landing = await page.context().newPage();
  await landing.goto(clicker.clickUrl);
  await expect(landing.getByRole('heading', { name: 'This was a phishing drill by your security team' })).toBeVisible();
  await expect(landing.getByTestId('red-flags').locator('li')).toHaveCount(2);
  for (const [q, a] of [['q1', 'b'], ['q2', 'b'], ['q3', 'c']] as const) await landing.locator(`input[name="${q}"][value="${a}"]`).check();
  await landing.getByRole('button', { name: 'Check my answers' }).click();
  await expect(landing.getByTestId('quiz-result')).toHaveText('You got 3 of 3 right.');
  await landing.close();

  // The fake form records only THAT it was submitted; the body is never read.
  const submitted = await request.post(clicker.submitUrl, { form: { password: 'not-recorded' }, maxRedirects: 0 });
  expect(submitted.status()).toBe(303);

  // F7: report through the Outlook add-in task pane (mock mode).
  const pane = await page.context().newPage();
  await pane.goto(`/addin/taskpane.html?mock=1&campaign=${campaign}&recipient=${reporter.recipient}`);
  await pane.getByRole('button', { name: 'Report phishing' }).click();
  await expect(pane.getByText('Thanks, this was a drill. +1 point')).toBeVisible();
  await pane.close();

  // F6: funnel numbers match the events.
  await page.goto(`/campaigns/${campaign}`);
  const expected = { sent: '10', opened: '1', clicked: '1', submitted: '1', reported: '1' };
  for (const [k, v] of Object.entries(expected)) await expect(page.getByTestId(`funnel-${k}`)).toHaveText(v);
  const token = await apiToken(request);
  const results = await (await request.get(`/api/campaigns/${campaign}/results`, { headers: { Authorization: `Bearer ${token}` } })).json();
  expect(results.funnel).toEqual({ sent: 10, opened: 1, clicked: 1, submitted: 1, reported: 1 });

  // Employee timeline shows the quiz completion.
  await page.goto(`/employees/${clicker.recipient}`);
  await expect(page.getByTestId('timeline')).toContainText('Completed the micro-lesson quiz');

  // F6: dashboard insight CTA creates lesson assignments.
  await page.goto('/');
  const cta = page.getByRole('button', { name: /^Assign refresher lesson to / }).first();
  const dept = (await cta.innerText()).replace('Assign refresher lesson to ', '').trim();
  await cta.click();
  await expect(page.getByText('Assigned to 10 employees')).toBeVisible();
  const token2 = await apiToken(request);
  const emps = await (await request.get('/api/employees', { headers: { Authorization: `Bearer ${token2}` } })).json();
  await page.goto(`/employees/${emps.find((e: { department: string }) => e.department === dept).id}`);
  await expect(page.getByText('Phishing refresher')).toBeVisible();
});
