import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import { installOwnerSurface, layoutProbe, sourceInstance } from './api-fixture'

test('dashboard keeps recent job state and identifier readable on mobile', async ({ page }) => {
  const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR
  if (!evidenceDirectory) throw new Error('The E2E evidence directory was not provided.')
  await installOwnerSurface(page, (_request, path) => path === '/jobs'
    ? { body: [{ id: 'dddddddddddddddddddddddddddddddd', instance_id: sourceInstance.id, kind: 'start', state: 'running', progress: 40, step: 'Waiting for Minecraft startup verification', created_at: 1_800_000_001 }] }
    : undefined)

  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(`/#/instances/${sourceInstance.id}/dashboard`)
  const recentJobs = page.getByRole('region', { name: 'Recent jobs' })
  await expect(recentJobs.getByText('running', { exact: true })).toBeVisible()
  await expect(recentJobs.getByRole('link', { name: 'dddddddd' })).toBeVisible()
  await mkdir(evidenceDirectory, { recursive: true })
  const desktopLayout = await layoutProbe(page)
  await page.screenshot({ path: join(evidenceDirectory, 'dashboard-active-job-desktop.png'), fullPage: true })

  await page.setViewportSize({ width: 1920, height: 1080 })
  const wideLayout = await layoutProbe(page)
  expect(wideLayout.documentWidth).toBeLessThanOrEqual(wideLayout.viewport.width)
  await page.screenshot({ path: join(evidenceDirectory, 'dashboard-active-job-wide.png'), fullPage: true })

  await page.setViewportSize({ width: 390, height: 844 })
  const mobileLayout = await layoutProbe(page)
  expect(mobileLayout.documentWidth).toBeLessThanOrEqual(mobileLayout.viewport.width)
  const smallTargets = mobileLayout.touchTargets.filter(target => target.width < 44 || target.height < 44)
  expect(smallTargets, `Mobile touch targets below 44px: ${JSON.stringify(smallTargets)}`).toEqual([])
  const scroll = await recentJobs.evaluate(region => ({ scrollWidth: region.scrollWidth, clientWidth: region.clientWidth }))
  expect(scroll.scrollWidth).toBeGreaterThan(scroll.clientWidth)
  await expect(recentJobs.locator('tbody td.job-state .status')).toHaveCSS('white-space', 'nowrap')
  await expect(recentJobs.locator('tbody td.job-id a')).toHaveCSS('white-space', 'nowrap')
  await page.screenshot({ path: join(evidenceDirectory, 'dashboard-active-job-mobile.png'), fullPage: true })

  await recentJobs.evaluate(region => { region.scrollLeft = region.scrollWidth })
  await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))
  const mobileEndLayout = await layoutProbe(page)
  await page.screenshot({ path: join(evidenceDirectory, 'dashboard-active-job-mobile-end.png') })
  for (const layout of [desktopLayout, wideLayout, mobileLayout, mobileEndLayout]) {
    expect(layout.spacing?.headingRatio).toBeGreaterThanOrEqual(1.5)
    expect(layout.spacing?.groupRatio).toBeGreaterThanOrEqual(2)
  }
  await writeFile(join(evidenceDirectory, 'dashboard-active-job-layout.json'), `${JSON.stringify({ desktopLayout, wideLayout, mobileLayout, mobileEndLayout }, null, 2)}\n`)
})
