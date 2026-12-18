import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import type { Schedule, Session } from '../src/api'
import { installOwnerSurface, layoutProbe, ownerSession, sourceInstance } from './api-fixture'

test('owner follows a saved schedule after the browser reconnects', async ({ page }) => {
  const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR
  if (!evidenceDirectory) throw new Error('The E2E evidence directory was not provided.')
  let savedSchedule: Schedule | undefined
  await installOwnerSurface(page, (request, path) => {
    if (path !== '/schedules') return undefined
    if (request.method() === 'POST') {
      const body: unknown = request.postDataJSON()
      if (
        typeof body !== 'object' || body === null ||
        !('instance_id' in body) || typeof body.instance_id !== 'string' ||
        !('kind' in body) || typeof body.kind !== 'string' ||
        !('hour' in body) || typeof body.hour !== 'number' ||
        !('minute' in body) || typeof body.minute !== 'number' ||
        !('weekdays' in body) || !Array.isArray(body.weekdays) ||
        !body.weekdays.every((day): day is number => typeof day === 'number') ||
        !('timezone' in body) || typeof body.timezone !== 'string' ||
        !('enabled' in body) || typeof body.enabled !== 'boolean'
      ) return { status: 400, body: { error: 'Invalid schedule request in browser fixture.' } }
      savedSchedule = {
        id: 'ffffffffffffffffffffffffffffffff',
        instance_id: body.instance_id,
        kind: body.kind,
        hour: body.hour,
        minute: body.minute,
        weekdays: body.weekdays,
        timezone: body.timezone,
        enabled: body.enabled,
        next_run: 1_800_000_000,
        last_job_id: 'dddddddddddddddddddddddddddddddd',
      }
    }
    return { body: savedSchedule ? [savedSchedule] : [] }
  })
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(`/#/instances/${sourceInstance.id}/automation`)
  await expect(page.getByRole('heading', { name: 'Automation' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'No schedules for this instance' })).toBeVisible()
  await page.getByLabel('Local time').fill('03:15')
  await page.getByLabel('IANA timezone').fill('UTC')
  for (const day of ['Sun', 'Tue', 'Thu', 'Sat']) await page.getByLabel(day).uncheck()
  await page.getByRole('button', { name: 'Create schedule' }).click()
  await expect(page.getByText('The schedule change was saved.')).toBeVisible()
  const scheduleTable = page.getByRole('region', { name: 'Instance schedules' })
  await expect(scheduleTable.getByText('03:15')).toBeVisible()
  await expect(scheduleTable.getByText('Mon, Wed, Fri')).toBeVisible()
  await mkdir(evidenceDirectory, { recursive: true })
  const desktopLayout = await layoutProbe(page)
  await page.screenshot({ path: join(evidenceDirectory, 'automation-schedule-desktop.png'), fullPage: true })
  await page.setViewportSize({ width: 1920, height: 1080 })
  const wideLayout = await layoutProbe(page)
  expect(wideLayout.documentWidth).toBeLessThanOrEqual(wideLayout.viewport.width)
  await page.screenshot({ path: join(evidenceDirectory, 'automation-schedule-wide.png'), fullPage: true })

  await page.reload()
  await expect(page.getByRole('heading', { name: 'Automation' })).toBeVisible()
  await expect(page.getByRole('region', { name: 'Instance schedules' }).getByText('03:15')).toBeVisible()
  await page.setViewportSize({ width: 390, height: 844 })
  const mobileLayout = await layoutProbe(page)
  expect(mobileLayout.documentWidth).toBeLessThanOrEqual(mobileLayout.viewport.width)
  const smallTargets = mobileLayout.touchTargets.filter(target => target.width < 44 || target.height < 44)
  expect(smallTargets, `Mobile touch targets below 44px: ${JSON.stringify(smallTargets)}`).toEqual([])
  const mobileScheduleTable = page.getByRole('region', { name: 'Instance schedules' })
  const scroll = await mobileScheduleTable.evaluate(region => ({ scrollWidth: region.scrollWidth, clientWidth: region.clientWidth }))
  expect(scroll.scrollWidth).toBeGreaterThan(scroll.clientWidth)
  const scheduleCells = mobileScheduleTable.locator('tbody tr').first().locator('td')
  for (const index of [0, 1, 2, 4, 5]) await expect(scheduleCells.nth(index)).toHaveCSS('white-space', 'nowrap')
  await expect(scheduleCells.nth(5).locator('a')).toHaveCSS('white-space', 'nowrap')
  await page.screenshot({ path: join(evidenceDirectory, 'automation-schedule-mobile.png'), fullPage: true })
  await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))
  await mobileScheduleTable.evaluate(region => { region.scrollLeft = region.scrollWidth })
  await expect(mobileScheduleTable.getByRole('button', { name: 'Delete' })).toBeVisible()
  const mobileEndLayout = await layoutProbe(page)
  await page.evaluate(() => { if (document.activeElement instanceof HTMLElement) document.activeElement.blur() })
  await page.screenshot({ path: join(evidenceDirectory, 'automation-schedule-mobile-end.png'), fullPage: true })
  for (const layout of [desktopLayout, wideLayout, mobileLayout, mobileEndLayout]) {
    expect(layout.spacing?.headingRatio).toBeGreaterThanOrEqual(1.5)
    expect(layout.spacing?.groupRatio).toBeGreaterThanOrEqual(2)
  }
  await writeFile(join(evidenceDirectory, 'automation-layout.json'), `${JSON.stringify({ desktopLayout, wideLayout, mobileLayout, mobileEndLayout }, null, 2)}\n`)
})

test('viewer can inspect a schedule without create or delete controls', async ({ page }) => {
  const viewerSession: Session = {
    ...ownerSession,
    user: { ...ownerSession.user, id: 'viewer-id', role: 'viewer', instance_ids: [sourceInstance.id] },
  }
  const savedSchedule: Schedule = {
    id: 'ffffffffffffffffffffffffffffffff',
    instance_id: sourceInstance.id,
    kind: 'backup',
    hour: 3,
    minute: 15,
    weekdays: [1, 3, 5],
    timezone: 'UTC',
    enabled: true,
    next_run: 1_800_000_000,
  }
  await installOwnerSurface(page, (_request, path) => {
    if (path === '/auth/session') return { body: viewerSession }
    if (path === '/schedules') return { body: [savedSchedule] }
    return undefined
  })
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(`/#/instances/${sourceInstance.id}/automation`)
  await expect(page.getByRole('heading', { name: 'Automation' })).toBeVisible()
  await expect(page.getByText('An administrator role is required to change these settings.')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Create schedule' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Delete' })).toHaveCount(0)
  const layout = await layoutProbe(page)
  expect(layout.documentWidth).toBeLessThanOrEqual(layout.viewport.width)
  const smallTargets = layout.touchTargets.filter(target => target.width < 44 || target.height < 44)
  expect(smallTargets, `Mobile touch targets below 44px: ${JSON.stringify(smallTargets)}`).toEqual([])
})
