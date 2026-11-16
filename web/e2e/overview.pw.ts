import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import type { Instance, Session } from '../src/api'
import { installOwnerSurface, layoutProbe, ownerSession, sourceInstance } from './api-fixture'

const secondInstance: Instance = {
  ...sourceInstance,
  id: 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb',
  name: 'Creative survival',
  root: '/srv/new-empire/instances/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb',
  port: 25566,
  rcon_port: 25576,
}

test('owner sees instance state, recent work, backups, notifications, and updates in the overview', async ({ page }) => {
  const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR
  if (!evidenceDirectory) throw new Error('The E2E evidence directory was not provided.')
  await installOwnerSurface(page, (_request, path) => {
    if (path === '/instances') return { body: [sourceInstance, secondInstance] }
    if (path === `/instances/${sourceInstance.id}/status`) return { body: { state: 'ready', ready: true, pid: 101, uptime_seconds: 3600, uptime_available: true, memory_bytes: 1024, memory_available: true, cpu_seconds: 12, cpu_available: true, players: ['Alex'], disk_free_bytes: 8192 } }
    if (path === `/instances/${secondInstance.id}/status`) return { body: { state: 'offline', ready: false, uptime_seconds: 0, uptime_available: false, memory_bytes: 0, memory_available: false, cpu_seconds: 0, cpu_available: false, players: [] } }
    if (path === `/instances/${sourceInstance.id}/backups`) return { body: [{ id: 'cccccccccccccccccccccccccccccccc', instance_id: sourceInstance.id, created_at: 1_800_000_000, size: 1024, sha256: 'verified-hash', note: 'Before maintenance', verified: true, local: true }] }
    if (path === `/instances/${secondInstance.id}/backups`) return { body: [] }
    if (path === '/jobs') return { body: [{ id: 'dddddddddddddddddddddddddddddddd', instance_id: sourceInstance.id, kind: 'start', state: 'running', progress: 40, step: 'Waiting for Minecraft startup verification', created_at: 1_800_000_001 }] }
    if (path === '/notifications') return { body: [{ id: 'eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee', kind: 'server_crashed', instance_id: secondInstance.id, summary: 'The Minecraft server exited unexpectedly.', occurred_at: '2027-01-15T00:00:00Z', delivery_state: 'failed' }] }
    if (path === '/updates') return { body: { current_version: '1.0.0', repository: 'example/new-empire', available: { version: '1.1.0', notes: 'Verified release', size: 1024, prerelease: false }, state: 'available', history: [], policy: { mode: 'disabled', channel: 'stable', interval_hours: 24, window_start: '02:00', window_end: '04:00', timezone: 'UTC' } } }
    return undefined
  })

  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Overview' })).toBeVisible()
  await expect(page).toHaveTitle('Overview · New Empire')
  const instances = page.getByRole('region', { name: 'Active instances' })
  await expect(instances.getByText(sourceInstance.name)).toBeVisible()
  await expect(instances.getByText(secondInstance.name)).toBeVisible()
  await expect(instances.getByText('ready', { exact: true })).toHaveCount(2)
  await expect(instances.getByText('offline', { exact: true })).toHaveCount(1)
  await expect(page.getByText('Waiting for Minecraft startup verification')).toBeVisible()
  await expect(page.getByText('Before maintenance')).toBeVisible()
  await expect(page.getByText('The Minecraft server exited unexpectedly.')).toBeVisible()
  await expect(page.getByText('1.1.0')).toBeVisible()
  await mkdir(evidenceDirectory, { recursive: true })
  const desktopLayout = await layoutProbe(page)
  await page.screenshot({ path: join(evidenceDirectory, 'overview-owner-desktop.png'), fullPage: true })

  await page.setViewportSize({ width: 1920, height: 1080 })
  const wideLayout = await page.evaluate(() => ({ viewportWidth: innerWidth, documentWidth: document.documentElement.scrollWidth }))
  expect(wideLayout.documentWidth).toBeLessThanOrEqual(wideLayout.viewportWidth)
  const wideScrollLayout = await layoutProbe(page)
  await page.screenshot({ path: join(evidenceDirectory, 'overview-owner-wide.png'), fullPage: true })

  await page.setViewportSize({ width: 390, height: 844 })
  const layout = await page.evaluate(() => ({ viewportWidth: innerWidth, documentWidth: document.documentElement.scrollWidth }))
  expect(layout.documentWidth).toBeLessThanOrEqual(layout.viewportWidth)
  const mobileLayout = await layoutProbe(page)
  const smallTargets = mobileLayout.touchTargets.filter(target => target.width < 44 || target.height < 44)
  expect(smallTargets, `Mobile touch targets below 44px: ${JSON.stringify(smallTargets)}`).toEqual([])
  await page.screenshot({ path: join(evidenceDirectory, 'overview-owner-mobile.png'), fullPage: true })
  const horizontalRegions = ['Active instances', 'Recent jobs', 'Recent notifications'].map(name => page.getByRole('region', { name }))
  for (const region of horizontalRegions) await region.evaluate(element => { element.scrollLeft = element.scrollWidth })
  await expect(horizontalRegions[0].locator('tbody tr').nth(1).locator('td').nth(1).getByText('not confirmed')).toBeVisible()
  await expect(horizontalRegions[1].locator('tbody td.job-id a')).toHaveCSS('white-space', 'nowrap')
  await page.screenshot({ path: join(evidenceDirectory, 'overview-owner-mobile-tables-end.png'), fullPage: true })
  await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight))
  const mobileEndLayout = await layoutProbe(page)
  await page.screenshot({ path: join(evidenceDirectory, 'overview-owner-mobile-end.png') })
  for (const layout of [desktopLayout, wideScrollLayout, mobileLayout, mobileEndLayout]) {
    expect(layout.spacing?.headingRatio).toBeGreaterThanOrEqual(1.5)
    expect(layout.spacing?.groupRatio).toBeGreaterThanOrEqual(2)
  }
  await writeFile(join(evidenceDirectory, 'overview-layout.json'), `${JSON.stringify({ desktopLayout, wideLayout: wideScrollLayout, mobileLayout, mobileEndLayout }, null, 2)}\n`)

  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.evaluate(() => window.scrollTo(0, 0))
  await page.locator('button.open-menu').click()
  const menu = page.locator('.sidebar.open nav[aria-label="Instance pages"]')
  await expect(menu).toHaveCSS('animation-name', 'menu-fade')
  await expect(menu).toHaveCSS('animation-duration', '0.15s')
  const spinner = await page.evaluate(() => {
    const element = document.createElement('span')
    element.className = 'spin'
    document.body.append(element)
    const animationName = getComputedStyle(element).animationName
    const properties = element.getAnimations().flatMap(animation => animation.effect instanceof KeyframeEffect ? animation.effect.getKeyframes().flatMap(frame => Object.keys(frame)) : [])
    element.remove()
    return { animationName, properties }
  })
  expect(spinner.animationName).toBe('spin-fade')
  expect(spinner.properties).toContain('opacity')
  expect(spinner.properties).not.toContain('transform')
  await page.keyboard.press('Escape')
  await expect(page.locator('.sidebar.open')).toBeHidden()
})

