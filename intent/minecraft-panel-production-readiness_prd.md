# Product Requirements Document (PRD)

> Derived from the approved Intent. The Intent remains authoritative; implementation must preserve local server data and the user's clarified native-host deployment model.

# Metadata

## Title

New Empire Server Control Production Readiness

## Slug

`minecraft-panel-production-readiness`

## Date

2026-11-13

## Author

Agent

## Origin

Related Intent: `intent/minecraft-panel-production-readiness.md`

## Status

Approved for implementation under the user's explicit request, subject to impact analysis, architecture review, and test plan.

# Executive Summary

Audit and close verified product gaps for reliable administration of multiple local Minecraft Java/Fabric instances. Preserve the existing Go modular monolith and native Linux/systemd runtime. Prove critical behavior through local tests and the real administrative surface, and document every untested or blocked requirement in `PRODUCTION_READINESS.md`.

# Problem

The repository already contains a broad implementation, but source code and mocked tests do not prove that real server lifecycle, selective backup/restore, updates, job recovery, security, or deployment behave safely under failure. A current security scan also fails because the local repository toolchain pin is Go 1.27.3.

# Objectives

## Primary Objective

Make supported local-instance administration reliable, secure, and verifiable, then make a truthful production-readiness decision against all user-requested requirements.

## Secondary Objectives

- Close proven feature and safety gaps using existing domain packages.
- Add reproducible browser E2E setup and a focused real-surface workflow.
- Provide complete local deployment, recovery, and troubleshooting instructions.

## Non-Functional Objectives

- Preserve worlds, player records, configuration, credentials, backups, and existing worktree changes.
- Maintain least privilege, instance-scoped authorization, and recoverable state transitions.
- Keep all builds, tests, security checks, and E2E execution local.

# Scope

## In Scope

- Complete lifecycle and isolation behavior for independent local Minecraft Java/Fabric instances.
- Durable jobs, same-instance conflict prevention, restart reconciliation, progress, logs, cancellation, and history.
- Consistent selective backups and restores with safe staging, preview, pre-restore recovery point, verification, and failure recovery.
- Modrinth search, compatibility/dependency checks, integrity verification, managed/unmanaged mod protection, updates, and rollback.
- Minecraft/Fabric/Java update planning, approval, staging, safe application, startup verification, and recovery.
- Administrative dashboard and instance workflows, file operations and safe archive handling, schedules and alerts.
- Authentication, authorization, CSRF, rate limits, path isolation, dependency checks, and privileged-helper boundaries.
- Native Linux/systemd deployment validation, health/diagnostics, structured operational logs, metrics, and documentation.
- Local automated regression coverage, reproducible browser E2E tooling, isolated Minecraft E2E where the host permits it, and the evidence-based readiness report.
- Updating the Go toolchain pin and its matching architecture context to a fixed secure patch release.

## Out of Scope

- Hosting this panel inside Coolify or adding a Coolify integration. The user clarified that the panel itself is a Coolify-like product installed on the target server and manages local servers.
- A Docker runtime adapter for Minecraft instances or arbitrary Docker Engine control. The supported server runtime remains native Linux/systemd.
- Claiming Paper/Purpur, macOS/Windows lifecycle support, multi-organization tenancy, or unsupported server providers.
- Rewriting already-functional domains without a documented defect or a requirement gap.
- Changing quality-gate thresholds or narrowing their configured source/test scope.
- Modifying the separate, pre-existing `quality-gates-remediation` Intent, its tickets, or its dirty working-tree changes.
- Using production/staging data, triggering cloud CI, or modifying/committing/pushing unrelated user changes.

# Impacted Personas/Profiles

- **Owner/admin:** full instance configuration, user management, destructive restore/update approval, and readiness diagnostics.
- **Operator:** authorized server lifecycle, console, backup, and player operations for permitted instances.
- **Viewer:** read-only visibility limited to permitted instances.
- **Self-hosted server owner:** routine administration without unsafe terminal-only procedures.

# Impacted Systems/Modules

