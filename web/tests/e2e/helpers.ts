import { expect, type APIRequestContext, type Page } from '@playwright/test';

export const ADMIN = {
  email: process.env.ADMIN_EMAIL ?? 'admin@corp.test',
  password: process.env.ADMIN_PASSWORD ?? 'drill-demo'
};

export async function apiToken(request: APIRequestContext): Promise<string> {
  const res = await request.post('/api/auth/login', { data: ADMIN });
  expect(res.ok()).toBeTruthy();
  return (await res.json()).token;
}

/** Start a page already signed in (the session token lives in sessionStorage). */
export async function signIn(page: Page, request: APIRequestContext) {
  const token = await apiToken(request);
  await page.addInitScript((t) => sessionStorage.setItem('drill.token', t), token);
}

export interface TokenClaims {
  campaign: string;
  recipient: string;
  kind: string;
}

export function decodeToken(urlOrToken: string): TokenClaims {
  const tok = urlOrToken.split('/').pop()!.replace('.png', '');
  return JSON.parse(Buffer.from(tok.split('.')[0], 'base64url').toString());
}
