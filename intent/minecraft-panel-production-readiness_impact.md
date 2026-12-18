# Impact Analysis Report

# Metadata

## Title

New Empire Server Control Production Readiness

## Slug

`minecraft-panel-production-readiness`

## Date

2026-11-13

## Author

Agent

## Intent

`intent/minecraft-panel-production-readiness.md`

## PRD

`intent/minecraft-panel-production-readiness_prd.md`

# Executive Summary

The delivery spans nearly every existing product domain because it audits and validates a broad local Minecraft administration panel. The codebase already has substantial instance, jobs, backup, mod, update, security, and UI capabilities; implementation should target only proven gaps. The user clarified that this is a native host-installed Minecraft control plane, not an application deployed through Coolify. The current shared worktree contains a separate in-progress quality-gate remediation; its modified files and artifacts must remain untouched by this Intent.

The baseline `make test` passed in an isolated copy; three root-only deployment tests were skipped on the non-root host and then independently passed in a disposable Linux container using a private mode-0700 temporary root. The baseline production build passed. `make security` failed with GO-2026-6859 on Go 1.27.3; the same build/security command passed in an isolated snapshot with Go 1.27.4 selected through `GOTOOLCHAIN`, so the source pin still needs a scoped update and retest.

# Estimated Complexity

## Technical

* Very High

## Business

* High

## Operational

* High

# Impacted Systems/Modules

| System/Module | Impact |
|---|---|
| `cmd/control/` | Yes — composition, local panel lifecycle, health, and embedded UI. |
| `internal/api/` | Yes — permissions, request validation, jobs, files, backups, updates, and operation feedback. |
| `internal/instances/`, `internal/runtime/`, `internal/servicehelper/` | Yes — native host instance isolation, process/service control, helper boundaries. |
| `internal/jobs/`, `internal/scheduler/` | Yes — durable job reconciliation, concurrency, automation, and progress. |
| `internal/database/` | Yes — migration 003 records whether systemd memory and CPU counters were actually available. |
| `internal/backups/`, `internal/files/`, `internal/importer/` | Yes — selective backup/restore, rooted filesystem access, upload/archive handling. |
| `internal/modrinth/`, `internal/fabric/`, `internal/updates/` | Yes — metadata, compatibility, integrity, staging, and recovery. |
| `internal/auth/`, `internal/config/` | Yes — roles, sessions, CSRF, configuration, and source credential boundaries. |
| `web/` | Yes — operation feedback, workflows, responsive browser QA, and E2E setup. |
| `deploy/`, `scripts/`, Makefile | Yes — native installer/runtime verification, security/build/test gates, E2E support. |
| `README.md`, `CHANGELOG.md`, architecture/operations docs | Yes — supported claims, recovery procedures, diagnostics, and readiness evidence. |
| `intent/`, `docs/adr/`, `openspec/`, `.scratch/` | Yes — isolated governance artifacts, ADR if a material decision emerges, and vertical tickets. |

# Impact per System/Module

## Backend and local runtime

### Impacted Components

`cmd/control`, `internal/api`, `internal/instances`, `internal/runtime`, and `internal/servicehelper` own local lifecycle, authorization, host boundaries, and status. Current deployment is Linux/systemd; no Coolify-hosted panel or Minecraft Docker runtime is in scope.

### Impacted APIs/Contracts

The same-application `/api/v1` API already includes instance, job, backup, file, Modrinth, runtime, update, and schedule operations. New routes or payload changes must preserve instance-scoped role checks, CSRF/origin handling, and current local state compatibility.

### Risk

* High — the service helper and file operations are security-sensitive; a regression could affect the host or server data. Implement only justified gaps and keep all test work in disposable data.

## Jobs, scheduling, and database

### Impacted Components

`internal/jobs`, `internal/scheduler`, `internal/api/automation.go`, and `internal/database`.

### Impacted APIs/Contracts

Jobs and schedules are persisted in SQLite. Existing same-instance work exclusion and interrupted-job marking provide a base, but full reconciliation and any new backup-profile or recovery metadata must be checked against the actual schema before changing it.

### Risk

* High — concurrency or restart recovery defects can duplicate a destructive action or leave an instance in an unknown state.

