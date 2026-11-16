import { expect, test } from '@playwright/test'
import type { UpdatePolicy, UpdateState } from '../src/api'
import { installOwnerSurface, type APIStub } from './api-fixture'

const currentPolicy: UpdatePolicy = {
  mode: 'disabled',
  channel: 'stable',
  interval_hours: 24,
  window_start: '02:00',
  window_end: '04:00',
  timezone: 'UTC',
}

const updateState: UpdateState = {
  current_version: '1.0.0',
  repository: 'example/new-empire',
  available: null,
  state: 'idle',
  history: [],
  policy: currentPolicy,
}

test('owner confirms automatic panel updates and saves the explicit maintenance policy', async ({ page }) => {
  const changes: { body: unknown; csrf: string | null }[] = []
  const stub: APIStub = async (request, path) => {
    if (path === '/updates' && request.method() === 'GET') return { body: updateState }
    if (path === '/updates/policy' && request.method() === 'PUT') {
      const body: unknown = request.postDataJSON()
      changes.push({ body, csrf: await request.headerValue('x-csrf-token') })
      return { body: { ...currentPolicy, ...(body as Partial<UpdatePolicy>) } }
    }
    return undefined
  }
  await installOwnerSurface(page, stub)
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto('/#/updates')
  await expect(page.getByRole('heading', { name: 'Application updates' })).toBeVisible()
  await page.getByLabel('Mode').selectOption('automatic')
  await page.getByLabel('Check interval (hours)').fill('48')
  await page.getByLabel('Window starts').fill('03:00')
  await page.getByLabel('Window ends').fill('05:00')
  await page.getByLabel('IANA timezone').fill('UTC')
  await page.getByRole('button', { name: 'Save panel update policy' }).click()

  const confirmation = page.getByRole('dialog', { name: 'Enable automatic panel updates?' })
  await expect(confirmation).toBeVisible()
  expect(changes).toHaveLength(0)
  await confirmation.locator('.dialog-actions').getByRole('button', { name: 'Cancel', exact: true }).click()
  expect(changes).toHaveLength(0)

  await page.getByRole('button', { name: 'Save panel update policy' }).click()
  await confirmation.locator('.dialog-actions').getByRole('button', { name: 'Save update policy' }).click()
  await expect(page.getByText('Panel update policy saved.')).toBeVisible()
  expect(changes).toEqual([{
    body: { mode: 'automatic', channel: 'stable', interval_hours: 48, window_start: '03:00', window_end: '05:00', timezone: 'UTC' },
    csrf: 'test-csrf',
  }])
})
