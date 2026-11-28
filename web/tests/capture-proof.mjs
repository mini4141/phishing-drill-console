// Drives the running system and captures the proof screenshots + tracking events.
// Usage: node tests/capture-proof.mjs <phase1|phase2> <outDir>
// Env: E2E_BASE_URL, ADMIN_EMAIL, ADMIN_PASSWORD, MAILPIT_URL (local only)
import { chromium } from '@playwright/test';
import { mkdirSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

const [phase = 'phase1', outDir = 'proof-out'] = process.argv.slice(2);
const cloud = phase === 'phase2';
const base = (process.env.E2E_BASE_URL ?? 'http://localhost:5173').replace(/\/$/, '');
const MAILPIT = process.env.MAILPIT_URL ?? 'http://localhost:8025';
const shots = join(outDir, 'screenshots');
mkdirSync(shots, { recursive: true });
mkdirSync(join(outDir, 'logs'), { recursive: true });

const j = async (path, init = {}, token) => {
  const res = await fetch(base + path, { ...init, headers: { 'Content-Type': 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}), ...init.headers } });
  if (!res.ok) throw new Error(`${init.method ?? 'GET'} ${path} -> ${res.status}`);
  return res.json();
};
const decode = (tok) => JSON.parse(Buffer.from(tok.split('/').pop().replace('.png', '').split('.')[0], 'base64url').toString());
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

const { token } = await j('/api/auth/login', { method: 'POST', body: JSON.stringify({ email: process.env.ADMIN_EMAIL ?? 'admin@corp.test', password: process.env.ADMIN_PASSWORD ?? 'drill-demo' }) });

// 1) Run a real campaign: Finance + Sales, "Package delivery notice (medium)".
const campaign = await j('/api/campaigns', {
  method: 'POST',
  body: JSON.stringify({ name: 'Package delivery notice (medium)', template_id: 't-parcelly-delivery', departments: ['Finance', 'Sales'], lesson_id: 'default', base_url: base })
}, token);
await j(`/api/campaigns/${campaign.id}/launch`, { method: 'POST' }, token);
for (let i = 0; i < 90; i++) {
  const c = await j(`/api/campaigns/${campaign.id}`, {}, token);
  if (c.status === 'running') break;
  await sleep(1000);
}

