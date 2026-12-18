import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { DuplicateInstancePreview, Instance, JobDetail } from '../api'
import { DuplicateInstance } from '../pages/DuplicateInstance'
import { instance, job, mockAPI, owner, renderUI } from './helpers'

const duplicate: Instance = {
  ...instance,
  id: 'c'.repeat(32),
  name: 'Copied survival',
  root: `/data/${'c'.repeat(32)}`,
  port: 25665,
  rcon_port: 25675,
}

const preview: DuplicateInstancePreview = {
  source_id: instance.id,
  source_name: instance.name,
  target_id: duplicate.id,
  service_account: `nec-mc-${duplicate.id.slice(0, 24)}`,
  preview_hash: 'reviewed-duplicate-plan',
  file_count: 3,
  total_bytes: 2048,
  top_level_paths: ['server.properties', 'world'],
  generated_paths: ['eula.txt'],
  included_worlds: ['world'],
  excluded_worlds: [],
}

describe('instance duplication', () => {
  it('requires a review and confirmation before showing the new instance', async () => {
    let previewCount = 0
    let duplicateCount = 0
    const completed: JobDetail = {
      job: { ...job, kind: 'instance_duplicate', state: 'succeeded', result: { instance: duplicate } },
      steps: [],
    }
    mockAPI(path => {
      if (path === `/instances/${instance.id}/status`) return { state: 'offline', ready: false, uptime_seconds: 0, memory_bytes: 0, cpu_seconds: 0, players: [] }
      if (path === `/instances/${instance.id}/duplicate/preview`) { previewCount += 1; return preview }
      if (path === `/instances/${instance.id}/duplicate`) { duplicateCount += 1; return job }
      if (path === `/jobs/${job.id}`) return completed
      return []
    })

    const user = userEvent.setup()
    renderUI(<DuplicateInstance instance={instance} user={owner} />)
    expect(await screen.findByText('offline', { exact: true })).toBeVisible()
    await user.clear(screen.getByLabelText('Instance name'))
    await user.type(screen.getByLabelText('Instance name'), duplicate.name)
    await user.clear(screen.getByLabelText('Game port'))
    await user.type(screen.getByLabelText('Game port'), String(duplicate.port))
    await user.clear(screen.getByLabelText('Local RCON port'))
    await user.type(screen.getByLabelText('Local RCON port'), String(duplicate.rcon_port))
    await user.click(screen.getByRole('checkbox', { name: /Minecraft EULA/ }))
    await user.click(screen.getByRole('button', { name: 'Review duplicate content' }))

    expect(await screen.findByText(/3 files/)).toBeVisible()
    expect(screen.getByText('server.properties', { exact: true })).toBeVisible()
    expect(screen.getAllByText('world', { exact: true })).toHaveLength(2)
    expect(previewCount).toBe(1)
    expect(duplicateCount).toBe(0)

    await user.click(screen.getByRole('button', { name: 'Create duplicate' }))
    const dialog = screen.getByRole('dialog')
    expect(within(dialog).getByRole('heading', { name: `Create ${duplicate.name}?` })).toBeVisible()
    await user.click(within(dialog).getByRole('button', { name: 'Create duplicate' }))
    await waitFor(() => expect(duplicateCount).toBe(1))
    expect(await screen.findByRole('link', { name: `Open duplicate ${duplicate.name}` })).toHaveAttribute('href', `#/instances/${duplicate.id}/dashboard`)
  })
})
