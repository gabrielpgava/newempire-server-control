# Architecture Decision Record (ADR)

# Metadata

## ADR

ADR-0002

## Title

Recoverable Instance Archival

## Date

2026-11-13

## Author

Agent

## Status

Implemented with reservations

## Related

Intent: `intent/minecraft-panel-production-readiness.md`  
PRD: `intent/minecraft-panel-production-readiness_prd.md`  
Impact Analysis: `intent/minecraft-panel-production-readiness_impact.md`

---

# Executive Summary

Remove an instance from active administration through a tracked, recoverable archive operation. Require a verified local safety backup first, retain the same instance record and files, and restore without starting Minecraft. Permanent purge and automatic expiry remain unavailable until the owner defines a retention policy.

# Context

The lifecycle requirement includes removing instances, while the product's primary rule is to preserve worlds, player data, configuration, credentials, and backups. No retention preference was received. Permanently deleting the root or registration would risk irrecoverable loss and would require coordinated removal of service state, permissions, schedules, backups, and audit references.

# Problem

The existing instance model has no archived state. Hiding an instance only in the UI would leave API and scheduled operations able to target it; deleting the record would release its identity and ports and remove the panel's ability to restore it.

# Objectives

- Preserve the full instance record, encrypted RCON credential, root, service registration, permissions, and port reservations.
- Require a tracked and verified safety backup before changing the active state.
- Prevent new instance jobs and scheduled work while archived.
- Restore the same instance only after validating the retained root and backup, without automatically starting Minecraft.

# Constraints

- Keep the existing SQLite, Go modular-monolith, and native Linux/systemd boundaries.
- Use the existing backup, job, audit, and instance services.
- Do not set an automatic retention period or permanently purge data without an owner-defined policy.
- Keep all database changes additive and reversible.

# Options Considered

## Option A: Permanently delete after creating a backup

### Advantages

- Releases active instance registration and local storage.

### Disadvantages

- Removes the panel's direct restore path and can permanently remove worlds and service identity.
- Requires coordinated deletion of service accounts/units, permissions, schedules, jobs, backup references, and filesystem roots.
- A backup alone does not define an owner-approved retention policy or guarantee later restore.

## Option B: Move files and credentials into a separate archive store

### Advantages

- Separates archived data from active instance roots.

### Disadvantages

- Adds a second storage layout, file movement, ownership changes, and recovery journals.
- Increases failure states while moving very large worlds and service-owned files.

## Option C: Keep the instance record and root, add an archived state

### Advantages

- Preserves the existing identity, encrypted credentials, service configuration, permissions, ports, and files.
- Uses existing verified backup and job infrastructure.
- Allows active routes, automation, and queued work to be blocked without moving large data.

### Disadvantages

- Archived data continues to use disk space.
- Requires a schema migration and enforcement at API, scheduler, and job-insert boundaries.
- Does not provide permanent deletion.

---

# Decision

Use Option C. Migration `002_instance_archives.sql` adds nullable `instances.archived_at`, an index for active/archive queries, and a trigger that rejects new jobs for archived instances except the restore job. The archive backup ID is stored with instance data. Archival stops Minecraft, creates and verifies a local backup, then atomically marks the instance archived, records an audit event, and cancels queued work. Active instance queries, API routes, and automation skip archived instances. Restore validates the retained root and safety backup, clears the archive state, preserves identity and ports, and leaves Minecraft stopped.

This is an agent-selected conservative default because no retention preference was received. It is not a user-approved permanent retention policy. Archives have no automatic expiry, and permanent purge is not implemented.

# Rationale

Preserving the existing record and filesystem avoids destructive movement and maintains the strongest recovery path with the current architecture. Database enforcement closes the race where a job could be enqueued after the UI hid an archived instance. A verified backup provides an independent recovery point before the state transition.

# Expected Impacts

## Positive

- Removes archived instances from active administration without deleting local server data.
- Keeps archived ports and roots reserved, preventing accidental reuse.
- Makes archive and restore progress, failure, and audit history visible.

## Negative

- Archive storage grows until an explicit purge policy and workflow are implemented.
- Operators cannot permanently delete an instance through the panel.
- A host-level Linux/systemd archive/reboot scenario remains unverified on the macOS development host.

# Architectural Impact

`internal/database` gains one numbered migration. `internal/instances` reads and writes the archive state. `internal/jobs` is protected by a database trigger. `internal/scheduler` skips archived instances. `internal/api` owns the admin-only archive/restore job flow, and `web` exposes the archive list and actions. No new service, runtime provider, or host-control boundary is added.

# Impact on Security

Archive and restore routes require administrator permissions and CSRF protection. Archived records retain encrypted credentials, which remain excluded from JSON responses. New jobs are blocked in SQLite after archive commit; queued jobs are cancelled in the archive transaction. Restore checks the retained root and verifies the backup before reactivating the instance.

# Impact on Multi-Tenancy (when applicable)

The product is single-installation. Existing per-instance visibility remains in force for ordinary instance and job routes; archive listing and restore are administrator-only.

# Impact on Performance

Backup creation and verification run as a durable, cancellable job. Each instance remains serialized through the existing job engine. The job trigger uses an indexed instance lookup. Large archive creation consumes disk and I/O and may extend archive duration.

# Technical Debt

Permanent purge and automatic expiry are not implemented. The owner must define retention, required confirmation, and backup-removal semantics before these can be added.

# Consequences

## Short Term

Administrators can archive and restore recoverable instances; archive operations create a verified local safety backup.

## Medium Term

Operators need documented monitoring for disk use by indefinite archives.

## Long Term

Revisit retention when the owner defines a policy or measurements show archive storage is material.

# Risks

## Risk 01

Indefinite archives can exhaust local storage. Mitigation: make retained files and backup references visible, document disk monitoring, and do not introduce automatic expiry.

# Rollback Plan

Restore all archived instances through the panel before rolling back the migration. Then drop `jobs_reject_archived_instance`, drop `instances_archived`, and drop `instances.archived_at` as documented in migration 002. Do not delete archive files or instance records as part of schema rollback.

# Review Criteria

Revisit this ADR when the owner defines permanent purge or retention requirements, or when measured archive storage becomes operationally material.

# Final Decision

## Status

Approved with reservations

## Final Rationale

The archive model is implemented to preserve user data with no automatic deletion. Permanent purge remains outside this delivery because its retention policy was not specified.

# Lessons Learned

To be filled in after supported Linux/systemd archive, reboot, and restore scenarios are executed.