| System/module | Impact |
|---|---|
| `cmd/control/` | Composition, local service lifecycle, health, and embedded UI startup. |
| `internal/api/` | Existing HTTP routes, authorization, operations, and job feedback. |
| `internal/instances/`, `internal/runtime/`, `internal/servicehelper/` | Instance isolation and native Linux/systemd lifecycle controls. |
| `internal/jobs/`, `internal/database/` | Durable operation state, conflict control, migration only if justified, and recovery. |
| `internal/backups/`, `internal/files/`, `internal/importer/` | Consistent backup/restore, rooted file operations, archive safety. |
| `internal/modrinth/`, `internal/fabric/`, `internal/updates/` | Trusted metadata/downloads, compatibility planning, staging, and rollback. |
| `internal/auth/`, `internal/config/` | Authentication, authorization, configuration, and security boundaries. |
| `web/` | Browser workflows, job progress, errors, confirmations, and E2E setup. |
| `deploy/`, `scripts/`, docs and intent artifacts | Native installation, local verification, operations documentation, and readiness evidence. |

# Functional Requirements

## FR001 — Independent instance lifecycle

Each local instance has its own identifier, name, filesystem root, Java/runtime configuration, port allocation, resource limits, operation history, and lifecycle state. Authorized administrators can create, import/adopt, duplicate, configure, start, stop, restart, and archive/restore instances. Archiving stops the instance, creates and verifies a safety backup, removes it from active administration, and retains its registered identity, service configuration, credentials, and files so it can be restored. Permanent purge and automatic archive expiry are out of scope until an explicit retention policy is set. Duplication creates a consistent copy of the chosen server content, including worlds when selected, while assigning a new identity, credentials, service account, and conflict-free ports.

### Acceptance Criteria

- [ ] Two instances can be operated independently; an action or failure in one does not stop administration of the other.
- [ ] Duplication runs as a tracked safe operation, previews included content, and never copies a running process, instance identifier, RCON secret, or service identity.
- [ ] Duplicate identifiers, conflicting ports, invalid roots, and resource values are rejected before side effects.
- [ ] Archiving is a tracked operation that stops the selected instance, verifies a local safety backup before changing its active state, and retains its identity, paths, credentials, and content for restoration.
- [ ] Archived instances are excluded from active operations and automation; restoring one revalidates its retained root and verified archive before making it active.
- [ ] User permissions are enforced by the backend for every instance operation.

## FR002 — Durable asynchronous jobs

Long operations use persisted jobs with unique IDs, instance association, type, state, step/progress, timestamps, structured logs, result/error, retry/recovery metadata, and safe cancellation boundaries.

### Acceptance Criteria

- [ ] Required states are represented or mapped explicitly: pending, running, completed, failed, cancelled, and recovering.
- [ ] Incompatible jobs cannot mutate the same instance concurrently; independent instances remain operable.
- [ ] Backend restart reconciles interrupted jobs without blindly repeating destructive steps. An interrupted online backup persists save-coordination state before `save-off`; its recovery operation restores saving or confirms Minecraft stopped before other jobs for that instance can run.
- [ ] A queued or running backup-recovery operation is exposed as the recovering state, and administrators can retry it when automatic recovery cannot complete.
- [ ] Job status and history remain visible after the browser reconnects.

## FR003 — Consistent selective backups

Backups discover configured active worlds, dimensions, player persistence, and other recovery data from the actual instance configuration. Users can select paths and exclusions, save profiles, configure retention, and inspect backup contents and integrity.

### Acceptance Criteria

- [ ] A live backup uses a safe Minecraft save coordination strategy or a controlled stop/snapshot before copying mutable data.
- [ ] A panel restart after online `save-off` cannot leave normal writes disabled while later jobs mutate that instance; recovery is persisted, observable, and retryable.
- [ ] Only selected, normalized paths enter a selective backup; unsafe paths and links are rejected.
- [ ] Integrity metadata is verified after creation and before restore.
- [ ] The system restores any save-coordination state after success, cancellation, process restart, or failure.

## FR004 — Safe restore workflow

The restore workflow identifies the backup, previews exact files and replacements, creates a verified safety copy of current data, requires a safe server state, applies selected content, validates integrity, and exposes recovery actions.

### Acceptance Criteria

- [ ] A user can preview full or selective restore effects before confirmation.
- [ ] Restore cannot overlap an incompatible update, file mutation, or other restore.
- [ ] Failure at each journaled stage leaves enough evidence to continue or roll back without deleting worlds/player data.
- [ ] The server does not restart automatically until verification and administrator-controlled recovery rules permit it.

## FR005 — Modrinth management

Administrators can search and inspect server-side projects, plan compatible versions, resolve mandatory dependencies, install/update individually or in batches, inspect changes, disable/remove mods, and preserve manually managed or changed files.

### Acceptance Criteria

