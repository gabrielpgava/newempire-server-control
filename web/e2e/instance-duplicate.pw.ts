import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import type { DuplicateInstancePreview, Instance, JobDetail } from '../src/api'
import { installOwnerSurface, sourceInstance } from './api-fixture'

const targetInstance: Instance = {
  ...sourceInstance,
  id: 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb',
  name: 'Copied survival',
  root: '/srv/new-empire/instances/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb',
  port: 25665,
  rcon_port: 25675,
  created_at: '2026-11-13T00:01:00Z',
}

const targetID = targetInstance.id
const jobID = 'cccccccccccccccccccccccccccccccc'
const preview: DuplicateInstancePreview = {
  source_id: sourceInstance.id,
  source_name: sourceInstance.name,
  target_id: targetID,
  service_account: `nec-mc-${targetID.slice(0, 24)}`,
  preview_hash: 'reviewed-copy-plan',
  file_count: 7,
  total_bytes: 4096,
  top_level_paths: ['mods', 'server.properties', 'world'],
  generated_paths: ['eula.txt'],
  included_worlds: ['world'],
  excluded_worlds: [],
}
const completedJob: JobDetail = {
  job: {
    id: jobID,
    instance_id: sourceInstance.id,
    kind: 'instance_duplicate',
    state: 'succeeded',
    created_at: 1_794_538_860,
    result: { instance: targetInstance },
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

test('owner reviews and confirms an independent instance duplicate', async ({ page }) => {
  const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR
  if (!evidenceDirectory) throw new Error('The E2E evidence directory was not provided.')

  let previewCount = 0
  let applyCount = 0
  let apiFailureCount = 0
  let pageErrorCount = 0
  page.on('pageerror', () => { pageErrorCount += 1 })
  await installOwnerSurface(page, (request, pathname) => {
    if (request.method() === 'POST' && pathname === `/instances/${sourceInstance.id}/duplicate/preview`) {
      const body = parseRecord(request.postData())
      if (!body || body.name !== 'Copied survival' || body.memory_mb !== 2048 || body.port !== 25665 || body.rcon_port !== 25675 || body.include_worlds !== true || body.eula !== true) {
        apiFailureCount += 1
        return { status: 400, body: { error: 'The reviewed duplicate request did not match the selected content.' } }
      }
      previewCount += 1
      return { body: preview }
    }
    if (request.method() === 'POST' && pathname === `/instances/${sourceInstance.id}/duplicate`) {
      const body = parseRecord(request.postData())
      if (!body || body.target_id !== targetID || body.preview_hash !== preview.preview_hash || body.confirm !== true || body.include_worlds !== true) {
        apiFailureCount += 1
        return { status: 400, body: { error: 'The duplicate confirmation did not match the reviewed plan.' } }
      }
      applyCount += 1
      return { status: 202, body: { id: jobID, instance_id: sourceInstance.id, kind: 'instance_duplicate', state: 'queued', created_at: 1_794_538_860 } }
    }
    if (request.method() === 'GET' && pathname === `/jobs/${jobID}`) return { body: completedJob }
    return undefined
  })

  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(`/#/instances/${sourceInstance.id}/dashboard`)
  await page.getByRole('link', { name: 'Duplicate instance' }).click()
  await expect(page.getByRole('heading', { name: 'Duplicate instance' })).toBeVisible()
  await expect(page.getByText('offline', { exact: true })).toBeVisible()
  await expect(page.getByText(new RegExp(`independent copy of ${sourceInstance.name}`))).toBeVisible()
  await page.getByLabel('Instance name').fill('Copied survival')
  await page.getByLabel('Game port').fill('25665')
  await page.getByLabel('Local RCON port').fill('25675')
  await page.getByRole('checkbox', { name: /Include world and player data/ }).check()
  await page.getByRole('checkbox', { name: /Minecraft EULA/ }).check()
  await page.getByRole('button', { name: 'Review duplicate content' }).click()
  await expect(page.getByRole('heading', { name: 'Review duplicate content' })).toBeVisible()
  await expect(page.getByText('world', { exact: true }).first()).toBeVisible()
  await expect(page.getByText('7 files · 4 KiB. A new instance ID, RCON credential, and service account will be used.')).toBeVisible()
  expect(previewCount).toBe(1)
  expect(applyCount).toBe(0)
  await mkdir(evidenceDirectory, { recursive: true })
  await page.screenshot({ path: join(evidenceDirectory, 'duplicate-review-desktop.png'), fullPage: true })

  await page.setViewportSize({ width: 390, height: 844 })
  const mobileLayout = await page.evaluate(() => ({
    viewportWidth: window.innerWidth,
    documentWidth: document.documentElement.scrollWidth,
  }))
  expect(mobileLayout.documentWidth).toBeLessThanOrEqual(mobileLayout.viewportWidth)
  await page.screenshot({ path: join(evidenceDirectory, 'duplicate-review-mobile.png'), fullPage: true })

  await page.getByRole('button', { name: 'Create duplicate' }).click()
  const confirmation = page.getByRole('dialog')
  await expect(confirmation.getByRole('heading', { name: 'Create Copied survival?' })).toBeVisible()
  expect(applyCount).toBe(0)
  await confirmation.getByRole('button', { name: 'Create duplicate' }).click()
  await expect(page.getByRole('link', { name: 'Open duplicate Copied survival' })).toBeVisible()
  expect(applyCount).toBe(1)
  expect(apiFailureCount).toBe(0)
  expect(pageErrorCount).toBe(0)

  await writeFile(join(evidenceDirectory, 'duplicate-workflow.json'), `${JSON.stringify({
    workflow: 'review-and-create-instance-duplicate',
    source: sourceInstance.name,
    duplicate: targetInstance.name,
    actions: ['Opened the source dashboard.', 'Reviewed selected ports and world data.', 'Confirmed creation after reviewing the preview.', 'Followed the completed job to the new instance.'],
    screenshots: ['duplicate-review-desktop.png', 'duplicate-review-mobile.png'],
    desktopViewport: { width: 1440, height: 900 },
    mobileViewport: mobileLayout,
    previewCount,
    applyCount,
    apiFailureCount,
    pageErrorCount,
  }, null, 2)}\n`)
})
