# Intent — New Empire Server Control Production Readiness

## Metadata

**Title:** Establish evidence-backed production readiness for New Empire Server Control  
**Slug:** `minecraft-panel-production-readiness`  
**Date:** 2026-11-13  
**Author:** Agent  
**Status:** Approved by the requester's detailed implementation request and deployment clarification

## Executive Summary

New Empire Server Control already provides a broad web interface and backend for administering Minecraft Java/Fabric instances. The project is still in evaluation, and several critical operational behaviors have not been demonstrated through real browser, host, and Minecraft-server workflows. The request is to close verified gaps and establish an honest, evidence-backed readiness decision without risking existing worlds, credentials, or unrelated work.

## Problem

### Core Problem

Server owners and administrators need to operate multiple local Minecraft servers safely through the panel, but implemented features alone do not establish that server lifecycle, backups, restores, updates, long-running work, security boundaries, and deployment recovery behave reliably under real operating conditions.

### Symptoms

- Administrators need clear status and progress for operations that can take a long time or change server data.
- Backup and update safety must be proven against real server state, not inferred from unit tests.
- The interface has broad workflow coverage, but browser-level E2E tests are not configured.
- Deployment and recovery evidence is incomplete for a production readiness claim.
- The current Go toolchain security gate reports a vulnerability in the pinned standard library.

### Evidence

- The source audit found existing backend packages for instances, jobs, backups, files/imports, Modrinth, Fabric/runtime updates, authentication, schedules, and recovery, plus corresponding administrative UI pages.
- `.ai/context/business.md` states that the product is in evaluation and prioritizes reliability and security.
- `.ai/context/testing-standards.md` says Playwright E2E is not configured and records failing CRAP, duplication, and mutation baselines dated 2026-11-05.
- In an isolated copy of the current dirty worktree, `make test` exited 0, with 108 frontend tests, 18 script tests, 50 deployment tests of which 3 root-only cases were conditionally skipped, and Go race tests passing. This does not prove live Minecraft behavior.
- In the same isolated copy, the build portion of `make build && make security` passed, while `govulncheck` failed on GO-2026-6859 in `net/http` from Go 1.27.3. The security target stopped before npm audit.

## Business Context

New Empire Server Control is a free, self-hosted control panel for owners and administrators of Minecraft Java/Fabric servers. Reliability and security are the selected business measures; no numeric SLO has been defined.

- **Why this is important:** server worlds, player state, credentials, and operation history must remain recoverable and protected.
- **What happens today:** the panel already has instance, job, backup, mod, update, file, and administration workflows, but the project has no reproducible browser E2E suite and lacks current real-host recovery evidence.
- **What happens if nothing is done:** the product remains in evaluation and operators cannot distinguish implemented behavior from production-validated behavior.

## Objective

Enable administrators to operate multiple local Minecraft Java/Fabric servers reliably through the panel, preserve their data during maintenance and failures, and make a production readiness decision that is supported by current, reproducible evidence.

## Expected Benefits

- **Owners and administrators:** safer maintenance, clearer operation status, and evidence-backed recovery procedures.
- **Operators:** dependable server lifecycle controls and actionable job progress without needing to infer whether work is still running.
- **Viewers:** accurate, read-only visibility into instance and operation state.
- **Project maintainers:** a reproducible local verification path and truthful documentation of supported deployment boundaries.

## Impacted Users

- [x] Owner
- [x] Admin
- [x] Operator
- [x] Viewer
- [x] Self-hosted Minecraft server owners

## Impacted Modules/Systems

- [x] Go application composition and HTTP API
- [x] Instance lifecycle and runtime integration
- [x] SQLite persistence, jobs, and migrations where justified
- [x] Backups, restores, file management, and imports
- [x] Modrinth, Fabric, Minecraft, and Java workflows
- [x] Authentication, authorization, and security boundaries
- [x] React/Vite administrative interface
- [x] Native Linux/systemd deployment and local tooling
- [x] Tests, quality gates, observability, and documentation

## Current Process

The application is installed on the target server and manages Minecraft instances on that same local host. Administrators use the web interface for instance lifecycle, jobs, backups, files, mods, versions, settings, and automation. The product's intended runtime is Linux/systemd; the user clarified that the application itself is not deployed through Coolify.

## Pain Points of Current Process

- Source-level coverage and mocked UI tests do not prove that a real server can be safely backed up, updated, restored, and recovered.
- Operators do not have browser-level E2E proof for the key administrative workflows.
- The local security gate fails because the repository pins Go 1.27.3.
- Some root-ownership deployment tests are skipped on the current non-root macOS host.
- Existing operational documentation does not yet prove all recovery and deployment procedures requested.

## Expected Outcome

Administrators can manage independent local instances through the interface, understand the real state of long-running operations, and preserve recoverable server data during routine and failure scenarios. Maintainers can point to executed tests, real-surface evidence, deployment procedures, and a requirement-by-requirement readiness report. Any unsupported or untested critical capability remains explicitly unapproved.

## Constraints

### Technical

