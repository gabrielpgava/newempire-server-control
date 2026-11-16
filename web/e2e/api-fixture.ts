import type { Page, Request } from '@playwright/test'
import type { Instance, Session } from '../src/api'

export const sourceInstance: Instance = {
  id: 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
  name: 'Source survival',
  root: '/srv/new-empire/instances/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
  java_path: '/usr/bin/java',
  jar: 'fabric-server-launch.jar',
  minecraft_version: '1.20.1',
  loader_version: '0.14.0',
  memory_mb: 2048,
  port: 25565,
  rcon_port: 25575,
  eula: true,
  adopted: false,
  created_at: '2026-11-13T00:00:00Z',
}

export const ownerSession: Session = {
  user: { id: 'owner-id', username: 'owner', role: 'owner' },
  csrf_token: 'test-csrf',
}

export type APIStubResponse = {
  readonly status?: number
  readonly body: unknown
}

export type APIStub = (request: Request, path: string) => APIStubResponse | undefined | Promise<APIStubResponse | undefined>

export async function layoutProbe(page: Page) {
  return page.evaluate(() => {
    const verticalScrollOwners = [...document.querySelectorAll<HTMLElement>('*')]
      .filter(element => /auto|scroll/.test(getComputedStyle(element).overflowY) && element.scrollHeight > element.clientHeight)
      .map(element => element.id ? `#${element.id}` : element.tagName.toLowerCase() + (element.getAttribute('class') ? `.${element.getAttribute('class')?.trim().split(/\s+/).join('.')}` : ''))
    if (document.scrollingElement && document.scrollingElement.scrollHeight > innerHeight) verticalScrollOwners.push('document')
    const horizontalRegions = [...document.querySelectorAll<HTMLElement>('[role="region"]')]
      .filter(element => element.scrollWidth > element.clientWidth)
      .map(element => element.getAttribute('aria-label') ?? element.tagName.toLowerCase())
    const touchTargets = [...document.querySelectorAll<HTMLElement>('a[href], button, input:not([type="checkbox"]):not([type="radio"]), select, textarea, summary, label')]
      .filter(element => {
        if (element.tagName === 'LABEL' && !element.querySelector('input[type="checkbox"], input[type="radio"]')) return false
        const rect = element.getBoundingClientRect()
        return getComputedStyle(element).visibility !== 'hidden' && rect.width > 0 && rect.height > 0
      })
      .map(element => {
        const rect = element.getBoundingClientRect()
        return { label: element.getAttribute('aria-label') ?? element.textContent?.replace(/\s+/g, ' ').trim() ?? element.tagName.toLowerCase(), width: Math.round(rect.width), height: Math.round(rect.height) }
      })
    const section = document.querySelector<HTMLElement>('.section')
    const heading = section?.querySelector<HTMLElement>('.section-heading')
    const field = document.querySelector<HTMLElement>('.field')
    const sectionPaddingTop = section ? parseFloat(getComputedStyle(section).paddingTop) : 0
    const sectionMarginTop = section ? parseFloat(getComputedStyle(section).marginTop) : 0
    const headingMarginBottom = heading ? parseFloat(getComputedStyle(heading).marginBottom) : 0
    const fieldMarginBottom = field ? parseFloat(getComputedStyle(field).marginBottom) : headingMarginBottom
    return {
      viewport: { width: innerWidth, height: innerHeight, deviceScaleFactor: devicePixelRatio },
      documentWidth: document.documentElement.scrollWidth,
      verticalScrollOwners,
      horizontalRegions,
      touchTargets,
      spacing: heading ? {
        sectionPaddingTop,
        headingMarginBottom,
        groupGap: sectionMarginTop,
        headingRatio: sectionPaddingTop / headingMarginBottom,
        fieldMarginBottom,
        groupRatio: sectionMarginTop / fieldMarginBottom,
      } : null,
    }
  })
}

export async function installOwnerSurface(page: Page, stub?: APIStub) {
  await page.addInitScript(() => {
    Object.defineProperty(window, 'EventSource', { configurable: true, value: undefined })
  })
  await page.route('**/api/v1/**', async route => {
    const pathname = new URL(route.request().url()).pathname.replace('/api/v1', '')
    let response = await stub?.(route.request(), pathname)
    if (response) {
      // The workflow stub can override any baseline route for this test.
    } else if (pathname === '/setup') response = { body: { required: false } }
    else if (pathname === '/auth/session') response = { body: ownerSession }
    else if (pathname === '/instances') response = { body: [sourceInstance] }
    else if (pathname === `/instances/${sourceInstance.id}/status`) response = { body: { state: 'offline', ready: false, uptime_seconds: 0, memory_bytes: 0, cpu_seconds: 0, players: [] } }
    else if (pathname === `/instances/${sourceInstance.id}/worlds`) response = { body: { active: 'world', recovery_paths: ['server.properties', 'mods', 'config'], worlds: [{ name: 'world', path: 'world', active: true, dimensions: ['minecraft:overworld'], recovery_paths: ['world/region', 'world/playerdata'] }] } }
    else if (pathname === `/instances/${sourceInstance.id}/backups`) response = { body: [] }
    else if (pathname === `/instances/${sourceInstance.id}/backups/profiles`) response = { body: [] }
    else if (pathname === `/instances/${sourceInstance.id}/backups/save-recovery`) response = { body: { pending: false } }
    else if (pathname === '/jobs') response = { body: [] }
    await route.fulfill({
      status: response?.status ?? (response ? 200 : 404),
      contentType: 'application/json',
      body: JSON.stringify(response?.body ?? { error: 'Unexpected API request in browser fixture.' }),
    })
  })
}
