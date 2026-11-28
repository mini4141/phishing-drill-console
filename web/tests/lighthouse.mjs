// Lighthouse on the signed-in dashboard (production build via `vite preview`).
// Usage: node tests/lighthouse.mjs <outDir>
// Chromium is started by Playwright with a debugging port, signed in, then Lighthouse attaches to it.
import { chromium } from '@playwright/test';
import { spawn, spawnSync } from 'node:child_process';
import { mkdtempSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

const out = process.argv[2] ?? 'lighthouse';
mkdirSync(out, { recursive: true });
const origin = 'http://localhost:4173';
const API = process.env.API_ORIGIN ?? 'http://localhost:8080';

const preview = spawn(process.execPath, ['node_modules/vite/bin/vite.js', 'preview', '--port', '4173', '--strictPort'], { stdio: 'ignore' });
let chrome;
const stop = () => {
  preview.kill();
  chrome?.kill();
};
try {
  for (let i = 0; i < 40; i++) {
    if (await fetch(origin).then((r) => r.ok, () => false)) break;
    await new Promise((r) => setTimeout(r, 500));
  }
  const login = await fetch(`${API}/api/auth/login`, {
    method: 'POST',
    body: JSON.stringify({ email: process.env.ADMIN_EMAIL ?? 'admin@corp.test', password: process.env.ADMIN_PASSWORD ?? 'drill-demo' })
  });
  const { token } = await login.json();

  // Playwright launches Chromium over a pipe, so start it ourselves with a debugging port Lighthouse can use.
  chrome = spawn(chromium.executablePath(), ['--headless=new', '--remote-debugging-port=9333', `--user-data-dir=${mkdtempSync(join(tmpdir(), 'lh-'))}`, '--no-first-run', '--disable-gpu', 'about:blank'], { stdio: 'ignore' });
  for (let i = 0; i < 40; i++) {
    if (await fetch('http://127.0.0.1:9333/json/version').then((r) => r.ok, () => false)) break;
    await new Promise((r) => setTimeout(r, 250));
  }
  const browser = await chromium.connectOverCDP('http://127.0.0.1:9333');
  const page = browser.contexts()[0].pages()[0] ?? (await browser.contexts()[0].newPage());
  await page.goto(`${origin}/login`);
  await page.evaluate((t) => sessionStorage.setItem('drill.token', t), token);
  await browser.close(); // only disconnects from the CDP session; the tab stays open

  const r = spawnSync(
    process.execPath,
    ['node_modules/lighthouse/cli/index.js', `${origin}/`, '--port=9333', '--disable-storage-reset', '--only-categories=performance,accessibility,best-practices', '--output=json', '--output=html', `--output-path=${join(out, 'lighthouse')}`, '--budget-path=tests/budget.json'],
    { encoding: 'utf8' }
  );
  if (r.status !== 0) throw new Error(`lighthouse exit ${r.status} ${r.signal} ${r.error?.message}
` + (r.stderr + r.stdout).slice(-1800));

  const lhr = JSON.parse(readFileSync(join(out, 'lighthouse.report.json'), 'utf8'));
  const score = (c) => Math.round(lhr.categories[c].score * 100);
  const lines = [
    `performance ${score('performance')}`,
    `accessibility ${score('accessibility')}`,
    `best-practices ${score('best-practices')}`,
    `LCP ${Math.round(lhr.audits['largest-contentful-paint'].numericValue)} ms`,
    `CLS ${lhr.audits['cumulative-layout-shift'].numericValue.toFixed(3)}`,
    `TBT ${Math.round(lhr.audits['total-blocking-time'].numericValue)} ms`
  ];
  const fail = [];
  if (score('performance') < 70) fail.push('performance < 70');
  if (score('accessibility') < 90) fail.push('accessibility < 90');
  lines.push(fail.length ? `FAIL: ${fail.join(', ')}` : 'PASS (budget: performance >= 70, accessibility >= 90)');
  writeFileSync(join(out, 'summary.txt'), lines.join('\n') + '\n');
  console.log(lines.join('\n'));
  if (fail.length) process.exitCode = 1;
} finally {
  stop();
}
