import { defineConfig } from '@playwright/test';
import * as dotenv from 'dotenv';
import * as path from 'path';

dotenv.config({ path: path.resolve(__dirname, '.env.e2e') });

const apiURL = process.env.E2E_API_URL || 'http://localhost:8080';
const dashboardURL = process.env.E2E_DASHBOARD_URL || 'http://localhost:3001';

export default defineConfig({
  testDir: './tests',
  outputDir: process.env.CI ? '/tmp/erp-chat-e2e-results' : path.resolve(__dirname, 'test-results'),
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  workers: 1,
  timeout: 60000,
  reporter: [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL: dashboardURL,
    trace: 'on-first-retry',
    extraHTTPHeaders: {},
  },
  projects: [
    {
      name: 'api',
      testMatch: /api-.*\.spec\.ts/,
      use: { baseURL: apiURL },
    },
    {
      name: 'dashboard',
      testMatch: /dashboard-.*\.spec\.ts/,
      use: { baseURL: dashboardURL },
    },
  ],
});
