import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import { installOwnerSurface, sourceInstance, type APIStub } from './api-fixture'

const changedMod = {
  filename: 'widget.jar',
  sha512: 'a'.repeat(128),
  project_id: 'widget-project',
  name: 'Widget',
  version: '1.0.0',
  version_id: 'widget-version',
  managed: false,
  pinned: false,
  update_available: false,
  locally_changed: true,
  reason: 'Locally changed since the managed lock; restore the verified file before managing it.',
}

const policy = {
  mode: 'manual',
  interval_hours: 24,
  window_start: '02:00',
  window_end: '04:00',
  timezone: 'UTC',
  postpone_players: true,
}

test('owner identifies a locally changed mod and cannot adopt it', async ({ page, browser }) => {
  const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR
  const baseURL = process.env.NEC_E2E_BASE_URL
  if (!evidenceDirectory || !baseURL) throw new Error('The E2E evidence directory or base URL was not provided.')
  const prefix = process.env.NEC_E2E_CAPTURE_PREFIX ?? 'modrinth'
  const stub: APIStub = (_request, pathname) => {
    if (pathname === `/instances/${sourceInstance.id}/mods`) return { body: [changedMod] }
    if (pathname === `/instances/${sourceInstance.id}/mods/policy`) return { body: policy }
    return undefined
  }
  let pageErrorCount = 0
  page.on('pageerror', () => { pageErrorCount += 1 })
  await mkdir(evidenceDirectory, { recursive: true })
  await installOwnerSurface(page, stub)
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(new URL(`/#/instances/${sourceInstance.id}/mods`, baseURL).toString())
  await expect(page.getByRole('heading', { name: 'Fabric mods' })).toBeVisible()

  const desktopLayout = await page.evaluate(() => ({
    viewportWidth: window.innerWidth,
    documentWidth: document.documentElement.scrollWidth,
    scrollHeight: document.documentElement.scrollHeight,
  }))
  expect(desktopLayout.documentWidth).toBeLessThanOrEqual(desktopLayout.viewportWidth)
  await page.screenshot({ path: join(evidenceDirectory, `${prefix}-mods-desktop.png`), fullPage: true })

  await page.setViewportSize({ width: 1920, height: 1080 })
  const wideLayout = await page.evaluate(() => ({
    viewportWidth: window.innerWidth,
    documentWidth: document.documentElement.scrollWidth,
  }))
  expect(wideLayout.documentWidth).toBeLessThanOrEqual(wideLayout.viewportWidth)
  await page.screenshot({ path: join(evidenceDirectory, `${prefix}-mods-wide.png`), fullPage: true })

  const mobileContext = await browser.newContext({
    viewport: { width: 390, height: 844 },
    deviceScaleFactor: 3,
    isMobile: true,
    hasTouch: true,
    colorScheme: 'light',
  })
  let mobileLayout: { viewportWidth: number; documentWidth: number; devicePixelRatio: number; coarsePointer: boolean; scrollHeight: number }
  try {
    const mobilePage = await mobileContext.newPage()
    mobilePage.on('pageerror', () => { pageErrorCount += 1 })
    await installOwnerSurface(mobilePage, stub)
    await mobilePage.goto(new URL(`/#/instances/${sourceInstance.id}/mods`, baseURL).toString())
    await expect(mobilePage.getByRole('heading', { name: 'Fabric mods' })).toBeVisible()
    mobileLayout = await mobilePage.evaluate(() => ({
      viewportWidth: window.innerWidth,
      documentWidth: document.documentElement.scrollWidth,
      devicePixelRatio: window.devicePixelRatio,
      coarsePointer: matchMedia('(pointer: coarse)').matches,
      scrollHeight: document.documentElement.scrollHeight,
    }))
    expect(mobileLayout.viewportWidth).toBe(390)
    expect(mobileLayout.documentWidth).toBeLessThanOrEqual(mobileLayout.viewportWidth)
    expect(mobileLayout.devicePixelRatio).toBe(3)
    expect(mobileLayout.coarsePointer).toBe(true)
    await mobilePage.screenshot({ path: join(evidenceDirectory, `${prefix}-mods-mobile.png`), fullPage: true, scale: 'device' })
    if (mobileLayout.scrollHeight > 844) {
      await mobilePage.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))
      await mobilePage.screenshot({ path: join(evidenceDirectory, `${prefix}-mods-mobile-end.png`), scale: 'device' })
    }
  } finally {
    await mobileContext.close()
  }

  await expect(page.getByText('Local change', { exact: true })).toBeVisible()
  await expect(page.getByText(/Locally changed since the managed lock/)).toBeVisible()
  await expect(page.getByText('Restore the verified file before managing it', { exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Adopt exact hash' })).toHaveCount(0)
  expect(pageErrorCount).toBe(0)
  await writeFile(join(evidenceDirectory, `${prefix}-mods-layout.json`), JSON.stringify({
    route: `/#/instances/${sourceInstance.id}/mods`,
    desktopLayout,
    wideLayout,
    mobileLayout,
    screenshots: [`${prefix}-mods-desktop.png`, `${prefix}-mods-wide.png`, `${prefix}-mods-mobile.png`],
  }, null, 2))
})

test('owner enables automatic-safe mod updates only after explicit confirmation', async ({ page }) => {
  const baseURL = process.env.NEC_E2E_BASE_URL
  if (!baseURL) throw new Error('The E2E base URL was not provided.')
  const changes: { body: unknown; csrf: string | null }[] = []
  const stub: APIStub = async (request, pathname) => {
    if (pathname === `/instances/${sourceInstance.id}/mods`) return { body: [] }
    if (pathname === `/instances/${sourceInstance.id}/mods/policy` && request.method() === 'GET') return { body: policy }
    if (pathname === `/instances/${sourceInstance.id}/mods/policy` && request.method() === 'PUT') {
      changes.push({ body: request.postDataJSON(), csrf: await request.headerValue('x-csrf-token') })
      return { body: { ...policy, mode: 'automatic-safe', interval_hours: 48, window_start: '03:00', window_end: '05:00', timezone: 'UTC' } }
    }
    return undefined
  }
  await installOwnerSurface(page, stub)
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(new URL(`/#/instances/${sourceInstance.id}/mods`, baseURL).toString())
  await expect(page.getByRole('heading', { name: 'Update policy' })).toBeVisible()
  await page.getByLabel('Policy').selectOption('automatic-safe')
  await page.getByLabel('Check interval (hours)').fill('48')
  await page.getByLabel('Window starts').fill('03:00')
  await page.getByLabel('Window ends').fill('05:00')
  await page.getByLabel('IANA timezone').fill('UTC')
  await page.getByRole('button', { name: 'Save update policy' }).click()

  const confirmation = page.getByRole('dialog', { name: 'Enable unattended compatible updates?' })
  await expect(confirmation).toBeVisible()
  expect(changes).toHaveLength(0)
  await confirmation.locator('.dialog-actions').getByRole('button', { name: 'Cancel', exact: true }).click()
  expect(changes).toHaveLength(0)

  await page.getByRole('button', { name: 'Save update policy' }).click()
  await confirmation.locator('.dialog-actions').getByRole('button', { name: 'Enable automatic-safe updates' }).click()
  await expect(page.getByText('Update policy saved.')).toBeVisible()
  expect(changes).toEqual([{
    body: { mode: 'automatic-safe', interval_hours: 48, window_start: '03:00', window_end: '05:00', timezone: 'UTC', postpone_players: true },
    csrf: 'test-csrf',
  }])
})
