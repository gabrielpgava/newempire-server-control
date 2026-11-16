import { useState } from 'react'
import { Archive, BookmarkPlus, CheckCircle2, Download, RefreshCw, RotateCcw, Trash2 } from 'lucide-react'
import { API, canAdmin, canOperate, formatBytes, instancePath, useAPI, useOperation, type Backup, type BackupProfile, type BackupSaveRecovery, type Instance, type RestorePreview, type User, type Worlds } from '../api'
import { Button, CheckField, DataTable, DateText, Empty, ErrorNotice, Field, Notice, OperationFeedback, PageHeading, QueryState, ReadOnly, Section, Status, SubmitForm, useConfirm } from '../components'
import { ImportReport } from './Files'

export function Backups({ instance, user }: { instance: Instance; user: User }) {
  const backups = useAPI<Backup[]>(instancePath(instance.id, '/backups'))
  const saveRecovery = useAPI<BackupSaveRecovery>(instancePath(instance.id, '/backups/save-recovery'), { interval: 3_000 })
  const profiles = useAPI<BackupProfile[]>(instancePath(instance.id, '/backups/profiles'))
  const worlds = useAPI<Worlds>(instancePath(instance.id, '/worlds'))
  const operation = useOperation()
  const profileOperation = useOperation<BackupProfile>()
  const deleteProfileOperation = useOperation<{ ok: boolean }>()
  const [selectedID, setSelectedID] = useState<string>()
  const [profileID, setProfileID] = useState('')
  const [profileName, setProfileName] = useState('')
  const [includePaths, setIncludePaths] = useState('')
  const [excludePaths, setExcludePaths] = useState('')
  const [effectPage, setEffectPage] = useState(0)
  const selected = backups.data?.find(backup => backup.id === selectedID)
  const selectedProfile = profiles.data?.find(profile => profile.id === profileID)
  const admin = canAdmin(user)
  const preview = useAPI<RestorePreview>(instancePath(instance.id, `/backups/${selectedID ?? ''}/preview`), { enabled: !!selected && selected.local !== false && admin })
  const confirm = useConfirm()
  const allowed = canOperate(user, instance.id)
  const saveRecoveryBlocked = saveRecovery.isPending || saveRecovery.isError || saveRecovery.data?.pending === true
  const effects = preview.data?.effects ?? []
  const effectPageSize = 100
  const effectPageCount = Math.max(1, Math.ceil(effects.length / effectPageSize))
  const currentEffectPage = Math.min(effectPage, effectPageCount - 1)
  const visibleEffects = effects.slice(currentEffectPage * effectPageSize, (currentEffectPage + 1) * effectPageSize)
  function chooseProfile(id: string, preferred?: BackupProfile) {
    setProfileID(id)
    const profile = preferred ?? profiles.data?.find(item => item.id === id)
    setProfileName(profile?.name ?? '')
    setIncludePaths(profile?.selection.include?.join('\n') ?? '')
    setExcludePaths(profile?.selection.exclude?.join('\n') ?? '')
  }
  function parsePaths(value: FormDataEntryValue | null) {
    return String(value ?? '').split(/[\n,]/).map(path => path.trim()).filter(Boolean)
  }
  async function saveProfile(data: FormData) {
    const saved = await profileOperation.run(instancePath(instance.id, '/backups/profiles'), {
      ...(profileID ? { id: profileID } : {}),
      name: String(data.get('profile_name') ?? ''),
      selection: { include: parsePaths(data.get('include_paths')), exclude: parsePaths(data.get('exclude_paths')) },
    }, 'POST').catch(() => undefined)
    if (saved) chooseProfile(saved.id, saved)
  }
  function appendWorldPath(path: string) {
    setIncludePaths(current => [...new Set([...parsePaths(current), path])].join('\n'))
  }
  function appendRecoveryPaths(paths: string[]) {
    setIncludePaths(current => [...new Set([...parsePaths(current), ...paths])].join('\n'))
  }
  async function deleteProfile() {
    if (!profileID) return
    await deleteProfileOperation.run(instancePath(instance.id, `/backups/profiles/${encodeURIComponent(profileID)}`), undefined, 'DELETE').then(() => {
      chooseProfile('')
      profileOperation.reset()
    }).catch(() => {})
  }
  async function recoverSaving() {
    if (!admin || !saveRecovery.data?.pending) return
    if (await confirm({
      title: 'Recover Minecraft saving?',
      body: <p>The panel will re-enable saving if the server is reachable. If it is not, the recovery job will stop Minecraft and leave it stopped for you to review.</p>,
      action: 'Recover saving',
    })) {
      await operation.run(instancePath(instance.id, '/backups/recover-save'), { confirm: true }).catch(() => {})
    }
  }
  async function restore() {
    if (!selected || selected.local === false || !preview.data?.preview_hash || !admin || saveRecoveryBlocked) return
    const changeCount = preview.data.effects.length
    if (await confirm({ title: `Restore ${instance.name}?`, body: <><p>This applies the reviewed backup to {changeCount} listed path changes. The server will stop and the panel will create a verified safety backup before committing.</p><p>Review the affected paths below. The server remains stopped after the restore.</p></>, action: 'Restore backup', danger: true, verify: instance.name })) await operation.run(instancePath(instance.id, `/backups/${selected.id}/restore`), { confirm: true, preview_hash: preview.data.preview_hash }).catch(() => {})
  }
  return <>
    <PageHeading title="Backups" description="Local and offsite restore points stored outside the instance directory." actions={<Button busy={backups.isFetching} onClick={() => { void backups.refetch() }}><RefreshCw size={16} />Refresh backups</Button>} />
    {!allowed && <ReadOnly />}<OperationFeedback operation={operation} />
    {saveRecovery.isError && <ErrorNotice error={saveRecovery.error} retry={() => { void saveRecovery.refetch() }} />}
    {saveRecovery.data?.pending && <Section title="Online backup recovery" description="Other work for this instance is paused until Minecraft saving is safe.">
      <Notice tone="warning"><p>Minecraft saving may still be disabled after an interrupted online backup.</p>{saveRecovery.data.backup_job_id && <p><a href={`#/jobs/${saveRecovery.data.backup_job_id}`}>Review the interrupted backup</a></p>}{saveRecovery.data.recovery_job_id && <p><a href={`#/jobs/${saveRecovery.data.recovery_job_id}`}>Follow the recovery job</a></p>}</Notice>
      {admin ? <Button variant="primary" busy={operation.isPending} onClick={() => { void recoverSaving() }}>Recover Minecraft saving</Button> : <ReadOnly admin />}
    </Section>}
    {allowed && <Section title="Create a restore point" description="Full server backups are the default. Saved profiles select exact paths to include and exclude.">
      {profiles.isError && <ErrorNotice error={profiles.error} retry={() => { void profiles.refetch() }} />}
      <SubmitForm onSubmit={data => saveRecoveryBlocked ? undefined : operation.run(instancePath(instance.id, '/backups'), { note: String(data.get('note')), online: data.get('online') === 'on', ...(profileID ? { profile_id: profileID } : {}) }).then(() => {})}>
        <div className="form-grid"><Field label="Backup profile"><select value={profileID} onChange={event => chooseProfile(event.target.value)}><option value="">Full server</option>{profiles.data?.map(profile => <option key={profile.id} value={profile.id}>{profile.name}</option>)}</select></Field><Field label="Backup note (optional)"><input name="note" maxLength={500} placeholder="Before a content update" /></Field></div>
        {selectedProfile && <p className="muted">Selected profile {selectedProfile.selection.include?.length ? `includes ${selectedProfile.selection.include.join(', ')}` : 'includes all instance paths'}{selectedProfile.selection.exclude?.length ? ` and excludes ${selectedProfile.selection.exclude.join(', ')}` : ''}.</p>}
        <div className="inline-form"><Button type="submit" variant="primary" busy={operation.isPending} disabled={saveRecoveryBlocked || (!!profileID && profiles.isError)}><Archive size={16} />Create backup</Button></div>
        <CheckField name="online" disabled={saveRecoveryBlocked}>Use a coordinated online backup if the server is running</CheckField>
      </SubmitForm>
    </Section>}
    {admin && <Section title="Selective backup profiles" description="World paths come from this instance's level-name and discovered world directories.">
      <QueryState query={worlds} empty={<Empty title="No configured worlds discovered">You can still enter safe relative paths below.</Empty>}>{data => <div className="form-stack">
        {data.recovery_paths && data.recovery_paths.length > 0 && <div className="profile-world"><strong>Detected instance recovery paths</strong><span className="muted"><code>{data.recovery_paths.join(', ')}</code></span><Button type="button" variant="ghost" onClick={() => appendRecoveryPaths(data.recovery_paths ?? [])}><BookmarkPlus size={15} />Include detected paths</Button></div>}
        {data.worlds.map(world => <div className="profile-world" key={world.path}><strong>{world.active ? 'Active world' : 'World'}: <code>{world.path}</code></strong><span className="muted">{world.dimensions.length ? `Dimensions: ${world.dimensions.join(', ')}` : 'No dimensions discovered'}{world.recovery_paths?.length ? ` · Recovery data: ${world.recovery_paths.join(', ')}` : ''}</span><Button type="button" variant="ghost" onClick={() => appendWorldPath(world.path)}><BookmarkPlus size={15} />Include this world</Button></div>)}
      </div>}</QueryState>
      <p className="muted">Including a discovered world directory captures its regions, dimensions, player data, statistics, advancements, and other files. Profiles store relative paths and apply only to this instance.</p>
      <SubmitForm onSubmit={saveProfile}>
        <fieldset disabled={saveRecoveryBlocked || profileOperation.isPending || deleteProfileOperation.isPending}>
          <div className="form-grid"><Field label="Profile name"><input name="profile_name" value={profileName} onChange={event => setProfileName(event.target.value)} maxLength={100} required /></Field><Field label="Included relative paths" hint="One exact file or directory path per line; a directory includes its descendants."><textarea name="include_paths" value={includePaths} onChange={event => setIncludePaths(event.target.value)} rows={4} /></Field><Field label="Excluded relative paths" hint="Excluded paths are preserved when restoring this profile."><textarea name="exclude_paths" value={excludePaths} onChange={event => setExcludePaths(event.target.value)} rows={4} /></Field></div>
          <div className="actions"><Button type="submit" variant="primary" busy={profileOperation.isPending}><BookmarkPlus size={16} />{profileID ? 'Update profile' : 'Save profile'}</Button>{profileID && <Button type="button" variant="danger" busy={deleteProfileOperation.isPending} onClick={() => { void deleteProfile() }}><Trash2 size={16} />Delete profile</Button>}</div>
        </fieldset>
      </SubmitForm>
      {profileOperation.error && <ErrorNotice error={profileOperation.error} />}
      {deleteProfileOperation.error && <ErrorNotice error={deleteProfileOperation.error} />}
      {profileOperation.isSuccess && profileOperation.data && <Notice tone="success">Backup profile saved.</Notice>}
    </Section>}
    <Section title="Restore points">
      <p className="muted">Offsite state and verification labels are stored metadata, not an independent check of remote bytes. Fetching downloads and verifies an offsite copy before local use. Backup downloads are administrator-only because archives can contain RCON credentials.</p>
      <QueryState query={backups} empty={<Empty title="No backups yet">Create a restore point before imports, restores, or content changes.</Empty>}>{data => <div className="backup-list-table"><DataTable label="Backups" rows={data} rowKey={backup => backup.id} columns={[
        { header: 'Created', className: 'backup-created', render: backup => <><DateText value={backup.created_at} /><small className="table-secondary identifier">{backup.id.slice(0, 12)}</small></> },
        { header: 'Note', className: 'backup-note', render: backup => backup.note || 'No note' },
        { header: 'Size', className: 'backup-size', render: backup => formatBytes(backup.size) },
        { header: 'Creation integrity', className: 'backup-integrity', render: backup => <Status value={backup.verified ? 'verified' : 'unverified'} label={backup.verified ? 'Verified when created' : undefined} /> },
        { header: 'Local copy', className: 'backup-local', render: backup => <Status value={backup.local === false ? 'not stored locally' : 'available locally'} /> },
        { header: 'Offsite metadata', className: 'backup-offsite', render: backup => backup.offsite ? <>{backup.offsite.state.replaceAll('_', ' ')}<small className="table-secondary">{backup.offsite.object?.verification ? `Recorded verification: ${backup.offsite.object.verification}` : 'No verification metadata reported'}</small></> : 'Not recorded' },
        { header: 'Actions', className: 'backup-actions', render: backup => <div className="row-actions">
          {admin && backup.local !== false && <a className="button button-ghost" href={`${API}${instancePath(instance.id, `/backups/${backup.id}/download`)}`} aria-label={`Download backup ${backup.id.slice(0, 8)}`}><Download size={16} />Download</a>}
          {allowed && <Button disabled={operation.isPending || backup.local === false || saveRecoveryBlocked} onClick={() => { void operation.run(instancePath(instance.id, `/backups/${backup.id}/verify`)).catch(() => {}) }}><CheckCircle2 size={15} />Verify</Button>}
          {admin && <Button disabled={operation.isPending || backup.local === false || saveRecoveryBlocked} onClick={() => { setEffectPage(0); setSelectedID(backup.id) }}><RotateCcw size={15} />Restore preview</Button>}
          {admin && backup.local === false && backup.offsite && <Button busy={operation.isPending} disabled={saveRecoveryBlocked} onClick={() => { void operation.run(instancePath(instance.id, `/backups/${backup.id}/fetch-offsite`), {}).catch(() => {}) }}>Fetch verified offsite copy</Button>}
        </div> },
      ]} /></div>}</QueryState>
    </Section>
    {selected && <Section title="Restore preview" description={`Backup ${selected.id}`} actions={<><Button busy={preview.isFetching} onClick={() => { void preview.refetch() }}><RefreshCw size={15} />Refresh preview</Button><Button onClick={() => setSelectedID(undefined)}>Close preview</Button></>}>
      <Notice tone="warning">World recovery is an explicit administrator operation. This preview does not modify files.</Notice>
      {selected.local === false ? <Notice>Fetch and verify the offsite copy before previewing or restoring this backup.</Notice> : <QueryState query={preview}>{report => <><ImportReport report={report} /><p className="muted">Expected archive SHA-256: <code>{selected.sha256}</code></p><Section title={`Affected paths (${report.effects.length})`}>
        {report.effects.length > effectPageSize && <div className="actions"><span className="muted">Showing {currentEffectPage * effectPageSize + 1}–{Math.min((currentEffectPage + 1) * effectPageSize, report.effects.length)} of {report.effects.length} affected paths.</span><Button disabled={currentEffectPage === 0} onClick={() => setEffectPage(Math.max(currentEffectPage - 1, 0))}>Previous paths</Button><Button disabled={currentEffectPage + 1 >= effectPageCount} onClick={() => setEffectPage(currentEffectPage + 1)}>Next paths</Button></div>}
        <div className="restore-effects-table"><DataTable label="Affected restore paths" rows={visibleEffects} rowKey={effect => `${effect.path}:${effect.action}`} columns={[
          { header: 'Path', className: 'restore-effect-path identifier', render: effect => <code>{effect.path}</code> },
          { header: 'Action', className: 'restore-effect-action', render: effect => <Status value={effect.action} /> },
          { header: 'Type', className: 'restore-effect-type', render: effect => effect.directory ? 'Directory' : 'File' },
          { header: 'Backup size', className: 'restore-effect-size', render: effect => effect.action === 'remove' ? '—' : formatBytes(effect.size) },
        ]} /></div></Section><Button variant="danger" busy={operation.isPending} disabled={saveRecoveryBlocked || !report.preview_hash} onClick={() => { void restore() }}><RotateCcw size={16} />Restore this backup</Button></>}</QueryState>}
    </Section>}
  </>
}
