import { useState } from 'react'
import { APIError, canAdmin, formatBytes, instancePath, isActiveJob, useAPI, useOperation, type DuplicateInstanceApply, type DuplicateInstanceInput, type DuplicateInstancePreview, type Instance, type Job, type JobDetail, type RuntimeStatus, type User } from '../api'
import { Button, CheckField, ErrorNotice, Field, JobResult, Notice, PageHeading, QueryState, ReadOnly, Section, Status, SubmitForm, useConfirm } from '../components'
import type { UseQueryResult } from '@tanstack/react-query'

type ReviewedDuplicate = {
  readonly input: DuplicateInstanceInput
  readonly preview: DuplicateInstancePreview
}

type DuplicateSourceProps = {
  readonly instance: Instance
  readonly status: UseQueryResult<RuntimeStatus, Error>
  readonly stopped: boolean
}

function DuplicateSource({ instance, status, stopped }: DuplicateSourceProps) {
  return <Section title="Source instance">
    <dl className="key-values">
      <div><dt>Instance</dt><dd>{instance.name}</dd></div>
      <div><dt>Runtime</dt><dd>Minecraft {instance.minecraft_version || 'version not recorded'} · Fabric {instance.loader_version || 'version not recorded'}</dd></div>
      <div><dt>Service</dt><dd><QueryState query={status}>{current => <Status value={current.state} />}</QueryState></dd></div>
    </dl>
    {status.data && !stopped && <Notice tone="warning">Stop this source before reviewing a duplicate. The server rechecks its state before copying.</Notice>}
  </Section>
}

type DuplicateDetailsProps = {
  readonly instance: Instance
  readonly allowed: boolean
  readonly stopped: boolean
  readonly busy: boolean
  readonly reviewBusy: boolean
  readonly unexpectedError: Error | undefined
  readonly previewError: Error | null
  readonly operationError: Error | null
  readonly onReview: (data: FormData) => Promise<void>
  readonly onChange: () => void
}

function DuplicateDetails({ instance, allowed, stopped, busy, reviewBusy, unexpectedError, previewError, operationError, onReview, onChange }: DuplicateDetailsProps) {
  return <Section title="New instance details" description="Choose a distinct name and unused ports. The source runtime and launcher are retained.">
    {unexpectedError !== undefined && <ErrorNotice error={unexpectedError} />}
    {previewError && <ErrorNotice error={previewError} />}
    {operationError && <ErrorNotice error={operationError} />}
    <SubmitForm onSubmit={onReview} className="settings-form">
      <fieldset disabled={!allowed || !stopped || busy} onChange={onChange}>
        <div className="form-grid">
          <Field label="Instance name"><input name="name" required maxLength={100} defaultValue={`${instance.name.slice(0, 92)} copy`} /></Field>
          <Field label="Memory limit (MiB)"><input name="memory_mb" type="number" min={512} max={1048576} step={256} defaultValue={instance.memory_mb} required /></Field>
          <Field label="Game port"><input name="port" type="number" min={1024} max={65535} defaultValue={instance.port < 65534 ? instance.port + 2 : 25565} required /></Field>
          <Field label="Local RCON port"><input name="rcon_port" type="number" min={1024} max={65535} defaultValue={instance.rcon_port < 65534 ? instance.rcon_port + 2 : 25575} required /></Field>
        </div>
        <CheckField name="include_worlds" defaultChecked>Include world and player data</CheckField>
        <CheckField name="eula" required>I have read and agree to the <a href="https://www.minecraft.net/eula" target="_blank" rel="noreferrer">Minecraft EULA</a> for this server.</CheckField>
        <div className="form-actions"><Button type="submit" variant="secondary" busy={reviewBusy} disabled={!allowed || !stopped || busy}>Review duplicate content</Button><span>The source must be stopped; the new server remains stopped until you start it.</span></div>
      </fieldset>
    </SubmitForm>
  </Section>
}

type DuplicateContentProps = {
  readonly review: ReviewedDuplicate
  readonly disabled: boolean
  readonly onCreate: () => void
}

function DuplicateContent({ review, disabled, onCreate }: DuplicateContentProps) {
  return <Section title="Review duplicate content">
    <Notice>{review.preview.file_count.toLocaleString()} files · {formatBytes(review.preview.total_bytes)}. A new instance ID, RCON credential, and service account will be used.</Notice>
    <dl className="key-values">
      <div><dt>New instance ID</dt><dd><code>{review.preview.target_id}</code></dd></div>
      <div><dt>Service account</dt><dd><code>{review.preview.service_account}</code></dd></div>
      <div><dt>Included paths</dt><dd>{review.preview.top_level_paths.map(path => <code key={path}>{path} </code>)}</dd></div>
      {review.preview.generated_paths.length > 0 && <div><dt>Generated paths</dt><dd>{review.preview.generated_paths.map(path => <code key={path}>{path} </code>)}</dd></div>}
      <div><dt>World data</dt><dd>{review.preview.included_worlds.length ? review.preview.included_worlds.join(', ') : 'Not included; a fresh world will be generated when the duplicate starts.'}</dd></div>
      {review.preview.excluded_worlds.length > 0 && <div><dt>Excluded worlds</dt><dd>{review.preview.excluded_worlds.join(', ')}</dd></div>}
    </dl>
    <div className="form-actions"><Button variant="primary" disabled={disabled} onClick={onCreate}>Create duplicate</Button><span>Review the selected content before the copy begins.</span></div>
  </Section>
}