## Backups, restores, files, and imports

### Impacted Components

`internal/backups`, `internal/files`, `internal/importer`, their API handlers, and the corresponding web pages.

### Impacted APIs/Contracts

Existing preview, verification, staging, and recovery patterns should be reused. Changes must preserve normalized per-instance paths and do not broaden access to arbitrary host directories.

### Risk

* Critical — incorrect live-save coordination, path handling, or restore recovery can corrupt worlds and player data.

## Mod and runtime updates

### Impacted Components

`internal/modrinth`, `internal/fabric`, `internal/updates`, runtime APIs, and UI planning/apply flows.

### Impacted APIs/Contracts

Official metadata and Modrinth downloads must remain validated. Plans and confirmations must identify compatibility, integrity, prior state, and the exact files that would change.

### Risk

* High — a bad mod/runtime update can prevent startup or affect worlds; never equate a completed download with a healthy server.

## Authentication and security

### Impacted Components

`internal/auth`, API middleware/routes, `internal/servicehelper`, upload/archive validation, logging, and deployment helper configuration.

### Impacted APIs/Contracts

Preserve owner/admin/operator/viewer roles, instance-scoped access, session revocation, CSRF/origin enforcement, and secret redaction. The product is one trust domain, not organization-multi-tenant.

### Risk

* Critical — authorization, path, or privileged-helper regressions could expose credentials, host files, or server controls.

## Frontend and browser workflow

### Impacted Components

`web/src`, Vite/Vitest configuration, package scripts/lockfile, and embedded assets.

### Impacted APIs/Contracts

The existing UI uses same-origin `/api/v1`, cookies, CSRF for mutations, and job polling/event invalidation. Any visible change needs browser evidence; component mocks are not proof of a real backend workflow.

### Risk

* High — a pinned local Playwright runner now covers setup and archive/restore workflows; selective profile/restore browser coverage is being added. Mocked browser requests do not replace backend integration or supported-host evidence.

## Deployment and diagnostics

### Impacted Components

`deploy/systemd`, the native installer, `deploy/compose.yaml`, Makefile targets, and operator documentation.

### Impacted APIs/Contracts

The supported product is installed on the target Linux host and manages local systemd services. Existing Compose is a development UI fixture. The application container/Coolify deployment interpretation was explicitly withdrawn by the user.

### Risk

* High — the current workstation is macOS without systemd or Java; Linux host acceptance and real Minecraft E2E need a purpose-built local environment.

## Documentation and readiness artifacts

### Impacted Components

README, CHANGELOG, architecture/deployment/backup/troubleshooting docs, `CONTEXT.md` terminology, `PRODUCTION_READINESS.md`, Intent/PRD/impact/test/review/validation records, and OpenSpec change artifacts.

### Risk

* Medium — inaccurate support claims or duplicated conflicting sources of truth can mislead operators.

# Impact on Data / Database

## Impacted Structures

The baseline schema has one initial migration with users, sessions, instances, instance permissions, jobs, schedules, metrics, notifications, and audit records. Recoverable instance archival requires a reversible schema addition: migration `002_instance_archives.sql` adds nullable `instances.archived_at`, an index, and an insert trigger that prevents new jobs for archived instances except the admin restore job. The archive backup ID remains in the instance JSON record. See ADR-0002.

## New Structures

The `archived_at` column distinguishes active records from retained records without moving or deleting instance roots. The backup ID in instance data identifies the verified local safety copy. The trigger closes the enqueue race after archival; queued work is cancelled in the same transaction that changes archive state.

Online-backup save coordination reuses JSON recovery markers in the existing `settings` table and the durable job engine. A marker is committed before `save-off`; startup queues a recovery job, and claim logic blocks other work for that instance until recovery completes. No additional table or column is required.

Named selective-backup profiles are stored per instance as JSON in `settings`; each queued backup receives an immutable normalized include/exclude selection, and the checksummed archive manifest records it. Selective restore previews the exact add/replace/remove path set, binds confirmation to a preview hash, merges selected backup data with retained unselected current files in staging, preserves current panel-managed ports and RCON credentials when restoring `server.properties`, verifies the resulting tree, then uses the existing journaled directory swap. No additional table or column is required.

