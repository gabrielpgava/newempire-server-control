import { mkdir } from 'node:fs/promises'
import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import { installOwnerSurface, layoutProbe, ownerSession, sourceInstance } from './api-fixture'

const filesPath = `/instances/${sourceInstance.id}/files`
const previewPath = `/instances/${sourceInstance.id}/file`
const entries = [
  { name: 'config', path: 'config', is_dir: true, size: 0 },
  { name: 'notes.txt', path: 'notes.txt', is_dir: false, size: 14 },
]

test('owner previews files and confirms only a bounded text edit', async ({ page }) => {
  const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR
  if (!evidenceDirectory) throw new Error('The E2E evidence directory was not provided.')
  const mutations: { payload: unknown; csrf: string | null }[] = []
  await installOwnerSurface(page, async (request, path) => {
    if (path === filesPath && request.method() === 'GET') return { body: entries }
    if (path === previewPath && request.method() === 'GET') return { body: { path: 'notes.txt', content: 'original note', etag: 'etag-v1' } }
    if (path === filesPath && request.method() === 'POST') {
      mutations.push({ payload: request.postDataJSON(), csrf: await request.headerValue('x-csrf-token') })
      return { body: { id: 'job-file-edit-01', instance_id: sourceInstance.id, kind: 'files', state: 'queued', step: 'Awaiting the file transaction', created_at: 1 } }
    }
  })
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(`/#/instances/${sourceInstance.id}/files`)
  await expect(page.getByRole('heading', { name: 'Files' })).toBeVisible()
  const fileTable = page.getByRole('region', { name: 'Instance files' })
  await expect(fileTable.getByRole('button', { name: 'notes.txt', exact: true })).toBeVisible()

  await page.getByText('Create a folder').click()
  await page.getByLabel('Relative folder name').fill('..')
  await page.getByRole('button', { name: 'Create folder' }).click()
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(page.getByRole('alert')).toContainText('Enter a safe folder name other than . or ..')
  expect(mutations).toHaveLength(0)
  await page.locator('.inline-task summary').click()

  await page.getByRole('button', { name: 'notes.txt', exact: true }).click()
  const editor = page.getByRole('textbox', { name: 'File content' })
  await expect(editor).toHaveValue('original note')
  await editor.fill('updated note')
  await page.getByRole('button', { name: 'Queue text edit' }).click()
  const confirmation = page.getByRole('dialog', { name: 'Queue this text edit?' })
  await expect(confirmation).toBeVisible()
  await confirmation.locator('.dialog-actions').getByRole('button', { name: 'Cancel', exact: true }).click()
  expect(mutations).toHaveLength(0)
  await expect(editor).toHaveValue('updated note')

  await page.getByRole('button', { name: 'Queue text edit' }).click()
  await page.getByRole('button', { name: 'Apply change' }).click()
  await expect(page.getByText('Job queued')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Follow job job-file' })).toBeVisible()
  expect(mutations).toEqual([{ payload: { operation: 'write', path: 'notes.txt', content: 'updated note', etag: 'etag-v1', confirm: true }, csrf: 'test-csrf' }])

  await mkdir(evidenceDirectory, { recursive: true })
  const desktopLayout = await layoutProbe(page)
  expect(desktopLayout.documentWidth).toBeLessThanOrEqual(desktopLayout.viewport.width)
  await page.screenshot({ path: join(evidenceDirectory, 'files-owner-desktop.png'), fullPage: true })
  await page.setViewportSize({ width: 390, height: 844 })
  await page.evaluate(() => {
    if (document.activeElement instanceof HTMLElement) document.activeElement.blur()
    window.scrollTo(0, 0)
  })
  const mobileLayout = await layoutProbe(page)
  expect(mobileLayout.documentWidth).toBeLessThanOrEqual(mobileLayout.viewport.width)
  const smallTargets = mobileLayout.touchTargets.filter(target => target.width < 44 || target.height < 44)
  expect(smallTargets, `Mobile touch targets below 44px: ${JSON.stringify(smallTargets)}`).toEqual([])
  await page.screenshot({ path: join(evidenceDirectory, 'files-owner-mobile.png'), fullPage: true })
  expect(mobileLayout.horizontalRegions).toContain('Instance files')
  const modifiedCell = fileTable.locator('tbody tr').filter({ hasText: 'notes.txt' }).locator('td').nth(2)
  await fileTable.evaluate(region => { region.scrollLeft = region.scrollWidth })
  await expect(modifiedCell).toBeInViewport()
  await expect(modifiedCell).toContainText('Not reported')
  await page.screenshot({ path: join(evidenceDirectory, 'files-owner-mobile-table-end.png'), fullPage: true })
  await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))
  const mobileEndLayout = await layoutProbe(page)
  await page.screenshot({ path: join(evidenceDirectory, 'files-owner-mobile-end.png') })
  await expect(fileTable.locator('tbody tr').first().locator('button.file-name')).toBeVisible()
  expect(mobileEndLayout.documentWidth).toBeLessThanOrEqual(mobileEndLayout.viewport.width)
})

test('viewer receives no file listing, preview, export, or mutation controls', async ({ page }) => {
  const fileRequests: string[] = []
  await installOwnerSurface(page, async (request, path) => {
    if (path === '/auth/session') return { body: { ...ownerSession, user: { ...ownerSession.user, role: 'viewer' } } }
    if (path === filesPath || path === previewPath) fileRequests.push(`${request.method()} ${path}`)
  })
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(`/#/instances/${sourceInstance.id}/files`)
  await expect(page.getByText('An administrator role is required to change these settings.')).toBeVisible()
  await expect(page.getByText('Administrator access is required to browse instance files.')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Export folder' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Refresh' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Create folder' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Manage notes.txt' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'notes.txt', exact: true })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Queue text edit' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Move', exact: true })).toHaveCount(0)
  expect(fileRequests).toEqual([])
})
