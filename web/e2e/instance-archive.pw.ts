import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import type { Instance, JobDetail } from '../src/api'
import { installOwnerSurface, sourceInstance, type APIStub } from './api-fixture'

const archiveBackupID = 'dddddddddddddddddddddddddddddddd'
const archiveJobID = 'eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee'
const restoreJobID = 'ffffffffffffffffffffffffffffffff'
const archivedInstance: Instance = {
  ...sourceInstance,
  archived_at: '2026-11-13T02:00:00Z',
  archive_backup_id: archiveBackupID,
}
const archiveJob: JobDetail = {
  job: {
    id: archiveJobID,
    instance_id: sourceInstance.id,
    kind: 'instance_archive',
    state: 'succeeded',
    created_at: 1_794_538_860,
    progress: 100,
    result: { instance: archivedInstance, state: 'archived' },
  },
  steps: [],
}
const restoreJob: JobDetail = {
  job: {
    id: restoreJobID,
    instance_id: sourceInstance.id,
    kind: 'instance_restore',
    state: 'succeeded',
    created_at: 1_794_538_900,
    progress: 100,
    result: { instance: sourceInstance, state: 'active', minecraft_started: false },
  },
  steps: [],
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function parseRecord(raw: string | null): Record<string, unknown> | undefined {
  if (!raw) return undefined
  const value: unknown = JSON.parse(raw)
  return isRecord(value) ? value : undefined
}

test('owner archives after confirmation and restores from the archived instance list', async ({ page, browser }) => {
  const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR
  if (!evidenceDirectory) throw new Error('The E2E evidence directory was not provided.')
  const baseURL = process.env.NEC_E2E_BASE_URL
  if (!baseURL) throw new Error('The E2E base URL was not provided.')

  let archiveCount = 0
  let restoreCount = 0
  let apiFailureCount = 0
  let pageErrorCount = 0
  page.on('pageerror', () => { pageErrorCount += 1 })
  const stub: APIStub = (request, pathname) => {
    if (request.method() === 'POST' && pathname === `/instances/${sourceInstance.id}/archive`) {
      const body = parseRecord(request.postData())
      if (!body || body.confirm !== true) {
        apiFailureCount += 1
        return { status: 400, body: { error: 'Archiving requires explicit confirmation.' } }
      }
      archiveCount += 1
      return { status: 202, body: { ...archiveJob.job, state: 'queued' } }
    }
    if (request.method() === 'POST' && pathname === `/archives/${sourceInstance.id}/restore`) {
      const body = parseRecord(request.postData())
      if (!body || body.confirm !== true) {
        apiFailureCount += 1
        return { status: 400, body: { error: 'Restoring requires explicit confirmation.' } }
      }
      restoreCount += 1
      return { status: 202, body: { ...restoreJob.job, state: 'queued' } }
    }
    if (request.method() === 'GET' && pathname === `/jobs/${archiveJobID}`) return { body: archiveJob }
    if (request.method() === 'GET' && pathname === `/jobs/${restoreJobID}`) return { body: restoreJob }
    if (request.method() === 'GET' && pathname === '/instances/archived') return { body: [archivedInstance] }
    return undefined
  }
  await installOwnerSurface(page, stub)

  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(`/#/instances/${sourceInstance.id}/dashboard`)
  await page.getByRole('button', { name: 'Archive instance' }).click()
  const archiveConfirmation = page.getByRole('dialog')
  await expect(archiveConfirmation.getByRole('heading', { name: `Archive ${sourceInstance.name}?` })).toBeVisible()
  expect(archiveCount).toBe(0)
  await archiveConfirmation.getByRole('button', { name: 'Archive instance' }).click()
  await expect(page.getByRole('heading', { name: 'Job details' })).toBeVisible()
  expect(archiveCount).toBe(1)

  await page.getByRole('link', { name: 'Archived instances' }).click()
  await expect(page.getByRole('heading', { name: 'Archived instances' })).toBeVisible()
  await expect(page.getByText(archiveBackupID, { exact: true })).toBeVisible()
  await mkdir(evidenceDirectory, { recursive: true })
  const desktopLayout = await page.evaluate(() => ({
    viewportWidth: window.innerWidth,
    documentWidth: document.documentElement.scrollWidth,
  }))
  expect(desktopLayout.documentWidth).toBeLessThanOrEqual(desktopLayout.viewportWidth)
  await page.screenshot({ path: join(evidenceDirectory, 'archives-desktop.png'), fullPage: true })

  await page.setViewportSize({ width: 1920, height: 1080 })
  const wideLayout = await page.evaluate(() => ({
    viewportWidth: window.innerWidth,
    documentWidth: document.documentElement.scrollWidth,
  }))
  expect(wideLayout.documentWidth).toBeLessThanOrEqual(wideLayout.viewportWidth)
  await page.screenshot({ path: join(evidenceDirectory, 'archives-wide.png'), fullPage: true })

  const mobileContext = await browser.newContext({
    viewport: { width: 390, height: 844 },
    deviceScaleFactor: 3,
    isMobile: true,
    hasTouch: true,
    colorScheme: 'light',
  })
  let mobileLayout: { viewportWidth: number; documentWidth: number; devicePixelRatio: number; coarsePointer: boolean; touchCapable: boolean; scrollHeight: number }
  try {
    const mobilePage = await mobileContext.newPage()
    mobilePage.on('pageerror', () => { pageErrorCount += 1 })
    await installOwnerSurface(mobilePage, stub)
    await mobilePage.goto(new URL('/#/archives', baseURL).toString())
    await expect(mobilePage.getByRole('heading', { name: 'Archived instances' })).toBeVisible()
    mobileLayout = await mobilePage.evaluate(() => ({
      viewportWidth: window.innerWidth,
      documentWidth: document.documentElement.scrollWidth,
      devicePixelRatio: window.devicePixelRatio,
      coarsePointer: matchMedia('(pointer: coarse)').matches,
      touchCapable: 'ontouchstart' in window,
      scrollHeight: document.documentElement.scrollHeight,
    }))
    expect(mobileLayout.viewportWidth).toBe(390)
    expect(mobileLayout.documentWidth).toBeLessThanOrEqual(mobileLayout.viewportWidth)
    expect(mobileLayout.devicePixelRatio).toBe(3)
    expect(mobileLayout.coarsePointer).toBe(true)
    expect(mobileLayout.touchCapable).toBe(true)
    await mobilePage.screenshot({ path: join(evidenceDirectory, 'archives-mobile.png'), fullPage: true, scale: 'device' })
    if (mobileLayout.scrollHeight > 844) {
      await mobilePage.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))
      await mobilePage.screenshot({ path: join(evidenceDirectory, 'archives-mobile-end.png'), scale: 'device' })
    }
  } finally {
    await mobileContext.close()
  }

  await page.setViewportSize({ width: 320, height: 740 })
  await page.evaluate(() => window.scrollTo(0, 0))
  const narrowLayout = await page.evaluate(() => ({
    viewportWidth: window.innerWidth,
    documentWidth: document.documentElement.scrollWidth,
  }))
  expect(narrowLayout.documentWidth).toBeLessThanOrEqual(narrowLayout.viewportWidth)
  await page.screenshot({ path: join(evidenceDirectory, 'archives-narrow.png'), fullPage: true })

  await page.setViewportSize({ width: 1440, height: 900 })
  await page.getByRole('button', { name: 'Restore' }).click()
  const restoreConfirmation = page.getByRole('dialog')
  await expect(restoreConfirmation.getByRole('heading', { name: `Restore ${sourceInstance.name}?` })).toBeVisible()
  expect(restoreCount).toBe(0)
  await restoreConfirmation.getByRole('button', { name: 'Restore instance' }).click()
  await expect(page.getByRole('heading', { name: 'Job details' })).toBeVisible()
  expect(restoreCount).toBe(1)
  expect(apiFailureCount).toBe(0)
  expect(pageErrorCount).toBe(0)

  await writeFile(join(evidenceDirectory, 'archive-workflow.json'), `${JSON.stringify({
    workflow: 'archive-and-restore-instance',
    instance: sourceInstance.name,
    archiveBackupID,
    actions: ['Confirmed archival after the warning.', 'Reviewed the archived instance and safety backup.', 'Confirmed restoration and followed the durable job.'],
    screenshots: ['archives-desktop.png', 'archives-wide.png', 'archives-mobile.png', ...(mobileLayout.scrollHeight > 844 ? ['archives-mobile-end.png'] : []), 'archives-narrow.png'],
    desktopViewport: { width: 1440, height: 900 },
    wideViewport: wideLayout,
    mobileViewport: mobileLayout,
    mobileHasVerticalScroll: mobileLayout.scrollHeight > 844,
    narrowViewport: narrowLayout,
    archiveCount,
    restoreCount,
    apiFailureCount,
    pageErrorCount,
  }, null, 2)}\n`)
})
