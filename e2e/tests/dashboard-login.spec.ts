import { test, expect } from '@playwright/test';

test.describe('erp-chat dashboard login', () => {
  test('login page loads and navigates to setup', async ({ page }) => {
    await page.goto('/login');
    await expect(page.locator('h2')).toContainText('Ingresar');
    await page.locator('button.btn').click();
    await page.waitForURL(/\/setup\//, { timeout: 30000 });
    expect(page.url()).toMatch(/\/setup\//);
  });
});
