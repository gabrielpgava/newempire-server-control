import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import type { Backup, BackupProfile, Job, RestorePreview } from '../src/api'
import { installOwnerSurface, sourceInstance, type APIStub } from './api-fixture'

const profileID = '11111111111111111111111111111111'
const backupID = '22222222222222222222222222222222'
const backupJobID = '33333333333333333333333333333333'
const restoreJobID = '44444444444444444444444444444444'
const previewHash = 'a'.repeat(64)

function record(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

const existingBackup: Backup = {
  id: backupID,
  instance_id: sourceInstance.id,
  created_at: 1_794_538_860,
  size: 1024,
  sha256: 'b'.repeat(64),
  note: 'Selected world snapshot',
  verified: true,
  local: true,
}

const queuedBackup: Job = {
  id: backupJobID,
  instance_id: sourceInstance.id,
  kind: 'backup',
  state: 'queued',
  created_at: 1_794_538_860,
}

const restorePreview: RestorePreview = {
  preview_hash: previewHash,
  selection: { include: ['world'], exclude: ['world/playerdata'] },
  files: [{ path: 'world/level.dat', size: 128 }],
  file_count: 1,
  total_bytes: 128,
  effects: [
    { path: 'world/level.dat', action: 'replace', directory: false, size: 128 },
    { path: 'world/new-region.dat', action: 'remove', directory: false, size: 32 },
  ],
  warnings: ['Only selected paths will be replaced.'],
}

test('owner saves a selective backup profile and confirms an exact restore preview', async ({ page, browser }) => {
  const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR
  const baseURL = process.env.NEC_E2E_BASE_URL
  if (!evidenceDirectory || !baseURL) throw new Error('The isolated E2E evidence directory and base URL are required.')

  let profiles: BackupProfile[] = []
  let profileSaveCount = 0
  let backupCount = 0
  let restoreCount = 0
  let apiFailureCount = 0
  let pageErrorCount = 0
  let backupBody: Record<string, unknown> | undefined
  let restoreBody: Record<string, unknown> | undefined
  page.on('pageerror', () => { pageErrorCount += 1 })

  const stub: APIStub = (request, pathname) => {
    const method = request.method()
    const base = `/instances/${sourceInstance.id}/backups`
    if (method === 'GET' && pathname === base) return { body: [existingBackup] }
    if (method === 'GET' && pathname === `${base}/profiles`) return { body: profiles }
    if (method === 'POST' && pathname === `${base}/profiles`) {
      const body: unknown = JSON.parse(request.postData() ?? '{}')
      if (!record(body) || body.name !== 'World recovery' || !record(body.selection) ||
        JSON.stringify(body.selection.include) !== JSON.stringify(['world']) ||
        JSON.stringify(body.selection.exclude) !== JSON.stringify(['world/playerdata'])) {
        apiFailureCount += 1
        return { status: 400, body: { error: 'The submitted profile did not match the reviewed selection.' } }
      }
      profileSaveCount += 1
      const profile: BackupProfile = {
        id: profileID,
        name: 'World recovery',
        selection: { include: ['world'], exclude: ['world/playerdata'] },
      }
      profiles = [profile]
      return { status: 200, body: profile }
    }
    if (method === 'POST' && pathname === base) {
      const body: unknown = JSON.parse(request.postData() ?? '{}')
      if (!record(body) || body.profile_id !== profileID || body.online !== false) {
        apiFailureCount += 1
        return { status: 400, body: { error: 'The backup request did not use the selected profile.' } }
      }
      backupCount += 1
      backupBody = body
      return { status: 202, body: queuedBackup }
    }
    if (method === 'GET' && pathname === `${base}/${backupID}/preview`) return { body: restorePreview }
    if (method === 'POST' && pathname === `${base}/${backupID}/restore`) {
      const body: unknown = JSON.parse(request.postData() ?? '{}')
      if (!record(body) || body.confirm !== true || body.preview_hash !== previewHash) {
        apiFailureCount += 1
        return { status: 400, body: { error: 'The current exact restore preview is required.' } }
      }
      restoreCount += 1
      restoreBody = body
      return {
        status: 202,
        body: { id: restoreJobID, instance_id: sourceInstance.id, kind: 'restore', state: 'queued', created_at: 1_794_538_900 },
      }
    }
    return undefined
  }

  await installOwnerSurface(page, stub)
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(new URL(`/#/instances/${sourceInstance.id}/backups`, baseURL).toString())
  await expect(page.getByRole('heading', { name: 'Backups' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Create backup' })).toBeEnabled()
  await expect(page.getByText('Active world: world')).toBeVisible()
  await expect(page.getByText('Detected instance recovery paths')).toBeVisible()
  await page.getByLabel('Profile name').fill('World recovery')
  await page.getByRole('button', { name: 'Include this world' }).click()
  await expect(page.getByLabel('Included relative paths')).toHaveValue('world')
  await page.getByLabel('Excluded relative paths').fill('world/playerdata')
  await page.getByRole('button', { name: 'Save profile' }).click()
  await expect(page.getByRole('button', { name: 'Update profile' })).toBeVisible()
  expect(profileSaveCount).toBe(1)
  await expect(page.getByLabel('Backup profile')).toHaveValue(profileID)
  await expect(page.getByText('Selected profile includes world and excludes world/playerdata.')).toBeVisible()

  await page.getByRole('button', { name: 'Create backup' }).click()
  await expect(page.getByRole('link', { name: `Follow job ${backupJobID.slice(0, 8)}` })).toBeVisible()
  expect(backupCount).toBe(1)
  expect(backupBody?.profile_id).toBe(profileID)

  await page.getByRole('button', { name: 'Restore preview' }).click()
  await expect(page.getByRole('heading', { name: /Affected paths/ })).toBeVisible()
  await expect(page.getByText('world/new-region.dat', { exact: true })).toBeVisible()
  expect(restoreCount).toBe(0)
  await mkdir(evidenceDirectory, { recursive: true })
  await page.evaluate(() => {
    document.documentElement.style.scrollBehavior = 'auto'
    if (document.activeElement instanceof HTMLElement) document.activeElement.blur()
    window.scrollTo(0, 0)
  })
  await page.waitForFunction(() => window.scrollY === 0)
  const desktopLayout = await page.evaluate(() => ({
    viewportWidth: window.innerWidth,
    documentWidth: document.documentElement.scrollWidth,
  }))
  expect(desktopLayout.documentWidth).toBeLessThanOrEqual(desktopLayout.viewportWidth)
  await page.screenshot({ path: join(evidenceDirectory, 'selective-backup-desktop.png'), fullPage: true })

  await page.getByRole('button', { name: 'Restore this backup' }).click()
  const confirmation = page.getByRole('dialog')
  await expect(confirmation.getByRole('heading', { name: `Restore ${sourceInstance.name}?` })).toBeVisible()
  await confirmation.getByRole('textbox').fill(sourceInstance.name)
  expect(restoreCount).toBe(0)
  await confirmation.getByRole('button', { name: 'Restore backup' }).click()
  await expect(page.getByRole('link', { name: `Follow job ${restoreJobID.slice(0, 8)}` })).toBeVisible()
  expect(restoreCount).toBe(1)
  expect(restoreBody?.preview_hash).toBe(previewHash)

  const mobileContext = await browser.newContext({
    viewport: { width: 390, height: 844 },
    deviceScaleFactor: 3,
    isMobile: true,
    hasTouch: true,
    colorScheme: 'light',
  })
  let mobileLayout: { viewportWidth: number; documentWidth: number; devicePixelRatio: number; coarsePointer: boolean; touchCapable: boolean }
  try {
    const mobilePage = await mobileContext.newPage()
    mobilePage.on('pageerror', () => { pageErrorCount += 1 })
    await installOwnerSurface(mobilePage, stub)
    await mobilePage.goto(new URL(`/#/instances/${sourceInstance.id}/backups`, baseURL).toString())
    await expect(mobilePage.getByRole('heading', { name: 'Backups' })).toBeVisible()
    await mobilePage.getByRole('button', { name: 'Restore preview' }).click()
    await expect(mobilePage.getByRole('heading', { name: /Affected paths/ })).toBeVisible()
    await expect(mobilePage.getByText('world/new-region.dat', { exact: true })).toBeVisible()
    await mobilePage.evaluate(() => {
      document.documentElement.style.scrollBehavior = 'auto'
      if (document.activeElement instanceof HTMLElement) document.activeElement.blur()
      window.scrollTo(0, 0)
    })
    await mobilePage.waitForFunction(() => window.scrollY === 0)
    mobileLayout = await mobilePage.evaluate(() => ({
      viewportWidth: window.innerWidth,
      documentWidth: document.documentElement.scrollWidth,
      devicePixelRatio: window.devicePixelRatio,
      coarsePointer: matchMedia('(pointer: coarse)').matches,
      touchCapable: 'ontouchstart' in window,
    }))
    expect(mobileLayout.viewportWidth).toBe(390)
    expect(mobileLayout.documentWidth).toBeLessThanOrEqual(mobileLayout.viewportWidth)
    expect(mobileLayout.devicePixelRatio).toBe(3)
    expect(mobileLayout.coarsePointer).toBe(true)
    expect(mobileLayout.touchCapable).toBe(true)
    await mobilePage.screenshot({ path: join(evidenceDirectory, 'selective-backup-mobile.png'), fullPage: true, scale: 'device' })
    await mobilePage.getByRole('button', { name: 'Restore this backup' }).click()
    const mobileConfirmation = mobilePage.getByRole('dialog')
    await mobileConfirmation.getByRole('textbox').fill(sourceInstance.name)
    await mobileConfirmation.getByRole('button', { name: 'Restore backup' }).click()
    await expect(mobilePage.getByRole('link', { name: `Follow job ${restoreJobID.slice(0, 8)}` })).toBeVisible()
    expect(restoreCount).toBe(2)
  } finally {
    await mobileContext.close()
  }

  expect(apiFailureCount).toBe(0)
  expect(pageErrorCount).toBe(0)
  await writeFile(join(evidenceDirectory, 'selective-backup-workflow.json'), `${JSON.stringify({
    workflow: 'selective-backup-profile-and-preview-bound-restore',
    instance: sourceInstance.name,
    actions: ['Saved a profile from the discovered world path.', 'Created a backup using the saved profile.', 'Reviewed exact restore effects.', 'Confirmed restore with its current preview hash.'],
    screenshots: ['selective-backup-desktop.png', 'selective-backup-mobile.png'],
    desktopViewport: desktopLayout,
    mobileViewport: mobileLayout,
    profileSaveCount,
    backupCount,
    restoreCount,
    apiFailureCount,
    pageErrorCount,
  }, null, 2)}\n`)
})
