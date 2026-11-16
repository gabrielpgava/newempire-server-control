# Architecture Decision Record (ADR)

# Metadata

## ADR

ADR-0003

## Title

Durable Online Backup Save Recovery

## Date

2026-11-13

## Author

Agent

## Status

Proposed

## Related

Intent: `intent/minecraft-panel-production-readiness.md`  
PRD: `intent/minecraft-panel-production-readiness_prd.md`  
Impact Analysis: `intent/minecraft-panel-production-readiness_impact.md`

---

# Executive Summary

Persist the online-backup save-suspension marker before issuing Minecraft `save-off`. After a panel restart, queue a dedicated recovery job and block other work for that instance until saving is restored or the process is confirmed stopped.

# Context

Online backups coordinate Minecraft writes with `save-off`, `save-all flush`, file capture, and `save-on`. The current implementation uses a deferred `save-on` only; a process crash bypasses it. Existing SQLite settings and durable jobs can represent a pending recovery without a new table.

# Problem

If the panel crashes after `save-off` while Minecraft continues running, the server can remain with world saving disabled. The interrupted backup job alone does not record that Minecraft's process-level save state requires repair, and later jobs can otherwise be claimed for the instance.

# Objectives

- Persist the recovery marker before attempting to suspend saves.
- Re-enable saves or confirm the server process stopped after restart.
- Block new and queued work for that instance until recovery completes.
- Expose recovery progress, failure, retry, and completion through the durable job UI.
- Preserve other instances' ability to operate independently.

# Constraints

- Keep all operations in the existing Go application, SQLite settings/jobs, and authenticated API.
- Do not expose `save-on` through arbitrary console commands.
- Do not blindly repeat the interrupted backup or copy world data during save recovery.
- Use the existing per-instance job lock and preserve normal retry/cancellation rules.

# Options Considered

## Option A: Keep the deferred cleanup only

### Advantages

- No persistent state or new recovery workflow.

### Disadvantages

- Cleanup does not run after process termination, so saving may remain disabled.
- The job state cannot tell the operator why future mutations must stop.

## Option B: Stop Minecraft before every backup

### Advantages

- Avoids process-level save suspension for the backup.

### Disadvantages

- Changes the online-backup behavior and creates unnecessary downtime for supported saves.
- Does not address future operations that require process-level coordination.

## Option C: Persist a save-suspension marker and recover through a dedicated job

### Advantages

- Reuses settings, durable jobs, job steps, and instance serialization.
- Survives panel process crashes without copying or reapplying data.
- Can block only the affected instance while other jobs continue.

### Disadvantages

- Adds a recovery job kind, a job-claim guard, API/UI actions, and operator-visible failure states.
- A failed `save-on` attempt intentionally blocks later work until recovery succeeds.

---

# Decision

Use Option C. Store `backup-save-off:<instanceID>` with the interrupted backup job identifier before sending `save-off`. Register `backup_save_reconcile` as an idempotent recovery operation. On startup, queue recovery for every marker. The job checks runtime state, sends authenticated `save-on` if Minecraft is still running, or clears the marker only after confirming the process is stopped. Job claiming and API enqueue paths block other operations for that instance while the marker exists. An administrator can retry recovery from the Backups page if automatic recovery fails.

Expose queued/running `backup_save_reconcile` work as `recovering` in the API/UI. The stored job enum remains compatible: queued/running recovery work maps to the recovering display state; the interrupted backup remains interrupted or failed with its recovery outcome recorded.

# Rationale

The marker is committed before the external command, which closes the crash window between Minecraft `save-off` and cleanup. The existing SQLite settings table stores the marker; the job engine's per-instance lock plus a marker-aware claim condition prevents concurrent mutation. A dedicated job makes recovery visible and retryable while avoiding a new service or schema.

# Expected Impacts

## Positive

- Panel crashes no longer silently leave online-backup saves disabled while queued work resumes.
- Recovery is limited to the affected instance; independent instances remain schedulable.
- The interrupted backup is not replayed; only the idempotent `save-on` recovery step runs.

## Negative

- A stale or unparseable marker blocks that instance's work until an administrator resolves it.
- A recovery job may require RCON readiness; if unavailable, the marker remains and the UI exposes the failure.

# Architectural Impact

`internal/api` persists and reconciles the marker. `internal/jobs` excludes marked instances from normal claims. `internal/scheduler` skips marked instances. `web` shows a recovery action and maps active recovery jobs to the recovering display state. The existing SQLite schema is unchanged; marker state uses the settings table.

# Impact on Security

Recovery uses the registered instance's RCON secret through the existing runtime command adapter. The UI route is administrator-only and uses the existing authenticated session, origin, and CSRF protections. The marker stores an opaque job identifier, not a credential.

# Impact on Multi-Tenancy (when applicable)

The product is single-installation. Per-instance job gating prevents cross-instance interference.

# Impact on Performance

The marker lookup adds a small per-instance check to job claims and scheduling. Save recovery is one short tracked job, while backup I/O remains in the original operation.

# Technical Debt

The recovery job records that `save-on` completed but does not resume the interrupted backup. Operators must request a new backup, avoiding blind repetition of large data operations.

# Consequences

## Short Term

Panel startup queues recovery before ordinary instance jobs can run; an affected instance remains blocked until saving is safe.

## Medium Term

Recovery failure and status become visible in job history and the Backups page.

## Long Term

Revisit only if Minecraft exposes a reliable external saving-state query or a supported snapshot mechanism that replaces `save-off` coordination.

# Risks

## Risk 01

The panel may be unable to reach RCON after restart. Mitigation: keep the marker, block work for that instance, report the error, and expose an administrator retry; never clear the marker on a failed command.

# Rollback Plan

Before removing the recovery code, inspect and resolve every `backup-save-off:<instanceID>` marker by re-enabling saves or confirming the server is stopped. Keep interrupted-job history. Remove marker checks only after no pending markers remain; no schema rollback is needed.

# Review Criteria

Revisit after a forced panel-kill test on a supported Linux/systemd host proves the marker and recovery job behavior, or if a different Minecraft save-coordination contract becomes available.

# Final Decision

## Status

Approved with reservations

## Final Rationale

The persistence and per-instance blocking design closes a concrete world-data safety gap. Its Linux/systemd crash-recovery scenario remains to be executed on a supported disposable host.

# Lessons Learned

To be filled in after the supported-host crash-recovery scenario is executed.