- [ ] Compatibility is checked against selected Minecraft and Fabric targets before downloads.
- [ ] Downloads are accepted only from validated sources and pass the advertised cryptographic hash check.
- [ ] Unmanaged, pinned, or locally changed JARs are not overwritten without explicit review.
- [ ] Failed apply restores the previous known files or records a recovery state requiring safe intervention.

## FR006 — Minecraft, Fabric, and Java updates

The update workflow presents available versions and requirements, identifies incompatible mods, creates a reviewable plan and safety point, applies only after approval, and verifies actual startup and logs before success.

### Acceptance Criteria

- [ ] Fabric Loader upgrades do not imply mod compatibility; each managed mod is evaluated independently.
- [ ] New files are staged and verified before replacement; configurations and world/player data are preserved.
- [ ] Failed startup is distinguished from download/apply failure and triggers the documented rollback/recovery path.
- [ ] The system never reports success solely because downloads or file replacement completed.

## FR007 — Administrative interface and operation feedback

The general dashboard and instance pages expose supported lifecycle, console, players, mods, versions, backups, files, settings, history, automation, health, and jobs with useful loading, error, success, compatibility, and destructive-confirmation states.

### Acceptance Criteria

- [ ] The general dashboard shows registered, online, and offline instances; active jobs; recent backups; available updates; and relevant alerts.
- [ ] CPU, RAM, storage, uptime, and player counts are shown only when the host/runtime reports reliable values; unavailable values are labeled.
- [ ] The interface shows actual operation progress/state and offers detailed diagnostics without requiring terminal use for routine operations.
- [ ] Admin/operator/viewer controls reflect backend permissions.
- [ ] Desktop and mobile layouts are validated in a real browser after UI changes; no blank, overlapping, or inaccessible critical controls remain.

## FR008 — Safe file and archive management

Authorized administrators can browse, upload and resume uploads, import ZIP/TAR.GZ, extract, download, rename/move/delete, edit supported text, preview overwrites, and recover prior state.

### Acceptance Criteria

- [ ] Paths are rooted per instance; traversal, unsafe links, archive bombs, collisions, and unauthorized cross-instance access fail closed.
- [ ] Interrupted uploads can resume from verified offsets without duplicating, truncating, or exposing another instance's data.
- [ ] Destructive file actions present the exact affected targets and preserve a recovery copy where required.
- [ ] A stopped/online server state is checked at the backend before mutating protected data.

## FR009 — Administrative automation

Admins can schedule backups, restarts, update checks, notifications, and retention/storage policies. Checking, downloading, and installing updates remain separate actions unless an owner explicitly enables an automated policy.

### Acceptance Criteria

- [ ] Schedules persist across panel restarts and create traceable jobs.
- [ ] Failed schedules and notifications leave useful diagnostic history.
- [ ] Retention and storage limits cannot remove the last verified recoverable data silently.

## FR010 — Security and local isolation

The backend enforces authentication, role and instance permissions, CSRF/origin validation, safe uploads, command restrictions, rate limits, secret protection, audit history, storage bounds, and least-privilege helper operations.

### Acceptance Criteria

- [ ] Path traversal, malformed uploads/archives, cross-instance access, unauthorized actions, and dangerous process/control requests are tested against backend boundaries.
- [ ] Logs and error responses do not expose passwords, tokens, session cookies, RCON secrets, or private credentials.
- [ ] The Go toolchain security pin is at a patch version verified to remediate GO-2026-6859; all security gates pass or the report records the blocker.

## FR011 — Native deployment and instance lifecycle

The supported product deployment remains native Linux/systemd on the target host. The application process lifecycle is separate from Minecraft service lifecycle; panel restart or update must not silently stop all game servers.

### Acceptance Criteria

- [ ] Installation, permissions, volumes/data paths, health checks, service restart behavior, and recovery procedures are validated on a supported Linux/systemd host.
- [ ] Existing Compose development behavior is documented accurately; no Coolify-hosted panel or Minecraft Docker-runtime support is claimed.
- [ ] Database, worlds, backups, and credentials persist safely across panel/service restarts and application updates.

## FR012 — Observability and diagnostics

Administrators can correlate operations across requests/jobs, diagnose health and storage, inspect audit history, and see meaningful errors without exposing secrets.

### Acceptance Criteria

- [ ] Health checks distinguish panel health from instance health.
- [ ] Job/operation logs identify instance, action, stage, and recovery state.
- [ ] CPU/RAM/disk/uptime/player metrics are displayed where the underlying platform provides reliable measurements; unavailable metrics are labeled rather than fabricated.

