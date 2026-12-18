import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import { installOwnerSurface, layoutProbe, sourceInstance } from './api-fixture'

test('labels unavailable live measurements instead of displaying zero values', async ({ page }) => {
  const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR
  if (!evidenceDirectory) throw new Error('The E2E evidence directory was not provided.')
  await installOwnerSurface(page, (_request, path) => path === `/instances/${sourceInstance.id}/status`
    ? { body: { state: 'starting', ready: false, pid: 101, uptime_seconds: 0, uptime_available: false, memory_bytes: 0, memory_available: false, cpu_seconds: 0, cpu_available: false, players: [] } }
    : undefined)
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(`/#/instances/${sourceInstance.id}/dashboard`)
  const metrics = page.locator('.observation-strip > div')
  for (const [label, value] of [['Memory in use', 'Not reported'], ['CPU time', 'Not reported'], ['Free storage', 'Not reported'], ['Uptime', 'Not reported'], ['Players', 'Not reported']]) {
    await expect(metrics.filter({ hasText: label }).locator('strong')).toHaveText(value)
  }
  await mkdir(evidenceDirectory, { recursive: true })
  const desktopLayout = await layoutProbe(page)
  await page.screenshot({ path: join(evidenceDirectory, 'dashboard-unavailable-metrics-desktop.png'), fullPage: true })
  await page.setViewportSize({ width: 1920, height: 1080 })
  const wideLayout = await layoutProbe(page)
  expect(wideLayout.documentWidth).toBeLessThanOrEqual(wideLayout.viewport.width)
  await page.screenshot({ path: join(evidenceDirectory, 'dashboard-unavailable-metrics-wide.png'), fullPage: true })
  await page.setViewportSize({ width: 390, height: 844 })
  const mobileLayout = await layoutProbe(page)
  expect(mobileLayout.documentWidth).toBeLessThanOrEqual(mobileLayout.viewport.width)
  const smallTargets = mobileLayout.touchTargets.filter(target => target.width < 44 || target.height < 44)
  expect(smallTargets, `Mobile touch targets below 44px: ${JSON.stringify(smallTargets)}`).toEqual([])
  await page.screenshot({ path: join(evidenceDirectory, 'dashboard-unavailable-metrics-mobile.png'), fullPage: true })
  await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))
  await page.screenshot({ path: join(evidenceDirectory, 'dashboard-unavailable-metrics-mobile-end.png') })
  const mobileEndLayout = await layoutProbe(page)
  await writeFile(join(evidenceDirectory, 'dashboard-measurements-layout.json'), `${JSON.stringify({ desktopLayout, wideLayout, mobileLayout, mobileEndLayout }, null, 2)}\n`)
})

test('keeps reported zero measurements distinct from unavailable values', async ({ page }) => {
  const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR
  if (!evidenceDirectory) throw new Error('The E2E evidence directory was not provided.')
  await installOwnerSurface(page, (_request, path) => path === `/instances/${sourceInstance.id}/status`
    ? { body: { state: 'ready', ready: true, pid: 101, uptime_seconds: 0, uptime_available: true, memory_bytes: 0, memory_available: true, cpu_seconds: 0, cpu_available: true, players: [], disk_free_bytes: 0 } }
    : undefined)
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(`/#/instances/${sourceInstance.id}/dashboard`)
  const metrics = page.locator('.observation-strip > div')
  for (const [label, value] of [['Memory in use', '0 B'], ['CPU time', '0s'], ['Free storage', '0 B'], ['Uptime', '0s'], ['Players', '0']]) {
    await expect(metrics.filter({ hasText: label }).locator('strong')).toHaveText(value)
  }
  await mkdir(evidenceDirectory, { recursive: true })
  await page.screenshot({ path: join(evidenceDirectory, 'dashboard-measured-zero-desktop.png'), fullPage: true })
  await page.setViewportSize({ width: 390, height: 844 })
  const layout = await layoutProbe(page)
  expect(layout.documentWidth).toBeLessThanOrEqual(layout.viewport.width)
  const smallTargets = layout.touchTargets.filter(target => target.width < 44 || target.height < 44)
  expect(smallTargets, `Mobile touch targets below 44px: ${JSON.stringify(smallTargets)}`).toEqual([])
  await page.screenshot({ path: join(evidenceDirectory, 'dashboard-measured-zero-mobile.png'), fullPage: true })
})