type DuplicateWorkflow = {
  readonly review: ReviewedDuplicate | undefined
  readonly busy: boolean
  readonly previewBusy: boolean
  readonly finished: boolean
  readonly unexpectedError: Error | undefined
  readonly previewError: Error | null
  readonly operationError: Error | null
  readonly job: Job | undefined
  readonly created: Instance | undefined
  readonly inspect: (data: FormData) => Promise<void>
  readonly resetReview: () => void
  readonly create: () => Promise<void>
}

function useDuplicateWorkflow(instanceID: string): DuplicateWorkflow {
  const previewOperation = useOperation<DuplicateInstancePreview>()
  const operation = useOperation<Job>()
  const acceptedJob = useAPI<JobDetail>(`/jobs/${operation.data?.id ?? ''}`, { enabled: !!operation.data?.id, interval: 1_000 })
  const [review, setReview] = useState<ReviewedDuplicate>()
  const [unexpectedError, setUnexpectedError] = useState<Error>()
  const confirm = useConfirm()
  const job = acceptedJob.data?.job ?? operation.data
  const busy = operation.isPending || previewOperation.isPending || (job ? isActiveJob(job) : false)
  const finished = job?.state === 'succeeded' || job?.state === 'failed' || job?.state === 'cancelled'
  const created = acceptedJob.data?.job.state === 'succeeded' ? acceptedJob.data.job.result?.instance : undefined

  async function inspect(data: FormData) {
    setReview(undefined)
    const name = String(data.get('name') ?? '')
    if (name !== name.trim()) throw new Error('Remove spaces at the beginning or end of the instance name.')
    const input: DuplicateInstanceInput = {
      name,
      memory_mb: Number(data.get('memory_mb')),
      port: Number(data.get('port')),
      rcon_port: Number(data.get('rcon_port')),
      include_worlds: data.get('include_worlds') === 'on',
      eula: data.get('eula') === 'on',
    }
    const preview = await previewOperation.run(instancePath(instanceID, '/duplicate/preview'), input)
    setReview({ input, preview })
  }

  async function createDuplicate() {
    setUnexpectedError(undefined)
    try {
      if (!review || !await confirm({
        title: `Create ${review.input.name}?`,
        body: <p>This creates a separate stopped server with new ports, a new RCON credential, and a dedicated service account. The source instance remains unchanged.</p>,
        action: 'Create duplicate',
      })) return
      const request: DuplicateInstanceApply = {
        ...review.input,
        target_id: review.preview.target_id,
        preview_hash: review.preview.preview_hash,
        confirm: true,
      }
      await operation.run(instancePath(instanceID, '/duplicate'), request)
    } catch (error) {
      if (!(error instanceof APIError)) setUnexpectedError(error instanceof Error ? error : new Error('The duplicate request could not be completed.'))
    }
  }

  return {
    review,
    busy,
    previewBusy: previewOperation.isPending,
    finished,
    unexpectedError,
    previewError: previewOperation.error,
    operationError: operation.error,
    job,
    created,
    inspect,
    resetReview() { setReview(undefined); previewOperation.reset() },
    create: createDuplicate,
  }
}

export function DuplicateInstance({ instance, user }: { instance: Instance; user: User }) {
  const allowed = canAdmin(user)
  const status = useAPI<RuntimeStatus>(instancePath(instance.id, '/status'), { interval: 5_000 })
  const workflow = useDuplicateWorkflow(instance.id)
  const stopped = status.data !== undefined &&
    (status.data.state === 'offline' || status.data.state === 'crashed') &&
    (status.data.pid ?? 0) === 0

  return <>
    <PageHeading title="Duplicate instance" description={`Create an independent copy of ${instance.name}; the source stays unchanged.`} actions={<a className="button button-secondary" href={`#/instances/${instance.id}/dashboard`}>Back to source</a>} />
    {!allowed && <ReadOnly admin />}
    <DuplicateSource instance={instance} status={status} stopped={stopped} />
    <DuplicateDetails instance={instance} allowed={allowed} stopped={stopped} busy={workflow.busy} reviewBusy={workflow.previewBusy} unexpectedError={workflow.unexpectedError} previewError={workflow.previewError} operationError={workflow.operationError} onReview={workflow.inspect} onChange={workflow.resetReview} />
    {workflow.review && <DuplicateContent review={workflow.review} disabled={!allowed || workflow.busy || workflow.finished} onCreate={() => { void workflow.create() }} />}
    {workflow.job && <JobResult job={workflow.job} />}
    {workflow.created && <Notice tone="success"><a href={`#/instances/${workflow.created.id}/dashboard`}>Open duplicate {workflow.created.name}</a></Notice>}
  </>
}