## FR013 — Operational documentation

README, CHANGELOG, architecture, native deployment, upgrade, backup/restore, API/job, and troubleshooting documents describe actual supported behavior in English.

### Acceptance Criteria

- [ ] Operators can install, upgrade, backup, restore, diagnose, and recover using documented procedures.
- [ ] Documentation clearly states native Linux/systemd support and all unsupported or unverified boundaries.

## FR014 — Production readiness matrix

`PRODUCTION_READINESS.md` records every user requirement with status, evidence, exact test/scenario, fixes, and residual risks.

### Acceptance Criteria

- [ ] All 20 requested areas have PASS, FAIL, BLOCKED, or NOT_TESTED status.
- [ ] Missing evidence is never recorded as PASS.
- [ ] The report ends with PRODUCTION READY only when all critical local gates and real E2E requirements pass; otherwise it ends with NOT PRODUCTION READY and concrete blockers.

# Non-Functional Requirements

## NFR001 — Performance

Avoid unbounded memory, disk, archive, upload, log, and job growth. Enforce configured limits and report resource pressure without blocking unrelated instance administration.

## NFR002 — Security

Default to least privilege; validate all inputs and permissions on the server; preserve secrets and existing security boundaries; use no broad privileged interface for routine panel work.

## NFR003 — Multi-Tenancy

The deployment is one installation/trust domain, not organization-multi-tenant. Existing per-instance permissions remain mandatory.

## NFR004 — Compatibility

Support the documented Linux/systemd Minecraft Java/Fabric environment. Do not imply Coolify hosting, Paper/Purpur, or macOS/Windows lifecycle support.

## NFR005 — Observability

Every durable operation has a traceable state, useful diagnostics, and a recovery result. Sensitive values are redacted.

# Business Rules

## BR001 — Preserve worlds and credentials

No backup, restore, update, migration, or file operation may silently destroy user data or existing credentials.

## BR002 — Per-instance independence

Long work or failure for one instance cannot make another instance unmanageable.

## BR003 — Safe destructive operations

Show impact and require appropriate confirmation before replacement, restore, delete, or version-changing operations.

## BR004 — Truthful completion

An operation is complete only after the actual target state is verified; a completed download or queued job is not a completed server operation.

## BR005 — Readiness requires evidence

Every critical requirement is backed by executed evidence; otherwise it is NOT_TESTED/BLOCKED and prevents a PRODUCTION READY status.

# Primary Flow

## Step 1

An authorized admin creates or imports two local Fabric instances with distinct roots, ports, Java requirements, and resource limits.

## Step 2

The admin starts both instances, installs a compatible Modrinth mod, and observes independent service/job states.

## Step 3

The admin creates a selective, integrity-verified backup of configured world/player paths, reviews its contents, and restores selected files after a safety backup.

## Step 4

The admin reviews a version/mod compatibility plan, approves an update, observes backup/staging/apply/start/verify, and receives either verified success or recoverable failure.

## Step 5

The panel is restarted during a controlled job; the job reconciles safely and the second instance remains manageable.

# Alternative Flows

## AF001 — Offline external source

If Modrinth/Fabric metadata or downloads are unavailable, preserve existing files, fail the job with an actionable error, and allow safe retry.

## AF002 — Interrupted operation

After a panel restart, reconcile the durable operation state; never blindly replay a destructive stage.

# Error Cases

## EC001 — Unsafe archive/path

Reject the operation before writing to the instance and record the reason without exposing sensitive data.

## EC002 — Failed startup after update

Keep the instance in a visible recovery state, preserve the prior runtime/world data, and require the documented rollback or intervention path.

## EC003 — Concurrent conflicting job

Reject or queue the conflicting same-instance mutation without blocking jobs on independent instances.

# UX / Interface

## Objective

Make operation and recovery state explicit so administrators do not have to infer whether the panel is still working.

## Screen Changes

Use the existing dashboard, instance pages, jobs view, and operation dialogs. Add new screens only where a required workflow has no clear existing surface.

## Messages

Use understandable summaries with access to technical diagnostics and correlated job details.

## Responsiveness / Accessibility

Validate desktop and mobile layouts in the real browser; preserve keyboard focus, labels, semantic status, and confirmation behavior.

# Integrations

## Involved Systems

Local Linux/systemd services, Minecraft Java/Fabric, official Fabric/Minecraft metadata, Modrinth, local SQLite, local filesystem, and the existing privileged helper boundary.

