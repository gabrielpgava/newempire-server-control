# Design

## Context

See `proposal.md` for motivation and `specs/` for observable requirements. The repository is a Go modular monolith with an embedded React/Vite interface, SQLite persistence, and a native Linux/systemd boundary for local Minecraft services. Existing packages already implement substantial instance, job, backup, mod, update, file, and authorization behavior; the worktree also contains an unrelated in-progress quality-gate remediation that must remain isolated.

## Goals / Non-Goals

**Goals:**

- Close only gaps demonstrated by the PRD, baseline evidence, or focused regression tests.
- Reuse the existing domain packages, API contracts, persisted jobs, safety previews, and recovery patterns.
- Verify behavior through local automated tests and real administrative surfaces, then report unsupported or untested host scenarios truthfully.

**Non-Goals:**

- Replacing the modular monolith or introducing a new runtime boundary.
- Hosting the panel in Coolify, controlling arbitrary Docker workloads, or adding Docker-based Minecraft instances.
- Reworking functional domains without evidence of a requirement gap.
- Altering quality thresholds or the separate `quality-gates-remediation` workstream.

## Decisions

1. **Keep changes in existing owning packages.** Instance and service behavior remains in the instance/runtime/helper domains; job state and scheduling remain in jobs/scheduler; backup, file, mod, update, authorization, and UI behavior stays with their existing domains. This follows established boundaries and avoids a cross-cutting rewrite. A new service or architectural boundary is not justified by the current requirements.

2. **Keep the native host as the runtime authority.** The installed panel continues to manage local Linux/systemd Minecraft services through the existing helper boundary. Do not add Coolify integration, Docker Socket access, host D-Bus access, or a general-purpose supervisor API. This is the user's clarified product model and the architecture review's approved scope.

3. **Preserve current persistence unless a behavior gap proves otherwise.** First test existing SQLite jobs, schedules, audit records, and recovery journals. Do not add a migration by assumption. If a required durable state cannot be represented safely, document the evidence, add an ADR, and create a numbered reversible migration with rollback and migration tests before implementing that data change.

4. **Treat each mutation as a reviewable durable operation.** Reuse existing job, preview, staging, conflict-control, and recovery mechanisms. Check permissions and instance state at backend boundaries; do not report success before verifying the resulting server or file state. Preserve worlds, credentials, and unselected files on every failure path.

5. **Keep browser automation test-only and local.** Add pinned Playwright tooling only to the frontend development/test setup. Use disposable data and a supported local Linux environment where available. Browser evidence may verify UI and same-application API workflows, but it cannot substitute for systemd or real Minecraft runtime evidence.

6. **Update only the security-relevant Go patch pin.** Select Go 1.27.4 for the toolchain pin and matching architecture context to address the verified GO-2026-6859 finding; keep the Go language directive unchanged. Re-run build and security checks with that pinned toolchain.

7. **Align delivery with the approved vertical tickets.** Implement the ten owner-approved slices in dependency order: toolchain security, browser E2E foundation, instance lifecycle, durable job recovery, backup/restore, Modrinth, runtime updates, safe file workflows, automation/dashboard, and native readiness evidence. Keep each slice small enough to test and preserve unrelated changes.

## Risks / Trade-offs

- **Existing operations may have unproven recovery gaps** → Add focused failure-injection tests before altering the owning package, and retain prior files or a verified recovery point for destructive stages.
- **The current workstation lacks Linux systemd and Java** → Run feasible unit, API, and browser scenarios locally; use an isolated supported Linux host for native E2E if available, otherwise record those cases as BLOCKED or NOT_TESTED.
- **Historical quality gates already fail** → Preserve configured thresholds and scopes, report the independent remediation blocker, and do not attribute unrelated failures to this change.
- **The shared worktree has unrelated dirty files** → Inspect status before edits, touch only paths belonging to this change, and keep validation on disposable copies where build tools may overwrite generated artifacts.
- **External metadata or downloads may be unavailable** → Test deterministic failure handling with local fixtures; do not convert a network outage into success or silently alter installed files.

## Migration Plan

1. Record current source pins, test evidence, and the applicable native-host boundary; keep existing application data and unrelated worktree changes untouched.
2. Implement the approved slices with backward-compatible data behavior wherever possible. If a schema migration becomes necessary, add and test its reversible migration and ADR before using it.
3. Run local focused tests, repository gates, browser E2E, and supported-host scenarios against disposable data; capture exact results in the readiness evidence.
4. For host deployment, retain the previous panel binary and verified data recovery point. Rollback restores the prior panel binary and, only when required by a documented migration, its compatible database state; Minecraft service and world data remain separately preserved.