Migration `003_metric_availability.sql` adds `memory_available` and `cpu_available` flags to metric samples. Existing numeric readings and row identities are preserved; legacy samples default to unavailable because their zero values cannot prove whether systemd reported a counter. New samples persist the runtime availability flags, and the metrics API returns `null` for unavailable values while keeping measured zero values numeric. Rollback requires stopping the panel, dropping the two columns, setting `PRAGMA user_version=2`, and then starting the version-2 binary.

## Required Indexes

The `instances_archived` index supports active/archive queries. Migration 003 adds no index. Rollback of migration 002 still requires restoring all archived instances before dropping the archive column.

## Data Volume

Worlds and backup archives can be large. All copy, restore, upload, retention, and staging work must be bounded and isolated from unrelated instances.

## Risk

* High — schema and job-trigger changes affect existing local SQLite files and operation gating. Mitigate with additive numbered migrations, rollback instructions, preserved row identities/secrets, and tests for upgrade, archive, restore, rejected job insertion, and legacy metrics.

# Impact on Multi-Tenancy

- [x] The product is single-installation, not organization-multi-tenant.
- [ ] Existing per-instance visibility and action permissions must be verified for every changed endpoint/query.
- [ ] No job, backup, file, or metric may cross an instance authorization boundary.

# Impact on Security

- [ ] Review authentication and session behavior.
- [ ] Review backend authorization for owner/admin/operator/viewer actions and instance grants.
- [ ] Review CSRF/origin and mutation protections.
- [ ] Review rooted file operations, archive handling, uploads, and links.
- [ ] Review secret exposure in errors, logs, browser responses, and backups.
- [ ] Correct the Go toolchain pin from 1.27.3 to the verified fixed patch 1.27.4 and rerun `make security`.
- [ ] Preserve the restricted host helper boundary and native service-account model.

# Impact on Performance

Backups, archive processing, downloads, scans, and updates can consume disk, memory, CPU, and network. Keep them as tracked jobs with limits and per-instance exclusion; verify that an operation on one instance does not block the others.

## Risk

* Medium/High — the request expands large-file operations and dashboard metrics. Measure resource use where a reliable local test is available; do not invent metrics.

# Impact on Integrations

- Modrinth API search/version/download behavior already exists; verify compatibility and content integrity with tests and a real workflow.
- Fabric/Minecraft metadata and Java compatibility are external prerequisites; handle offline/unavailable sources without replacing current files.
- Linux/systemd and the restricted helper are core local integrations; no Coolify or Docker control-plane integration is to be added.

# Operational Impact

The project owner gains a reproducible local test/build/security/E2E path and operator instructions. Native Linux installation, recovery, and host-level validation remain necessary; the macOS development host cannot establish production runtime support by itself.

# Impact on Customer / User

- Owners/admins gain better safety and visibility for maintenance and recovery.
- Operators benefit from durable job state and clear failure/recovery actions.
- Viewers retain read-only scope.
- Existing users face possible confirmation/progress behavior changes, so destructive workflows require browser regression tests.

# Impact on Metrics

- **Reliability:** expected positive if independent lifecycle, backup/restore, update recovery, and job reconciliation are verified.
- **Security:** expected positive after the Go patch update and current authorization/filesystem/security-gate evidence.
- No numerical target is available in the official business context.

# Identified Risks

## Risk 01 — Existing dirty worktree overlap

### Description

The shared `main` worktree contains 29 modified tracked files and an untracked quality-gate remediation Intent that overlaps backend/security/filesystem areas.

### Likelihood

High

### Impact

High

### Mitigation

Preserve all existing changes, do not overwrite or reuse the other Intent, inspect status before edits, and keep this delivery's changes on paths/hunks that can be safely separated.

## Risk 02 — Go standard-library vulnerability

### Description

The current repository pin uses Go 1.27.3; baseline `make security` failed on GO-2026-6859.

### Likelihood

Confirmed

### Impact

High

### Mitigation

Update `.go-version` and its matching architecture context to Go 1.27.4. A disposable snapshot run with `GOTOOLCHAIN=go1.27.4` passed the build/security target, but the repository pin and final local gates still need updating and re-execution.

## Risk 03 — Root-only installer tests