## Impacted APIs

The versioned same-application HTTP/JSON API under `/api/v1`; update only where a verified requirement is missing.

## Impacted Contracts

Preserve existing instance-scoped roles, job identifiers, safety previews, and local database/world compatibility.

# Data / Database

## Impacted Structures

The existing instances/jobs/schedules/metrics/audit schema was inspected. Migration 003 adds availability flags to metric samples because the existing non-null numeric columns cannot distinguish an observed zero from a systemd counter that was not set.

## New Structures

No new table is added. The `metrics` table gains `memory_available` and `cpu_available` flags; legacy rows retain their stored numeric values and default to unavailable.

## Migration

Migration `003_metric_availability.sql` adds both flags with a false default, and tests verify that version-2 metric rows and values survive the upgrade. To roll back, stop the panel, drop both flags, set `PRAGMA user_version=2`, and then start the version-2 binary.

# Technical Impact

Reuse existing domain packages and API/UI patterns. Maintain the modular monolith; architectural changes require an ADR. Preserve the pre-existing `quality-gates-remediation` workstream and all unrelated uncommitted files.

# Security

- [ ] Backend permission checks cover each instance operation.
- [ ] CSRF/origin and session protections remain effective.
- [ ] Sensitive values are redacted in UI, API, and logs.
- [ ] File, upload, archive, process, and path boundaries fail closed.
- [ ] Go toolchain and production dependencies pass the local security scan.

# Multi-Tenancy

- [x] The system has one installation trust domain, not organization-level tenants.
- [ ] Existing per-instance authorization is verified for every affected query and operation.

# Migration Strategy

## Required?

Yes. Migration `003_metric_availability.sql` is required to preserve reliable zero readings while identifying historical counters that were unavailable.

## Description

Preserve existing SQLite data and metric row IDs. The new availability flags default to false for existing rows and are set from the runtime adapter for new samples. The API returns `null` for unavailable historical memory/CPU values and preserves measured zeros.

## Rollback

Stop the panel, run the migration's `DROP COLUMN` rollback statements, set `PRAGMA user_version=2`, then restore the version-2 binary. Keep a consistent database/data restore point; do not automatically replay destructive operations.

# Test Plan

Mandatory unit, integration, security, and browser E2E scenarios are defined in `intent/minecraft-panel-production-readiness_test_plan.md`. Real Minecraft E2E is required when a supported Linux/systemd environment is available; otherwise report NOT_TESTED and do not approve readiness.

# Expected Evidence

Test/build/security logs, API HTTP response, browser action logs and desktop/mobile screenshots, isolated server lifecycle/job/backup/update/restore E2E logs, cleanup receipts, and the final readiness matrix.

# Acceptance Criteria

- [ ] Every FR has an executed positive and negative or recovery scenario.
- [ ] The full repository test suite, production build, and required local security/quality gates have evidence and no suppressed failures.
- [ ] The real browser and available supported host workflows have evidence.
- [ ] The project validation report and `PRODUCTION_READINESS.md` agree on every requirement.

# Rejection Criteria

Reject a PRODUCTION READY status if a critical feature is missing, a mandatory gate fails or is unverified, backup/restore or update recovery is not actually exercised, permissions/data isolation fail, E2E is unexecuted, or documentation misstates support.

# Known Risks

- Current worktree includes unrelated in-progress changes; do not overwrite them.
- The current macOS host lacks systemd and Java; a native Linux/systemd Minecraft E2E may require another safe local environment.
- The existing quality-gate remediation is a separate Intent and may remain a readiness blocker if its required thresholds still fail.

# Dependencies

- Resolve a safe, local Linux/systemd test environment for real Minecraft E2E.
- Run the current quality/security gates after updating the Go toolchain pin.
- Use the configured OpenSpec `spec-driven` schema for proposal/spec/design/tasks before implementation.

# Open Questions

No product question remains after the user's native-host deployment clarification. Technical implementation details are subject to the impact and architecture reviews.

# PRD Approval

- [x] Scope reflects the user's requirements and native-host clarification.
- [x] Acceptance criteria are testable and evidence-based.
- [x] Out-of-scope and support boundaries are explicit.
- [x] Ready for impact analysis and reviews.

# Next Steps

1. `$impact-analysis`
2. `$architecture-review`
3. `$business-review`
4. `$to-tickets` because delivery spans multiple safe integration slices
5. `$generate-tests`
