import type { Page } from '@playwright/test';

const row = (department: string, sent: number, opened: number, clicked: number, submitted: number, reported: number) => ({
  department, employees: 10, sent, opened, clicked, submitted, reported, click_rate: clicked / sent, report_rate: reported / sent
});

export const overview = {
  employees: 50,
  campaigns: 3,
  total: { sent: 150, opened: 108, clicked: 38, submitted: 10, reported: 33 },
  click_rate: 0.253,
  report_rate: 0.22,
  departments: [row('Engineering', 30, 16, 1, 0, 9), row('Finance', 30, 25, 15, 5, 4), row('HR', 30, 25, 9, 2, 6), row('Operations', 30, 19, 3, 2, 9), row('Sales', 30, 23, 10, 1, 5)],
  trend: [
    { campaign_id: 'a', name: 'Q3 Parcel notice', date: '2026-09-28T00:00:00.000Z', click_rate: 0.32, report_rate: 0.12 },
    { campaign_id: 'b', name: 'Q3 Document share', date: '2026-10-28T00:00:00.000Z', click_rate: 0.26, report_rate: 0.2 },
    { campaign_id: 'c', name: 'Q4 Payroll update', date: '2026-11-18T00:00:00.000Z', click_rate: 0.18, report_rate: 0.3 }
  ],
  behaviours: [{ kind: 'opened', count: 108 }, { kind: 'clicked', count: 38 }, { kind: 'reported', count: 33 }, { kind: 'submitted', count: 10 }],
  risky_employees: [
    { employee_id: 'e-1', name: 'Aiko Tanaka', department: 'Finance', score: 75, level: 'high' },
    { employee_id: 'e-2', name: 'Ben Sato', department: 'Finance', score: 55, level: 'medium' },
    { employee_id: 'e-3', name: 'Chen Lee', department: 'Sales', score: 40, level: 'medium' }
  ],
  insights: [
    { kind: 'dept_high_click', department: 'Finance', ratio: 2, rate: 0.5, average: 0.253 },
    { kind: 'low_report_rate', rate: 0.22, average: 0.25 }
  ]
};

const names = ['Aiko Tanaka', 'Ben Sato', 'Chen Lee', 'Daichi Ito'];
export const employees = names.map((name, i) => ({
  id: `e-${i}`, name, email: `${name.split(' ')[0].toLowerCase()}@corp.test`, department: ['Finance', 'Sales', 'HR', 'Engineering'][i], manager: ''
}));

export const templates = [
  { id: 't-1', name: 'Package delivery notice', brand: 'Parcelly', category: 'Delivery', difficulty: 2, language: 'en', subject: 'Your parcel', body_html: '<p>Hi</p>', red_flags: [] },
  { id: 't-2', name: 'Shared document', brand: 'NimbusDocs', category: 'Collaboration', difficulty: 1, language: 'en', subject: 'Shared', body_html: '<p>Hi</p>', red_flags: [] }
];

/** Fixed API data so snapshots do not depend on what earlier test runs wrote. */
export async function mockApi(page: Page) {
  await page.addInitScript(() => sessionStorage.setItem('drill.token', 'visual-test'));
  const json = (body: unknown) => ({ status: 200, contentType: 'application/json', body: JSON.stringify(body) });
  await page.route('**/api/dashboard/overview', (r) => r.fulfill(json(overview)));
  await page.route('**/api/employees', (r) => r.fulfill(json(employees)));
  await page.route('**/api/templates', (r) => r.fulfill(json(templates)));
}
