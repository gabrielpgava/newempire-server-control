import { mkdir, readFile, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import { layoutProbe } from '../../e2e/api-fixture'

test('owner completes setup and authenticates into the safe empty-instance state', async ({ page }) => {
  const dataDirectory = process.env.NEC_E2E_DATA_DIR
  const evidenceDirectory = process.env.NEC_E2E_EVIDENCE_DIR
  const username = process.env.NEC_E2E_USERNAME
  const password = process.env.NEC_E2E_PASSWORD
  if (!dataDirectory || !evidenceDirectory || !username || !password) {
    throw new Error('The local E2E runner did not provide its disposable test inputs.')
  }

  const consoleErrors: string[] = []
  let pageErrorCount = 0
  const apiFailures: string[] = []
  const documentTitles: string[] = []
  page.on('console', message => {
    if (message.type() === 'error') consoleErrors.push(message.text())
  })
  page.on('pageerror', () => { pageErrorCount += 1 })
  page.on('response', response => {
    const url = new URL(response.url())
    if (!response.ok() && url.pathname.startsWith('/api/v1/')) {
      apiFailures.push(`${response.request().method()} ${url.pathname} ${response.status()}`)
    }
  })
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto('/')

  await expect(page).toHaveTitle('Set up your control panel · New Empire')
  documentTitles.push(await page.title())
  await expect(page.getByRole('heading', { name: 'Set up your control panel' })).toBeVisible()
  await page.setViewportSize({ width: 390, height: 844 })
  const setupMobileLayout = await layoutProbe(page)
  expect(setupMobileLayout.documentWidth).toBeLessThanOrEqual(setupMobileLayout.viewport.width)
  const smallSetupTargets = setupMobileLayout.touchTargets.filter(target => target.width < 44 || target.height < 44)
  expect(smallSetupTargets, `Mobile setup targets below 44px: ${JSON.stringify(smallSetupTargets)}`).toEqual([])
  await mkdir(evidenceDirectory, { recursive: true })
  await page.screenshot({ path: join(evidenceDirectory, 'playwright-setup-mobile.png'), fullPage: true })
  await page.setViewportSize({ width: 1440, height: 900 })
  const setupToken = (await readFile(join(dataDirectory, 'setup-token'), 'utf8')).trim()
  await page.getByLabel('Setup token').fill(setupToken)
  await page.getByLabel('Username').fill(username)
  await page.getByLabel('Password', { exact: true }).fill(password)
  await page.getByLabel('Confirm password').fill(password)
  await page.getByRole('button', { name: 'Create owner account' }).click()

  await expect(page).toHaveTitle('Add an instance · New Empire')
  documentTitles.push(await page.title())
  await expect(page.getByRole('heading', { name: 'Add an instance' })).toBeVisible()
  await expect(page.getByRole('alert')).toContainText('no Java executables configured; configure an explicit executable allowlist')
  await expect(page.getByRole('button', { name: 'Create Fabric server' })).toBeDisabled()
  await mkdir(evidenceDirectory, { recursive: true })
  await page.screenshot({ path: join(evidenceDirectory, 'playwright-admin-desktop.png'), fullPage: true })

  await page.getByRole('button', { name: 'Sign out' }).click()
  await expect(page.getByRole('heading', { name: 'Welcome back' })).toBeVisible()
  await page.getByLabel('Username').fill(username)
  await page.getByLabel('Password').fill(password)
  await page.getByRole('button', { name: 'Sign in' }).click()
  await expect(page).toHaveTitle('Add an instance · New Empire')
  documentTitles.push(await page.title())
  await expect(page.getByRole('heading', { name: 'Add an instance' })).toBeVisible()
  await expect(page.getByRole('alert')).toContainText('no Java executables configured; configure an explicit executable allowlist')

  await page.setViewportSize({ width: 390, height: 844 })
  const mobileLayout = await layoutProbe(page)
  expect(mobileLayout.documentWidth).toBeLessThanOrEqual(mobileLayout.viewport.width)
  const smallAdminTargets = mobileLayout.touchTargets.filter(target => target.width < 44 || target.height < 44)
  expect(smallAdminTargets, `Mobile admin targets below 44px: ${JSON.stringify(smallAdminTargets)}`).toEqual([])
  await page.screenshot({ path: join(evidenceDirectory, 'playwright-admin-mobile.png'), fullPage: true })
  const safeConsoleErrors = consoleErrors.map(message => message.replaceAll(setupToken, '[redacted]').replaceAll(password, '[redacted]'))

  await writeFile(join(evidenceDirectory, 'playwright-workflow.json'), `${JSON.stringify({
    workflow: 'owner-setup-sign-in-empty-instance',
    actions: [
      'Opened the first-run owner setup form.',
      'Created an owner using the isolated setup token.',
      'Checked the first-run setup form at 390px without entering credentials.',
      'Confirmed the empty instance page reports the missing Java allowlist and disables creation.',
      'Signed out and authenticated the owner through the browser.',
      'Checked the mobile layout for horizontal overflow and 44px touch targets.',
    ],
    screenshots: ['playwright-setup-mobile.png', 'playwright-admin-desktop.png', 'playwright-admin-mobile.png'],
    desktopViewport: { width: 1440, height: 900 },
    setupMobileViewport: setupMobileLayout.viewport,
    mobileViewport: mobileLayout.viewport,
    documentTitles,
    consoleErrorCount: safeConsoleErrors.length,
    consoleErrors: safeConsoleErrors,
    pageErrorCount,
    apiFailures,
  }, null, 2)}\n`)

  expect(pageErrorCount).toBe(0)
  expect(apiFailures.length).toBeGreaterThan(0)
  expect(apiFailures).toContain('GET /api/v1/java 503')
  expect(apiFailures).toContain('GET /api/v1/auth/session 401')
  expect(apiFailures.every(failure => [
    'GET /api/v1/java 503',
    'GET /api/v1/auth/session 401',
  ].includes(failure))).toBe(true)
})