test('viewer sees only assigned instances and no administrative overview controls', async ({ page }) => {
  const viewerSession: Session = {
    ...ownerSession,
    user: { ...ownerSession.user, id: 'viewer-id', role: 'viewer', instance_ids: [sourceInstance.id] },
  }
  await page.setViewportSize({ width: 390, height: 844 })
  await installOwnerSurface(page, (_request, path) => {
    if (path === '/auth/session') return { body: viewerSession }
    if (path === '/instances') return { body: [sourceInstance] }
    if (path === `/instances/${sourceInstance.id}/status`) return { body: { state: 'offline', ready: false, uptime_seconds: 0, uptime_available: false, memory_bytes: 0, memory_available: false, cpu_seconds: 0, cpu_available: false, players: [] } }
    if (path === `/instances/${sourceInstance.id}/backups`) return { body: [] }
    if (path === '/jobs') return { body: [] }
    if (path === '/notifications') return { body: [] }
    return undefined
  })
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Overview' })).toBeVisible()
  await expect(page).toHaveTitle('Overview · New Empire')
  await expect(page.getByRole('region', { name: 'Active instances' }).getByRole('link', { name: sourceInstance.name })).toBeVisible()
  await expect(page.getByRole('link', { name: 'Add an instance' })).toHaveCount(0)
  await expect(page.getByRole('heading', { name: 'Available updates' })).toHaveCount(0)
  const layout = await layoutProbe(page)
  expect(layout.documentWidth).toBeLessThanOrEqual(layout.viewport.width)
  const smallTargets = layout.touchTargets.filter(target => target.width < 44 || target.height < 44)
  expect(smallTargets, `Mobile touch targets below 44px: ${JSON.stringify(smallTargets)}`).toEqual([])
})
