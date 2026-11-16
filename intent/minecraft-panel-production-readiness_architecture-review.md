# Architecture Review

## Metadata

**Title:** New Empire Server Control Production Readiness  
**Slug:** `minecraft-panel-production-readiness`  
**Date:** 2026-11-13  
**Author:** Agent  
**Intent:** `intent/minecraft-panel-production-readiness.md`  
**PRD:** `intent/minecraft-panel-production-readiness_prd.md`  
**Impact Analysis:** `intent/minecraft-panel-production-readiness_impact.md`

## Summary

The PRD fits the existing Go modular monolith and native Linux/systemd runtime when changes stay within their owning packages. The user clarified that the product is installed on the target host and manages local Minecraft servers; it is not hosted by Coolify. Do not add a Coolify integration, a Minecraft Docker runtime, or a host supervisor API based on the earlier interpretation.

## Correct Module/System

| Concern | Owning module |
|---|---|
| Instance identity, paths, ports, and permissions | `internal/instances`, `internal/api` |
| Process/systemd lifecycle and privileged operations | `internal/runtime`, `internal/servicehelper`, `cmd/control` |
| Job state, idempotency, and scheduling | `internal/jobs`, `internal/scheduler`, `internal/database` |
| Backup, restore, filesystem, and archives | `internal/backups`, `internal/files`, `internal/importer` |
| Modrinth and Fabric/Minecraft metadata | `internal/modrinth`, `internal/fabric` |
| Runtime/update staging and recovery | `internal/updates`, `internal/api` |
| Web administration | Existing `web/src` pages and shared API client |
| Deployment and operational procedures | `deploy`, `scripts`, README/CHANGELOG and operations docs |

Keep domain rules in their existing owning package. Preserve the same-application `/api/v1` interface and the panel's dedicated-account/privileged-helper boundary.

## Reuse

The repository already contains persistent jobs, per-instance permission checks, rooted filesystem operations, archive staging, verified backups, restore journals, Modrinth planning/transactions, Fabric metadata, runtime staging/recovery, scheduler, and pages for these workflows. Extend these implementations only where the PRD and tests prove a gap; do not replace working domains.

Selective backup profiles reuse per-instance JSON settings and the existing `backups` archive format. The manifest records normalized include/exclude paths; restore computes a path-bound preview and stages a merged tree that preserves unselected and excluded current data before using the existing journaled directory swap. This adds no schema or service boundary.

The UI has Vitest component coverage and a pinned, test-only Playwright runner for local browser E2E. The runner adds no production runtime dependency; each user-visible flow still needs real browser evidence, and mocked API fixtures do not replace backend integration tests.

## Complexity

**High.** The request spans multiple domain packages and real operational states. Split implementation into verifiable vertical slices after the Impact Analysis and Test Plan; do not attempt one cross-cutting rewrite.

## Stack and Layer Adherence

- Retain the existing Go modular-monolith composition and React/Vite UI.
- Keep authorization, path validation, conflict checks, compatibility checks, and integrity verification in backend boundaries.
- Keep the panel and each Minecraft systemd service lifecycle independent.
- Do not expose a Docker Socket, host D-Bus, or broad privileged API; Docker/Coolify hosting is not a requirement after the user's clarification.
- Use the official Go 1.27.4 patch toolchain for the GO-2026-6859 fix; do not change the Go language directive solely for this patch.
- Keep E2E tooling under frontend development dependencies; do not add a runtime dependency for tests.

## Data and Database

The initial schema stores instances, permissions, jobs, schedules, metrics, notifications, and audit history. Recoverable instance archival adds a nullable archive timestamp and a database guard against newly enqueued work after archival. Migration `002_instance_archives.sql` is additive and includes rollback SQL. ADR-0002 records the archive/restore boundary, its indefinite retention default, and the limitation that permanent purge is not implemented. The migration preserves instance rows, credentials, roots, permissions, and port reservations.

Crash-safe online-backup save coordination reuses JSON settings, durable job steps, and per-instance job claims. A marker is written before `save-off`; a recovery job re-enables saving or confirms the server stopped, while normal work remains blocked. ADR-0003 records this protocol; it adds no database table or column.

## New Dependencies

The configured pinned Playwright dependency and browser installation are test-only inputs. No new server runtime library or container-management library is justified by the clarified native-host deployment requirement.

## Technical Debt

- Browser E2E is configured for critical workflows; native Linux/systemd and real Minecraft validation remain absent.
- Historical CRAP, duplication, and mutation gate baselines fail; do not lower thresholds or silently absorb the separate `quality-gates-remediation` Intent.
- A full real Minecraft/systemd test may require a disposable Linux host not available on this macOS workstation.

## ADR Requirement

**ADR-0002 and ADR-0003 record the implemented persistence and recovery decisions.** The archive keeps the existing native host runtime boundary and does not move instance files or introduce a new service. ADR-0002 records indefinite retention; ADR-0003 records crash-safe save recovery. Permanent purge remains out of scope because no retention policy was received.

The earlier host-supervisor recommendation was read-only analysis and is superseded by the user's clarification. No supervisor/container architecture is approved or in scope.

## Architectural Checklist

- [x] Existing domain packages identified and reused.
- [x] Native local Linux/systemd boundary preserved.
- [x] No Coolify-hosted panel or Minecraft Docker runtime added.
- [x] Current schema reviewed; archive state uses a reversible migration because active-state and job-enqueue boundaries require persisted enforcement.
- [x] Test-only browser dependency justified by required E2E evidence.
- [x] Existing dirty worktree and separate quality-gate Intent preserved.

## Final Verdict

**APPROVED WITH RESERVATIONS**

The current plan follows the existing architecture. Approval is conditional on preserving the native host boundary, keeping existing user changes separate, testing in disposable environments, and creating an ADR/migration before any implementation that materially changes the persistence or runtime boundary. The repository is not production ready until the required tests and real-surface evidence pass.
