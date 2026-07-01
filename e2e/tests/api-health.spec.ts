import { test, expect } from '@playwright/test';

const API = process.env.E2E_API_URL || 'http://localhost:8080';
const DEMO_TENANT = process.env.E2E_TENANT_ID || '11111111-1111-1111-1111-111111111111';

test.describe('erp-chat API health', () => {
  test('health endpoint returns ok', async ({ request }) => {
    const resp = await request.get(`${API}/api/v1/health`);
    expect(resp.ok()).toBeTruthy();
    const body = await resp.text();
    expect(body).toContain('ok');
  });

  test('widget loader is served', async ({ request }) => {
    const resp = await request.get(`${API}/widget/v1/loader.js`);
    expect(resp.ok()).toBeTruthy();
    const text = await resp.text();
    expect(text.length).toBeGreaterThan(50);
  });
});

test.describe('erp-chat API auth', () => {
  test('login returns bearer token', async ({ request }) => {
    const resp = await request.post(`${API}/api/v1/auth/login`, {
      data: { email: 'dev@erpchat.local', tenant_id: DEMO_TENANT },
    });
    expect(resp.ok()).toBeTruthy();
    const body = await resp.json();
    expect(body.access_token).toBeTruthy();
  });
});
