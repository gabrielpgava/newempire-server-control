# Proposal

## Why

The panel already has broad server-management functionality, but current code and mocked tests do not prove safe, recoverable behavior across instance lifecycle, jobs, backups, updates, security, and native deployment. Close verified gaps and exercise the real administrative workflows so the project can make an evidence-based production-readiness decision without risking existing server data.

## What Changes

- Complete and verify independent administration of local Minecraft Java/Fabric instances, including durable operation tracking and recovery.
- Make backup, restore, Modrinth, runtime-update, and file-management workflows consistent, reviewable, and recoverable.
- Improve the operator dashboard, automation, access boundaries, diagnostics, and native Linux/systemd operations documentation where requirements are unmet.
- Repair the pinned Go toolchain security finding and add focused regression and browser end-to-end coverage.
- Publish a requirement-by-requirement readiness matrix that records evidence and names untested or blocked areas.
- Preserve the existing Go modular monolith, SQLite data, worlds, credentials, and native host-managed server runtime.
- **BREAKING**: None intended.

## Capabilities

### New Capabilities

- `instance-lifecycle`: Independent local instance identity, configuration, and lifecycle operations.
- `durable-jobs`: Persisted asynchronous operations, conflict control, progress, cancellation, and restart recovery.
- `backup-restore`: Consistent selective backups and previewed, verified, recoverable restores.
- `modrinth-management`: Compatible Modrinth discovery and safe, integrity-checked mod changes.
- `runtime-updates`: Planned, staged, verified, and recoverable Minecraft, Fabric, and Java updates.
- `admin-console`: Dashboard, operator workflows, operation feedback, and controlled administrative automation.
- `safe-file-management`: Instance-rooted file and archive operations with validation and recovery.
- `local-security`: Authentication, authorization, request protections, secret handling, and instance isolation.
- `host-operations`: Native deployment, health, diagnostics, operational logs, and support documentation.

### Modified Capabilities

None. The project has no existing OpenSpec capability specifications.

## Impact

Expected code areas include `cmd/control/`, `internal/api/`, `internal/instances/`, `internal/runtime/`, `internal/servicehelper/`, `internal/jobs/`, `internal/database/`, `internal/backups/`, `internal/files/`, `internal/modrinth/`, `internal/fabric/`, `internal/updates/`, `internal/auth/`, `internal/config/`, `web/`, `deploy/`, and `scripts/`. Verification and operator evidence will affect focused tests, browser E2E setup, deployment and troubleshooting documentation, and `PRODUCTION_READINESS.md`. Update the Go toolchain pin and its matching architecture context to a security-fixed patch release.

The supported deployment remains this panel installed on a Linux host and managing local Minecraft services through the existing native runtime boundary. Hosting the panel in Coolify and adding Docker-based Minecraft runtime management are out of scope.