- The product is a single-installation Go modular monolith with an embedded React/Vite interface and SQLite.
- The intended runtime is Linux/systemd managing local Minecraft Java/Fabric instances.
- The project is not being changed into an application hosted by Coolify; `deploy/compose.yaml` is a development UI fixture.
- Preserve the existing domain package boundaries, database, local server data, credentials, and unrelated worktree changes.
- Any database structure change requires a versioned migration and reversible recovery plan.

### Operational

- Use disposable local data for tests; do not use production or staging data.
- Keep builds, tests, and security checks local; do not trigger cloud CI.
- Treat existing uncommitted and untracked user work as protected.

### Financial

- Do not introduce paid services or paid test environments.

### Legal

- Minecraft EULA acceptance must remain explicit. Do not imply support for server types or deployment modes that are not validated.

## Known Business Rules

- **BR001 — Preserve server data:** world, player, configuration, and credential data must not be silently lost or overwritten.
- **BR002 — Separate instances:** an operation or failure in one instance must not block or corrupt another.
- **BR003 — Honest state:** the interface and readiness report must distinguish actual success, failure, recovery, and untested behavior.
- **BR004 — Explicit approval:** destructive operations and version-changing operations must be reviewed and confirmed according to their risk.
- **BR005 — Evidence-based readiness:** missing evidence is not a pass; any unvalidated critical requirement prevents a PRODUCTION READY declaration.

## Assumptions

- The user's detailed requirements define the expected product outcome.
- The user's clarification supersedes the interpretation that the panel must run inside Coolify.
- Native host installation remains the deployment model unless the owner later changes that requirement.
- The user's retention preference was not received; this implementation uses indefinite recoverable archival as the conservative default. Permanent purge and automatic expiry are not implemented.

## Risks

### Technical Risks

- Existing security and filesystem changes in the shared worktree overlap with several requested domains.
- A Go standard-library vulnerability is present in the current toolchain pin.
- Real Minecraft and Linux/systemd E2E may not be executable on the current macOS host.

### Operational Risks

- Backup, restore, and interrupted-job recovery can cause data loss if not validated against real state.
- Root-only deployment tests are not exercised by the default non-root host run.

### Product Risks

- A report that overstates support would mislead operators into relying on unverified backup, update, or deployment behavior.

### Regression Risks

- Changes to authorization, filesystem boundaries, job concurrency, helper behavior, and server lifecycle may affect existing user data or operation safety.

## Expected Impact on Metrics

- **Reliability:** positive if multi-instance lifecycle, persistence, backups, and recovery are demonstrated under realistic failures.
- **Security:** positive if the toolchain vulnerability and any verified security gaps are corrected without weakening existing boundaries.
- No numeric service-level target is defined in business context; do not invent one.

## Success Criteria

### SC001

The requested administrative capabilities are mapped to current behavior and verified gaps; supported local-instance operations do not interfere with other instances.

### SC002

Backups and restores preserve selected world/player data and are demonstrated to recover from applicable failure paths.

### SC003

Long-running work has persisted, understandable state and safe recovery behavior across browser and backend restarts.

### SC004

Mod and runtime operations validate compatibility and integrity, preserve prior state, and have evidence of safe failure recovery.

### SC005

Administrators can complete supported operational workflows through the web interface with accurate loading, progress, confirmation, and error states.

### SC006

Local tests, build, and security checks are executed; any environment-limited tests remain explicitly NOT_TESTED rather than being represented as approved.

### SC007

`PRODUCTION_READINESS.md` covers all requested requirement areas with evidence and residual risks, and ends with PRODUCTION READY only if all critical tests and real E2E evidence pass; otherwise it ends with NOT PRODUCTION READY.

## Non-Implementation Criteria

- Do not add Coolify hosting or a Docker runtime integration based solely on the original wording; the user clarified that the panel is installed natively on the target server.
- Do not claim real Minecraft E2E, backup restore, or update rollback as passed without executing the relevant scenario.
- Do not weaken or skip tests, quality thresholds, permission checks, or recovery safeguards to obtain a green result.
- Do not modify pre-existing changes outside this Intent's scope.

## Alternatives Considered

- **Declare production ready from existing unit tests:** rejected because real browser, host, backup, and Minecraft workflows remain unverified.
- **Rewrite the existing system before auditing it:** rejected because the repository already contains substantial behavior and tests; work must target verified gaps.
- **Treat absent evidence as success:** rejected because it contradicts the user's readiness rules.

## Open Questions

The desired permanent-purge and archive-retention policy remains unanswered. This delivery retains archives indefinitely, with no automatic expiry or permanent purge, so it does not silently remove server data. Technical design and host-limited validation remain covered by the PRD, impact analysis, and review records.

## Intent Approval

- [x] The Intent describes the problem and user impact.
- [x] The objective reflects the user's explicit requested outcomes.
- [x] The native host deployment boundary reflects the user's clarification.
- [x] The scope is ready for PRD development.

## Next Step

Create `intent/minecraft-panel-production-readiness_prd.md` from this approved Intent, then complete impact analysis and reviews before implementation.