### Description

The non-root macOS baseline conditionally skipped three tests that require ownership changes. A first isolated-container attempt failed because its temporary root was `/tmp`, which the installer correctly rejects as world-writable; all three tests then passed with a private mode-0700 temporary root.

### Likelihood

Confirmed

### Impact

Medium/High

### Mitigation

Retain the passing evidence and rerun these fixtures after any relevant installer/security change in the same non-privileged, network-disabled environment with a dedicated mode-0700 tmpfs parent and read-only source mount.

## Risk 04 — Real Linux/systemd and Minecraft E2E unavailable on host

### Description

The current host is macOS with no Java/systemd. The product's native runtime cannot be validated directly here.

### Likelihood

Confirmed

### Impact

Critical

### Mitigation

Use a controlled local Linux/systemd test environment only if it can be created without exposing host privileges; otherwise record the real Minecraft E2E as NOT_TESTED and finish with NOT PRODUCTION READY.

## Risk 05 — Selective live backup and restore consistency

### Description

Source tests do not prove live player-data consistency or recovery after an abrupt Linux/systemd failure during restore. Selected paths, exclusions, profile persistence, exact restore effects, stale-preview rejection, verified pre-restore backups, and merged-tree staging now have local package/API coverage.

### Likelihood

Medium

### Impact

Critical

### Mitigation

Keep path validation, immutable job selections, save coordination, and journaled whole-tree swaps enforced by the backend; exercise them on disposable worlds and preserve save-coordination state across cancellation and restart. Record the supported-host restore interruption as NOT_TESTED until it runs on Linux/systemd.

## Risk 06 — Existing quality-gate remediation is separate

### Description

Historical CRAP, duplication, and mutation gates fail, and the separate uncommitted quality remediation workstream must not be mixed into this Intent.

### Likelihood

Confirmed

### Impact

High

### Mitigation

Run current gates in the isolated snapshot; report their actual result. Do not weaken thresholds or modify the other Intent. A remaining mandatory gate failure blocks a production-ready conclusion.

# Potential Regressions

## PR001

Changing lifecycle or job recovery may stop or duplicate server operations. Test per-instance exclusion and restart reconciliation.

## PR002

Backup/restore/file changes may corrupt, omit, or overwrite worlds/player/configuration data. Verify exact paths and hashes on disposable fixtures.

## PR003

Mod/runtime updates may replace unmanaged files or leave a server unable to start. Verify compatibility, staging, retained versions, and rollback.

## PR004

Frontend changes may regress authorization, confirmations, status, keyboard focus, or mobile layout. Run component tests plus real browser QA.

## PR005

Changing toolchain/security dependencies may invalidate existing builds or quality reports. Run the full local suite and security scan with the pinned Go version.

# Rollback Strategy

- Keep every existing user change and generated artifact out of destructive cleanup.
- For code/config changes, retain a reviewable diff and reverse only changes created by this Intent.
- For SQLite changes, use a numbered reversible migration and test it against disposable copies.
- For server runtime updates, preserve prior files and a verified safety backup; do not automatically roll back world data.
- If real backup, restore, update, or recovery behavior is unsafe, stop the affected operation, retain logs/checkpoints, and mark the readiness criterion FAIL/BLOCKED.

# Test Strategy

## Unit

Test lifecycle validation, job state transitions/idempotency/conflicts, path and archive safety, integrity checks, compatibility rules, and rollback decisions.

## Integration

Test API authorization and durable SQLite behavior, staged filesystem changes, backup/restore journals, and external-client validation with isolated fixtures.

## E2E

Set up the project-required Playwright runner as a separate verification task. Run the real web application through the browser. A real Minecraft/systemd E2E must use disposable local host state and is mandatory for production readiness when a safe environment is available.

# Final Assessment

## Recommendation

* Implement with adjustments

## Rationale

The product already has substantial functionality, so a full rewrite is unnecessary. The work must close only verified gaps, resolve the Go toolchain vulnerability, keep the native host runtime boundary, preserve the separate quality-remediation work, and classify unexecuted real-server E2E honestly.

## Next Step

Execute the architecture and business reviews, create a focused test plan and OpenSpec proposal, and define dependency-ordered tickets before implementation.
