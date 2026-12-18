import { mkdir } from 'node:fs/promises'
import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import { installOwnerSurface, sourceInstance } from './api-fixture'

test('dashboard shows its source instance and lifecycle status', async ({ page }) => {
  const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR
  if (!evidenceDirectory) throw new Error('The E2E evidence directory was not provided.')
  await installOwnerSurface(page)
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(`/#/instances/${sourceInstance.id}/dashboard`)
  await expect(page.getByRole('heading', { name: sourceInstance.name })).toBeVisible()
  await expect(page.getByText('offline', { exact: true })).toHaveCount(2)
  await expect(page.getByRole('button', { name: 'Start', exact: true })).toBeEnabled()
  await mkdir(evidenceDirectory, { recursive: true })
  await page.screenshot({ path: join(evidenceDirectory, 'dashboard-before-duplicate-desktop.png'), fullPage: true })

  await page.setViewportSize({ width: 390, height: 844 })
  const layout = await page.evaluate(() => ({
    viewportWidth: window.innerWidth,
    documentWidth: document.documentElement.scrollWidth,
  }))
  expect(layout.documentWidth).toBeLessThanOrEqual(layout.viewportWidth)
  await page.screenshot({ path: join(evidenceDirectory, 'dashboard-before-duplicate-mobile.png'), fullPage: true })
})
