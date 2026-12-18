import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import type { JobDetail } from '../src/api'
import { installOwnerSurface, sourceInstance, type APIStub } from './api-fixture'

const runtimeJobID = 'rrrrrrrrrrrrrrrrrrrrrrrrrrrrrrrr'
const runtimeJob: JobDetail = {
  job: {
    id: runtimeJobID,
    instance_id: sourceInstance.id,
    kind: 'runtime',
    state: 'recovering',
    progress: 90,
    step: 'Waiting for Minecraft startup verification',
    created_at: 1_794_624_000,
    cancellable: false,
    result: { health: 'startup verification pending' },
  },
  steps: [{ time: 1_794_624_000, progress: 90, message: 'Waiting for Minecraft startup verification' }],
}

test('owner sees an offline runtime migration awaiting startup verification', async ({ page, browser }) => {
  const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR
  const baseURL = process.env.NEC_E2E_BASE_URL
  if (!evidenceDirectory || !baseURL) throw new Error('The E2E evidence directory or base URL was not provided.')
  const stub: APIStub = (_request, pathname) => pathname === `/jobs/${runtimeJobID}` ? { body: runtimeJob } : undefined
  let pageErrorCount = 0
  page.on('pageerror', () => { pageErrorCount += 1 })
  await mkdir(evidenceDirectory, { recursive: true })
  await installOwnerSurface(page, stub)
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(new URL(`/#/jobs/${runtimeJobID}`, baseURL).toString())
  await expect(page.getByRole('heading', { name: 'Job details' })).toBeVisible()
  await expect(page.getByText('recovering', { exact: true })).toBeVisible()
  await expect(page.getByRole('status')).toHaveText('Waiting for Minecraft startup verification')
  await expect(page.getByRole('button', { name: 'Cancel job' })).toHaveCount(0)
  await page.screenshot({ path: join(evidenceDirectory, 'runtime-recovering-desktop.png'), fullPage: true })
  await page.reload()
  await expect(page.getByText('recovering', { exact: true })).toBeVisible()
  await expect(page.getByRole('status')).toHaveText('Waiting for Minecraft startup verification')

  const mobileContext = await browser.newContext({
    viewport: { width: 390, height: 844 },
    deviceScaleFactor: 3,
    isMobile: true,
    hasTouch: true,
    colorScheme: 'light',
  })
  try {
    const mobilePage = await mobileContext.newPage()
    mobilePage.on('pageerror', () => { pageErrorCount += 1 })
    await installOwnerSurface(mobilePage, stub)
    await mobilePage.goto(new URL(`/#/jobs/${runtimeJobID}`, baseURL).toString())
    await expect(mobilePage.getByRole('heading', { name: 'Job details' })).toBeVisible()
    await expect(mobilePage.getByText('recovering', { exact: true })).toBeVisible()
    const layout = await mobilePage.evaluate(() => ({
      viewportWidth: window.innerWidth,
      documentWidth: document.documentElement.scrollWidth,
      devicePixelRatio: window.devicePixelRatio,
      coarsePointer: matchMedia('(pointer: coarse)').matches,
    }))
    expect(layout.viewportWidth).toBe(390)
    expect(layout.documentWidth).toBeLessThanOrEqual(layout.viewportWidth)
    expect(layout.devicePixelRatio).toBe(3)
    expect(layout.coarsePointer).toBe(true)
    await mobilePage.screenshot({ path: join(evidenceDirectory, 'runtime-recovering-mobile.png'), fullPage: true, scale: 'device' })
    await writeFile(join(evidenceDirectory, 'runtime-recovering-layout.json'), JSON.stringify(layout, null, 2))
  } finally {
    await mobileContext.close()
  }
  expect(pageErrorCount).toBe(0)
})
