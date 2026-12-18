import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { Instance, Job } from '../api'
import { ArchivedInstances } from '../pages/ArchivedInstances'
import { Dashboard } from '../pages/Dashboard'
import { instance, job, json, mockAPI, owner, renderUI } from './helpers'

const archiveBackupID = 'd'.repeat(32)
const archived: Instance = {
  ...instance,
  archived_at: '2026-11-13T00:00:00Z',
  archive_backup_id: archiveBackupID,
}

const archiveJob: Job = { ...job, kind: 'instance_archive' }
const restoreJob: Job = { ...job, id: 'e'.repeat(32), kind: 'instance_restore' }

describe('instance archival', () => {
  it('requires confirmation before queueing a verified archive', async () => {
    let archiveCount = 0
    mockAPI((path, init) => {
      if (path === `/instances/${instance.id}/status`) return { state: 'offline', ready: false, uptime_seconds: 0, memory_bytes: 0, cpu_seconds: 0, players: [] }
      if (path === `/instances/${instance.id}/backups`) return []
      if (path === '/jobs') return []
      if (path === `/instances/${instance.id}/archive`) {
        archiveCount += 1
        expect(init.body).toBe(JSON.stringify({ confirm: true }))
        return archiveJob
      }
      return []
    })

    const user = userEvent.setup()
    renderUI(<Dashboard instance={instance} user={owner} />)
    await user.click(await screen.findByRole('button', { name: 'Archive instance' }))
    const firstDialog = screen.getByRole('dialog')
    await user.click(within(firstDialog).getByText('Cancel', { selector: 'button' }))
    expect(archiveCount).toBe(0)

    await user.click(screen.getByRole('button', { name: 'Archive instance' }))
    const confirmation = screen.getByRole('dialog')
    await user.click(within(confirmation).getByRole('button', { name: 'Archive instance' }))
    await waitFor(() => expect(archiveCount).toBe(1))
    await waitFor(() => expect(window.location.hash).toBe(`#/jobs/${archiveJob.id}`))
  })

  it('surfaces a failed archive request without hiding the active instance', async () => {
    mockAPI((path, init) => {
      if (path === `/instances/${instance.id}/status`) return { state: 'offline', ready: false, uptime_seconds: 0, memory_bytes: 0, cpu_seconds: 0, players: [] }
      if (path === `/instances/${instance.id}/backups`) return []
      if (path === '/jobs') return []
      if (path === `/instances/${instance.id}/archive` && init.method === 'POST') return json({ error: 'The safety backup could not be verified.' }, 409)
      return []
    })

    const user = userEvent.setup()
    renderUI(<Dashboard instance={instance} user={owner} />)
    await user.click(await screen.findByRole('button', { name: 'Archive instance' }))
    const confirmation = screen.getByRole('dialog')
    await user.click(within(confirmation).getByRole('button', { name: 'Archive instance' }))
    expect(await screen.findByText('The safety backup could not be verified.')).toBeVisible()
    expect(screen.getByRole('heading', { name: instance.name })).toBeVisible()
  })

  it('restores only after an explicit confirmation', async () => {
    let restoreCount = 0
    mockAPI((path, init) => {
      if (path === '/instances/archived') return [archived]
      if (path === `/archives/${instance.id}/restore` && init.method === 'POST') {
        restoreCount += 1
        expect(init.body).toBe(JSON.stringify({ confirm: true }))
        return restoreJob
      }
      return []
    })

    const user = userEvent.setup()
    renderUI(<ArchivedInstances />)
    expect(await screen.findByText(archiveBackupID, { exact: true })).toBeVisible()
    await user.click(screen.getByRole('button', { name: 'Restore' }))
    const confirmation = screen.getByRole('dialog')
    expect(within(confirmation).getByRole('heading', { name: `Restore ${archived.name}?` })).toBeVisible()
    expect(restoreCount).toBe(0)
    await user.click(within(confirmation).getByRole('button', { name: 'Restore instance' }))
    await waitFor(() => expect(restoreCount).toBe(1))
    await waitFor(() => expect(window.location.hash).toBe(`#/jobs/${restoreJob.id}`))
  })
})
