import { test, expect } from '@playwright/test';

const API = process.env.E2E_API_URL || 'http://localhost:8080';
const DEMO_TENANT = process.env.E2E_TENANT_ID || '11111111-1111-1111-1111-111111111111';

async function login(request: import('@playwright/test').APIRequestContext): Promise<string> {
  const resp = await request.post(`${API}/api/v1/auth/login`, {
    data: { email: 'dev@erpchat.local', tenant_id: DEMO_TENANT },
  });
  expect(resp.ok()).toBeTruthy();
  const body = await resp.json();
  return body.access_token as string;
}

test.describe('erp-chat API flows', () => {
  test('setup status and golden questions', async ({ request }) => {
    const token = await login(request);
    const headers = { Authorization: `Bearer ${token}` };

    const statusResp = await request.get(`${API}/api/v1/setup/status`, { headers });
    expect(statusResp.ok()).toBeTruthy();

    const goldenResp = await request.get(`${API}/api/v1/setup/golden-test/questions?connector=lumi`, { headers });
    expect(goldenResp.ok()).toBeTruthy();
    const questions = await goldenResp.json();
    expect(Array.isArray(questions)).toBeTruthy();
    expect(questions.length).toBeGreaterThan(0);
  });

  test('chat session accepts SQL-style question', async ({ request }) => {
    const token = await login(request);
    const headers = { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' };

    const sessResp = await request.post(`${API}/api/v1/chat/sessions`, { headers, data: {} });
    expect(sessResp.ok()).toBeTruthy();
    const sess = await sessResp.json();

    const msgResp = await request.post(`${API}/api/v1/chat/sessions/${sess.id}/messages`, {
      headers,
      data: { content: '¿Cuántos tenants hay?' },
    });
    expect(msgResp.ok()).toBeTruthy();
    const msg = await msgResp.json();
    expect(['sql', 'clarify', 'kpi']).toContain(msg.route);
  });

  test('lumi bootstrap with service key', async ({ request }) => {
    const slug = `e2e-${Date.now()}`;
    const resp = await request.post(`${API}/api/v1/integrations/lumi/bootstrap`, {
      headers: {
        'Content-Type': 'application/json',
        'X-Lumi-Service-Key': process.env.LUMI_SERVICE_KEY || 'lumi-dev-key',
      },
      data: { name: 'E2E Tenant', slug },
    });
    expect(resp.ok()).toBeTruthy();
    const body = await resp.json();
    expect(body.id || body.slug).toBeTruthy();
  });
});
