import { Play, RotateCw, Square, Terminal, Archive, ArrowRight, Copy } from 'lucide-react'
import { canAdmin, canOperate, formatBytes, formatDuration, instancePath, isActiveJob, jobKindLabel, useAPI, useOperation, type Backup, type Instance, type Job, type RuntimeStatus, type User } from '../api'
import { Button, DataTable, DateText, Empty, ErrorNotice, Notice, OperationFeedback, PageHeading, QueryState, ReadOnly, Section, Status, Timeline, useConfirm } from '../components'
import './Dashboard.css'

export function LifecycleActions({ instance, status, user }: { instance: Instance; status?: RuntimeStatus; user: User }) {
  const operation = useOperation()
  const confirm = useConfirm()
  const allowed = canOperate(user, instance.id)
  const recoveryPending = status?.recovery_pending === true
  async function perform(action: 'start' | 'stop' | 'restart') {
    if (action !== 'start' && !await confirm({ title: `${action === 'stop' ? 'Stop' : 'Restart'} ${instance.name}?`, body: <p>Connected players will be disconnected. The server will shut down gracefully; follow the job before making file changes.</p>, action: action === 'stop' ? 'Stop server' : 'Restart server', danger: true })) return
    await operation.run(instancePath(instance.id, `/actions/${action}`)).catch(() => {})
  }
  return <div className="lifecycle-actions"><div className="actions"><Button variant="primary" disabled={!allowed || recoveryPending || !instance.eula || ['ready', 'starting', 'stopping'].includes(status?.state ?? '')} busy={operation.isPending} onClick={() => { void perform('start') }}><Play size={16} />Start</Button><Button disabled={!allowed || recoveryPending || status?.state === 'offline' || operation.isPending} onClick={() => { void perform('stop') }}><Square size={15} />Stop</Button><Button disabled={!allowed || recoveryPending || !instance.eula || operation.isPending} onClick={() => { void perform('restart') }}><RotateCw size={16} />Restart</Button></div><OperationFeedback operation={operation} /></div>
}

export function JobTable({ jobs }: { jobs: Job[] }) {
  return <DataTable label="Recent jobs" rows={jobs} rowKey={job => job.id} columns={[
    { header: 'Operation', render: job => <a className="strong" href={`#/jobs/${job.id}`}>{jobKindLabel(job.kind)}</a> },
    { header: 'State', className: 'job-state', render: job => <Status value={job.state} /> },
    { header: 'Progress', render: job => <span className="job-progress-text">{job.step || (isActiveJob(job) ? 'Waiting for an update' : job.error || 'No further detail reported')}{typeof job.progress === 'number' && <progress value={job.progress} max={100} aria-label={`${job.kind} progress`} />}</span> },
    { header: 'Created', render: job => <DateText value={job.created_at} /> },
    { header: 'ID', className: 'identifier job-id', render: job => <a href={`#/jobs/${job.id}`}>{job.id.slice(0, 8)}</a> },
  ]} />
}

function ArchiveInstanceAction({ instance, recoveryPending }: { instance: Instance; recoveryPending: boolean }) {
  const operation = useOperation<Job>()
  const confirm = useConfirm()
  function requestArchive() {
    void confirm({
      title: `Archive ${instance.name}?`,
      body: <p>The server will be stopped and a local safety backup verified before it leaves the active list. Its files, service identity, ports, and credentials will be retained for restoration.</p>,
      action: 'Archive instance',
      danger: true,
    }).then(accepted => {
      if (!accepted) return
      operation.mutate({ path: instancePath(instance.id, '/archive'), body: { confirm: true } }, {
        onSuccess: job => { window.location.hash = `#/jobs/${job.id}` },
      })
    })
  }
  return <div className="archive-action"><Button className="instance-archive-action" variant="danger" busy={operation.isPending} disabled={recoveryPending} onClick={requestArchive}><Archive size={16} />Archive instance</Button>{operation.error && <ErrorNotice error={operation.error} />}</div>
}

function DashboardHeading({ instance, user, recoveryPending }: { instance: Instance; user: User; recoveryPending: boolean }) {
  return <PageHeading title={instance.name} description={`Fabric · Minecraft ${instance.minecraft_version || 'version not recorded'} · Port ${instance.port}`} actions={<>{canAdmin(user) && <><a className="button button-secondary" href={`#/instances/${instance.id}/duplicate`}><Copy size={16} />Duplicate instance</a><ArchiveInstanceAction instance={instance} recoveryPending={recoveryPending} /></>}<a className="button button-secondary" href={`#/instances/${instance.id}/console`}><Terminal size={16} />Open console</a></>} />
}

