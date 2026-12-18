import { canAdmin, formatBytes, instancePath, isActiveJob, useAPI, type Backup, type Instance, type Job, type Notification, type RuntimeStatus, type UpdateState, type User } from '../api'
import { DataTable, DateText, Empty, PageHeading, QueryState, Section, Status } from '../components'
import { JobTable } from './Dashboard'
import './Overview.css'

function InstanceRow({ instance }: { instance: Instance }) {
  const status = useAPI<RuntimeStatus>(instancePath(instance.id, '/status'), { interval: 15_000 })
  const backups = useAPI<Backup[]>(instancePath(instance.id, '/backups'))
  return <tr>
    <th scope="row"><a className="strong" href={`#/instances/${instance.id}/dashboard`}>{instance.name}</a><small className="table-secondary">{instance.minecraft_version} · Port {instance.port}</small></th>
    <td><QueryState query={status}>{data => <><Status value={data.state} />{data.detail && <small className="table-secondary">{data.detail}</small>}</>}</QueryState></td>
    <td><QueryState query={status}>{data => <Status value={data.recovery_pending ? 'recovering' : data.ready ? 'ready' : 'not confirmed'} />}</QueryState></td>
    <td><QueryState query={backups} empty={<span>No backup recorded</span>}>{data => {
      const latest = data.reduce<Backup | undefined>((current, item) => !current || item.created_at > current.created_at ? item : current, undefined)
      return latest ? <><DateText value={latest.created_at} /><small className="table-secondary">{latest.local === false ? 'Offsite copy' : latest.verified ? 'Verified local backup' : 'Not verified'}{latest.note && ` · ${latest.note}`}</small></> : <span>No backup recorded</span>
    }}</QueryState></td>
    <td><a href={`#/instances/${instance.id}/dashboard`}>Open instance</a></td>
  </tr>
}

function InstanceTable({ instances }: { instances: Instance[] }) {
  if (instances.length === 0) return <Empty title="No active instances">Create or import a server to begin managing it.</Empty>
  return <div className="table-scroll" role="region" aria-label="Active instances" tabIndex={0}><table className="overview-instance-table">
    <caption className="sr-only">Active instances</caption>
    <thead><tr><th scope="col">Instance</th><th scope="col">Service</th><th scope="col">Readiness</th><th scope="col">Recent backup</th><th scope="col">Open</th></tr></thead>
    <tbody>{instances.map(instance => <InstanceRow key={instance.id} instance={instance} />)}</tbody>
  </table></div>
}

function UpdateOverview({ user }: { user: User }) {
  const updates = useAPI<UpdateState>('/updates', { enabled: canAdmin(user), interval: 60_000 })
  if (!canAdmin(user)) return null
  return <Section title="Available updates" actions={<a href="#/updates">Review application updates</a>}>
    <QueryState query={updates}>{data => <><p>{data.available ? <>Version <strong>{data.available.version}</strong> is available ({formatBytes(data.available.size)}).</> : `No available release reported (${data.state}).`}</p>{data.detail && <p className="muted">{data.detail}</p>}</>}</QueryState>
  </Section>
}

export function Overview({ instances, user }: { instances: Instance[]; user: User }) {
  const jobs = useAPI<Job[]>('/jobs', { interval: 5_000 })
  const notifications = useAPI<Notification[]>('/notifications', { interval: 30_000 })
  return <>
    <PageHeading title="Overview" description="Current instance state, recent work, backups, and operational notifications." actions={canAdmin(user) && <a className="button button-primary" href="#/new">Add instance</a>} />
    <Section title="Instances"><InstanceTable instances={instances} /></Section>
    <Section title="Active jobs" actions={<a href="#/jobs">All jobs</a>}>
      <QueryState query={jobs} empty={<Empty title="No active jobs">New operations will appear here while they run.</Empty>}>{data => {
        const active = data.filter(isActiveJob).slice(0, 8)
        return active.length ? <JobTable jobs={active} /> : <Empty title="No active jobs">New operations will appear here while they run.</Empty>
      }}</QueryState>
    </Section>
    <Section title="Recent notifications">
      <QueryState query={notifications} empty={<Empty title="No notifications recorded">Server and maintenance events will appear here.</Empty>}>{data => {
        const recent = data.slice(0, 8)
        return <DataTable label="Recent notifications" rows={recent} rowKey={item => item.id} columns={[
          { header: 'Event', render: item => item.job_id ? <a href={`#/jobs/${item.job_id}`}>{item.summary}</a> : item.summary },
          { header: 'Instance', render: item => {
            const instance = instances.find(candidate => candidate.id === item.instance_id)
            return instance ? <a href={`#/instances/${instance.id}/dashboard`}>{instance.name}</a> : item.instance_id ? 'Instance unavailable' : 'Panel'
          } },
          { header: 'Time', render: item => <DateText value={item.occurred_at} /> },
          { header: 'Delivery', render: item => <Status value={item.delivery_state} /> },
        ]} />
      }}</QueryState>
    </Section>
    <UpdateOverview user={user} />
  </>
}