// 2) Read the delivered emails.
let htmls = [];
if (cloud) {
  const list = await j(`/api/mailbox?campaign=${campaign.id}`, {}, token);
  for (const m of list.items) htmls.push((await j(`/api/mailbox/message?key=${encodeURIComponent(m.key)}`, {}, token)).html);
} else {
  const list = await (await fetch(`${MAILPIT}/api/v1/messages?limit=100`)).json();
  for (const m of list.messages) {
    const full = await (await fetch(`${MAILPIT}/api/v1/message/${m.ID}`)).json();
    const t = /\/t\/o\/([^"]+)"/.exec(full.HTML)?.[1];
    if (t && decode(t).campaign === campaign.id) htmls.push(full.HTML);
  }
}
const mails = htmls.map((h) => ({
  pixel: /src="([^"]+\/t\/o\/[^"]+)"/.exec(h)[1],
  click: /href="([^"]+\/t\/c\/[^"]+)"/.exec(h)[1]
}));
mails.forEach((m) => (m.recipient = decode(m.pixel).recipient));

// 3) Employee behaviour: 12 open, 6 click, 3 report.
for (const m of mails.slice(0, 12)) await fetch(m.pixel);
const clickers = mails.slice(0, 6);
for (const m of clickers) await fetch(m.click);
const reporters = mails.slice(6, 9);
for (const m of reporters) await j('/api/reports', { method: 'POST', headers: { 'X-Drill-Campaign': campaign.id }, body: JSON.stringify({ campaign: campaign.id, recipient: m.recipient }) });

// 4) Screenshots.
const browser = await chromium.launch();
const ctx = await browser.newContext({ viewport: { width: 1280, height: 900 }, locale: 'en-US', timezoneId: 'UTC' });
await ctx.addInitScript((t) => sessionStorage.setItem('drill.token', t), token);
const page = await ctx.newPage();
const shot = async (name, opts = {}) => page.screenshot({ path: join(shots, `${name}.png`), fullPage: true, animations: 'disabled', ...opts });
const names = cloud
  ? { dash: '01-cf-dashboard', mailbox: '02-cf-mailbox-viewer', landing: '03-cf-landing', funnel: '04-cf-funnel' }
  : { dash: '01-dashboard-overview', editor: '02-template-editor', wizard: '03-campaign-wizard', mailpit: '04-mailpit-inbox', landing: '05-drill-landing-lesson', funnel: '06-campaign-funnel', heat: '07-dept-heatmap', risk: '08-employee-risk', pane: '09-outlook-taskpane', story: '10-storybook', ja: '11-dashboard-ja' };

await page.goto(`${base}/`);
await page.getByRole('heading', { name: 'Organisation overview' }).waitFor();
await sleep(1200);
await shot(names.dash);

if (cloud) {
  await page.goto(`${base}/mailbox`);
  await page.getByTestId('mailbox-list').waitFor();
  await page.getByTestId('mailbox-list').locator('button').first().click();
  await page.locator('iframe').waitFor();
  await sleep(800);
  await shot(names.mailbox);
}

// Landing + lesson for the first clicker.
const landing = await ctx.newPage();
await landing.goto(clickers[0].click);
await landing.getByRole('heading', { name: 'This was a phishing drill by your security team' }).waitFor();
for (const [q, a] of [['q1', 'b'], ['q2', 'b'], ['q3', 'c']]) await landing.locator(`input[name="${q}"][value="${a}"]`).check();
await landing.getByRole('button', { name: 'Check my answers' }).click();
await landing.getByTestId('quiz-result').waitFor();
await sleep(400);
await landing.screenshot({ path: join(shots, `${names.landing}.png`), fullPage: true });
await landing.close();

await page.goto(`${base}/campaigns/${campaign.id}`);
await page.getByTestId('funnel-sent').waitFor();
await sleep(1000);
await shot(names.funnel);

if (!cloud) {
  await page.goto(`${base}/templates/t-parcelly-delivery`);
  await page.frameLocator('iframe[title="Live preview"]').getByText('Hi Aiko').waitFor();
  await shot(names.editor);

  await page.goto(`${base}/campaigns/new`);
  await page.evaluate(() => localStorage.removeItem('drill.campaignDraft'));
  await page.reload();
  await page.getByLabel('Campaign name').fill('Package delivery notice (medium)');
  await page.getByRole('radio', { name: /Package delivery notice/ }).check();
  await page.getByRole('button', { name: 'Next' }).click();
  await page.getByRole('checkbox', { name: /^Finance/ }).check();
  await page.getByRole('checkbox', { name: /^Sales/ }).check();
  await shot(names.wizard);

  const mp = await ctx.newPage();
  await mp.goto(MAILPIT);
  await mp.waitForSelector('text=Parcelly', { timeout: 15000 }).catch(() => {});
  await sleep(800);
  await mp.screenshot({ path: join(shots, `${names.mailpit}.png`) });
  await mp.close();

  await page.goto(`${base}/`);
  await page.getByTestId('heat-Finance-clicked').waitFor();
  await page.getByRole('heading', { name: 'Department heatmap' }).locator('xpath=ancestor::section').screenshot({ path: join(shots, `${names.heat}.png`) });

  await page.goto(`${base}/employees/${clickers[0].recipient}`);
  await page.getByTestId('timeline').waitFor();
  await shot(names.risk);

  const pane = await ctx.newPage();
  await pane.setViewportSize({ width: 360, height: 360 });
  await pane.goto(`${base}/addin/taskpane.html?mock=1&campaign=${campaign.id}&recipient=${reporters[0].recipient}`);
  await pane.getByRole('button', { name: 'Report phishing' }).click();
  await pane.getByText('Thanks, this was a drill. +1 point').waitFor();
  await pane.screenshot({ path: join(shots, `${names.pane}.png`) });
  await pane.close();

  const sb = await ctx.newPage();
  await sb.goto('http://localhost:6006/?path=/story/features-resultsfunnel--default');
  await sb.waitForSelector('#storybook-preview-iframe');
  await sleep(2500);
  await sb.screenshot({ path: join(shots, `${names.story}.png`) });
  await sb.close();

  const ja = await browser.newContext({ viewport: { width: 1280, height: 900 }, locale: 'ja-JP', timezoneId: 'Asia/Tokyo' });
  await ja.addInitScript((t) => { sessionStorage.setItem('drill.token', t); localStorage.setItem('drill.locale', 'ja'); }, token);
  const jp = await ja.newPage();
  await jp.goto(`${base}/`);
  await jp.getByRole('heading', { name: '組織の概要' }).waitFor();
  await sleep(1200);
  await jp.screenshot({ path: join(shots, `${names.ja}.png`), fullPage: true });
  await ja.close();
}
await browser.close();

// 5) Tracking events of this campaign (from the employee timelines).
const emps = await j('/api/employees', {}, token);
const events = [];
for (const e of emps.filter((x) => ['Finance', 'Sales'].includes(x.department))) {
  const t = await j(`/api/employees/${e.id}/timeline`, {}, token);
  for (const ev of t.events) if (ev.campaign_id === campaign.id) events.push({ ...ev, department: e.department });
}
events.sort((a, b) => a.ts.localeCompare(b.ts));
writeFileSync(join(outDir, 'logs', 'tracking-events.json'), JSON.stringify({ campaign: campaign.id, count: events.length, events }, null, 2));
const results = await j(`/api/campaigns/${campaign.id}/results`, {}, token);
writeFileSync(join(outDir, 'logs', 'campaign-results.json'), JSON.stringify(results, null, 2));
console.log('captured', campaign.id, JSON.stringify(results.funnel));
