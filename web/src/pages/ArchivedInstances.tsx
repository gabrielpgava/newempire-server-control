import { RotateCcw } from 'lucide-react'
import { useAPI, useOperation, type Instance, type Job } from '../api'
import { Button, DataTable, DateText, Empty, ErrorNotice, JobResult, Notice, PageHeading, QueryState, Section, useConfirm } from '../components'

export function ArchivedInstances() {
  const archived = useAPI<Instance[]>('/instances/archived', { interval: 15_000 })
  const operation = useOperation<Job>()
  const confirm = useConfirm()

  function restore(instance: Instance) {
    void confirm({
      title: `Restore ${instance.name}?`,
      body: <p>The retained files and verified safety backup will be checked. The server will return to the active list and remain stopped.</p>,
      action: 'Restore instance',
    }).then(accepted => {
      if (!accepted) return
      operation.mutate({
        path: `/archives/${encodeURIComponent(instance.id)}/restore`,
        body: { confirm: true },
      }, { onSuccess: job => { window.location.hash = `#/jobs/${job.id}` } })
    })
  }

  return <>
    <PageHeading title="Archived instances" description="Recoverable servers stay on disk with their identity, credentials, and verified safety backup." />
    <Notice>Restoring returns an instance to active administration but does not start Minecraft. Permanent purge is not available.</Notice>
    {operation.error && <ErrorNotice error={operation.error} />}
    {operation.data && <JobResult job={operation.data} />}
    <QueryState query={archived} empty={<Empty title="No archived instances">Archived servers appear here after their safety backup is verified.</Empty>}>
      {instances => <Section title="Retained servers" description="On a phone, scroll this table sideways to reach the backup and restore action." className="archived-instances-section">
        <DataTable label="Archived instances" rows={instances} rowKey={instance => instance.id} columns={[
          { header: 'Instance', render: instance => <><strong>{instance.name}</strong><span className="table-secondary"><code>{instance.id}</code></span></> },
          { header: 'Archived', render: instance => <DateText value={instance.archived_at} /> },
          { header: 'Root directory', render: instance => <code className="archive-path">{instance.root}</code> },
          { header: 'Safety backup', render: instance => <code>{instance.archive_backup_id || 'Unavailable'}</code> },
          { header: 'Action', render: instance => instance.archive_backup_id
            ? <Button className="archive-restore" variant="primary" disabled={operation.isPending} onClick={() => restore(instance)}><RotateCcw size={16} />Restore</Button>
            : <span className="muted">Restore unavailable</span> },
        ]} />
      </Section>}
    </QueryState>
  </>
}
