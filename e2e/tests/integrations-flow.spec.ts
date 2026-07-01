import { test, expect } from '@playwright/test'

test.describe('Integrations flow', () => {
  test('wizard loads and shows connection step', async ({ page }) => {
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@demo.local')
    await page.fill('input[placeholder*="tenant"]', 'demo')
    await page.click('button:has-text("Entrar")')
    await page.waitForURL(/\/(chat|setup)/)

    await page.goto('/settings/integrations')
    await expect(page.getByRole('heading', { name: 'Integraciones de datos' })).toBeVisible()
    await expect(page.getByText('1. Conexión')).toBeVisible()
    await expect(page.getByLabel(/Nombre de la conexión/i)).toBeVisible()
  })

  test('can navigate wizard steps', async ({ page }) => {
    await page.goto('/login')
    await page.fill('input[type="email"]', 'admin@demo.local')
    await page.fill('input[placeholder*="tenant"]', 'demo')
    await page.click('button:has-text("Entrar")')
    await page.waitForURL(/\/(chat|setup)/)

    await page.goto('/settings/integrations')
    await page.getByRole('button', { name: '2. Discovery' }).click()
    await expect(page.getByText(/Data source activo/i)).toBeVisible()
    await page.getByRole('button', { name: '3. Mapeo' }).click()
    await expect(page.getByText(/entidades/i)).toBeVisible()
  })
})