export function Dashboard({ instance, user }: { instance: Instance; user: User }) {
  const status = useAPI<RuntimeStatus>(instancePath(instance.id, '/status'), { interval: 5_000 })
  const backups = useAPI<Backup[]>(instancePath(instance.id, '/backups'))
  const jobs = useAPI<Job[]>('/jobs', { interval: 5_000 })
  const verified = backups.data?.some(backup => backup.verified && backup.local !== false)
  const active = jobs.data?.filter(job => job.instance_id === instance.id && isActiveJob(job)) ?? []
  return <>
    <DashboardHeading instance={instance} user={user} recoveryPending={status.data?.recovery_pending === true} />
    <Timeline stages={[
      { label: 'Registered', detail: 'Instance isolated', complete: true },
      { label: 'EULA accepted', detail: instance.eula ? 'Permission recorded' : 'Acceptance required', complete: instance.eula },
      { label: 'Service running', detail: status.data ? status.data.state : 'Not observed', complete: status.data?.ready === true || (status.data?.pid ?? 0) > 0, current: instance.eula && !status.data?.ready },
      { label: 'Server ready', detail: status.data?.ready ? 'Local RCON responding' : 'Not confirmed', complete: status.data?.ready === true },
    ]} />
    {!instance.eula && <Notice tone="warning">The Minecraft EULA has not been accepted for this instance. The server cannot be started.</Notice>}
    {active.length > 0 && <Notice>{active.length} active {active.length === 1 ? 'job is' : 'jobs are'} using this instance. <a href="#/jobs">Review jobs<ArrowRight size={14} /></a></Notice>}
    <Section title="Current observation" actions={<LifecycleActions instance={instance} user={user} status={status.data} />}>
      <QueryState query={status}>{data => {
        const notRunning = data.state === 'offline' || data.state === 'stopped'
        const unavailable = notRunning ? 'Not running' : 'Not reported'
        return <><div className="observation-strip">
          <div><span>Service</span><Status value={data.state} /></div>
          <div><span>Readiness</span><strong>{data.ready ? 'Ready for connections' : 'Not confirmed'}</strong></div>
          <div><span>Memory in use</span><strong>{data.memory_available ? formatBytes(data.memory_bytes) : unavailable}</strong></div>
          <div><span>CPU time</span><strong>{data.cpu_available ? formatDuration(data.cpu_seconds) : unavailable}</strong></div>
          <div><span>Free storage</span><strong>{formatBytes(data.disk_free_bytes)}</strong></div>
          <div><span>Uptime</span><strong>{data.uptime_available ? formatDuration(data.uptime_seconds) : unavailable}</strong></div>
          <div><span>Players</span><strong>{data.ready ? data.players.length.toLocaleString() : unavailable}</strong></div>
        </div>{data.recovery_pending ? <Notice tone="warning">{data.detail || 'Online backup save recovery is pending.'} <a href={`#/instances/${instance.id}/backups`}>Open backup recovery<ArrowRight size={14} /></a></Notice> : data.detail && <Notice tone={data.ready ? 'info' : 'warning'}>{data.detail}</Notice>}</>
      }}</QueryState>
      {!canOperate(user, instance.id) && <ReadOnly />}
    </Section>
    <div className="dashboard-split"><Section title="Recovery coverage" actions={<a href={`#/instances/${instance.id}/backups`}>Manage backups<ArrowRight size={14} /></a>}><QueryState query={backups} empty={<Empty title="No backups recorded" action={<a className="button button-secondary" href={`#/instances/${instance.id}/backups`}><Archive size={16} />Create a backup</a>}>Verify a backup before changing this instance.</Empty>}>{data => <><p className="lead">{verified ? 'A local restore point was verified when created.' : 'No local restore point has recorded creation verification.'}</p><p className="muted">Latest backup: <DateText value={data[0]?.created_at} />. Offsite metadata is not a check of current remote bytes. Fetch and verify an offsite copy before local use; verification is not a restore test.</p></>}</QueryState></Section><Section title="Instance record"><dl className="key-values"><div><dt>Instance ID</dt><dd><code>{instance.id}</code></dd></div><div><dt>Fabric loader</dt><dd>{instance.loader_version || 'Not recorded'}</dd></div><div><dt>Memory limit</dt><dd>{instance.memory_mb.toLocaleString()} MiB</dd></div><div><dt>Source</dt><dd>{instance.adopted ? 'Adopted local directory' : 'Managed directory'}</dd></div></dl></Section></div>
    <Section title="Recent activity" actions={<a href="#/jobs">All jobs<ArrowRight size={14} /></a>}><QueryState query={jobs} empty={<Empty title="No jobs yet">Lifecycle and file operations will appear here.</Empty>}>{all => { const filtered = all.filter(job => job.instance_id === instance.id).slice(0, 8); return filtered.length ? <JobTable jobs={filtered} /> : <Empty title="No jobs for this instance">Start a server or create a backup to record an operation.</Empty> }}</QueryState></Section>
  </>
}
