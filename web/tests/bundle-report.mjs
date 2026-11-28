// Bundle analysis + performance budget for the production build (run after `pnpm build`).
// Usage: node tests/bundle-report.mjs [outFile]
import { readdirSync, statSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { gzipSync } from 'node:zlib';

const root = 'build/_app/immutable';
const files = [];
(function walk(dir) {
  for (const f of readdirSync(dir)) {
    const p = join(dir, f);
    if (statSync(p).isDirectory()) walk(p);
    else if (/\.(js|css)$/.test(f)) {
      const buf = readFileSync(p);
      files.push({ path: p.replace(/\\/g, '/'), raw: buf.length, gz: gzipSync(buf).length });
    }
  }
})(root);
files.sort((a, b) => b.gz - a.gz);

const kb = (n) => (n / 1024).toFixed(1).padStart(7) + ' kB';
const total = files.reduce((a, f) => ({ raw: a.raw + f.raw, gz: a.gz + f.gz }), { raw: 0, gz: 0 });
const chart = files.filter((f) => /chart/i.test(readFileSync(f.path, 'utf8').slice(0, 4000)) && f.gz > 40_000);
const out = [
  `# Bundle report (${files.length} files)`,
  `total: raw ${kb(total.raw)}, gzip ${kb(total.gz)}`,
  '',
  ...files.slice(0, 15).map((f) => `${kb(f.gz)} gz  ${kb(f.raw)} raw  ${f.path.replace(root + '/', '')}`)
];

// Budgets (gzip). Chart.js is loaded lazily, so the initial load must stay small.
const BUDGET_TOTAL_GZ = 260 * 1024;
const BUDGET_LARGEST_GZ = 120 * 1024;
const failures = [];
if (total.gz > BUDGET_TOTAL_GZ) failures.push(`total gzip ${kb(total.gz)} > ${kb(BUDGET_TOTAL_GZ)}`);
if (files[0].gz > BUDGET_LARGEST_GZ) failures.push(`largest chunk ${kb(files[0].gz)} > ${kb(BUDGET_LARGEST_GZ)}`);
out.push('', `budget: total <= ${kb(BUDGET_TOTAL_GZ)}, largest chunk <= ${kb(BUDGET_LARGEST_GZ)}`, failures.length ? `FAIL: ${failures.join('; ')}` : 'PASS', `lazy chart chunk(s): ${chart.length}`);
const text = out.join('\n');
console.log(text);
if (process.argv[2]) writeFileSync(process.argv[2], text + '\n');
if (failures.length) process.exit(1);
