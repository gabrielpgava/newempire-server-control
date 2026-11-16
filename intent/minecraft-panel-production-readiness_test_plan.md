# Test Plan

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

## Impact Analysis

`intent/minecraft-panel-production-readiness_impact.md`

# Summary

Prove existing and changed instance administration, job recovery, backup/restore safety, mod/runtime update integrity, browser behavior, native deployment, and report accuracy using disposable data. A green unit suite does not pass the real-browser or real-Minecraft E2E scenarios. Missing critical evidence remains BLOCKED or NOT_TESTED.

# Coverage Matrix

| FR | Happy path | Alternative scenario | Error/recovery scenario | Expected evidence |
|---|---|---|---|---|
| FR001 | TC001 create/manage, archive, and restore independent instances | TC001 import/adopt/duplicate reviewed source | TC001 archive backup failure, restore backup failure, port/root/process conflict, authorization | Go test log, verified backup, browser action log/screenshots |
| FR002 | TC002 long operation completes with durable progress | TC002 browser disconnect/reconnect | TC002 panel restart during operation without unsafe replay; queued/running save recovery is shown as recovering | Go test log, job history, E2E log |
| FR003 | TC003 configured world/player paths back up selectively | TC003 exclusions/profile/retention | TC003 failed save coordination restores save state after a panel restart | Go test log, backup manifest/hash |
| FR004 | TC004 preview and restore selected paths | TC004 full restore | TC004 interrupted restore reconciles without data loss | Go test log, pre-restore hash, recovery record |
| FR005 | TC005 search and install compatible managed mod | TC005 dependency or batch update | TC005 reject unmanaged/altered JAR and recover failed apply | Go/Vitest logs, before/after hashes |
| FR006 | TC006 review and apply compatible runtime update | TC006 Minecraft or Fabric-only change | TC006 failed startup/log verification triggers rollback | Go test log, runtime plan and recovery evidence |
| FR007 | TC007 setup/login and authenticated first-instance view | TC007 desktop/mobile layout | TC007 unavailable Java shows actionable error and disables creation | Browser action log, screenshots, console output |
| FR008 | TC008 upload/browse/edit/export | TC008 ZIP/TAR.GZ import | TC008 traversal, symlink, collision, oversize, interrupted upload | Go/Vitest logs, archive fixture results |
| FR009 | TC009 schedule and run backup/restart/update check | TC009 timezone/retention policy | TC009 schedule failure/notification retry | Go test log and browser job history |
| FR010 | TC010 owner/operator/viewer allowed actions | TC010 instance-scoped permission boundaries | TC010 CSRF, IDOR, unsafe archive/path and secret redaction | Go test/security logs |
| FR011 | TC011 native Linux/systemd install and independent lifecycle | TC011 panel restart while Minecraft remains running | TC011 service startup/recovery failure is visible | Disposable host/container log and service state |
| FR012 | TC012 health, audit, metrics, and job diagnostics | TC012 missing metrics labeled unavailable | TC012 operation failure correlates with job/audit logs | HTTP response, logs, audit/job records |
| FR013 | TC013 install/update/backup/troubleshooting instructions | TC013 unsupported boundary is explicit | TC013 documented command/config is reproducible | Documentation review and executed commands |
| FR014 | TC014 readiness matrix matches evidence | TC014 partial scope is represented | TC014 any failed/untested critical criterion ends NOT PRODUCTION READY | Final report and evidence links |

# Unit Tests

Every added or changed business rule must have a test at its owning package. Relevant package-level commands, run from the repository root or a disposable snapshot:

## TC001 — Instance isolation and creation validation

**Validated rule:** distinct instance roots, IDs, ports, permissions, and lifecycle state; archived instances require a verified safety backup and cannot receive active or scheduled work.

**Input:** existing instance tests plus duplicate IDs, conflicting ports/roots, independent instance actions, archive with running/offline state, failed backup, failed archive verification on restore, queued work, due schedules, and viewer access.

**Expected result:** invalid conflicts fail before side effects; instance B remains manageable after instance A fails; archive state commits only after backup verification, queued jobs are cancelled, scheduled work is skipped, retained identity/data remain available for restore, and restored Minecraft stays stopped.

**Commands:** `GOTOOLCHAIN=go1.27.4 go test -race -count=1 -timeout=5m ./internal/api ./internal/instances`; in the disposable web snapshot, `./node_modules/.bin/vitest run ./src/test/archives.test.tsx`; and `npm run test:e2e`.

**Browser workflow:** `web/e2e/instance-archive.pw.ts` covers explicit archive confirmation, the retained safety-backup reference, restore confirmation, desktop/wide/true-mobile/narrow reflow, and a mobile end-of-page capture when vertical scrolling exists. Its API fixtures validate the real rendered UI; archive backend behavior is verified through the Go API integration tests.

## TC002 — Job state, conflict, and restart recovery

**Validated rule:** durable jobs serialize incompatible same-instance work, allow independent instances to continue, expose recovery state, and reconcile interrupted online-backup save state without blind replay.

**Input:** same-instance and cross-instance operation pairs; panel restart after online `save-off`; recovery command success/failure; restart at safe and applying stages.

**Expected result:** one conflicting mutation is rejected/serialized; independent-instance jobs continue; an interrupted online backup is persisted before `save-off`, recovery restores saving or confirms the server stopped, other jobs for that instance stay blocked until then, and the recovery operation remains visible after reconnect.

**Command:** `go test -race -count=1 -timeout=5m ./internal/jobs ./internal/api ./internal/scheduler`

## TC003 — Backup consistency and integrity

**Validated rule:** selected configured paths are captured and verified; live save state is restored after success/failure/cancellation and panel restart.

**Input:** discovered active worlds, dimensions, player-persistence paths, instance recovery files, saved include/exclude profiles, tampered manifests, and interrupted save coordination.

**Expected result:** only normalized selected paths and required parent directories enter the manifest; profiles persist per instance; integrity mismatch fails closed; retention remains configurable; and save state is restored.

**Command:** `go test -race -count=1 -timeout=5m ./internal/backups ./internal/api`

## TC004 — Restore preflight and recovery

**Validated rule:** preview precedes replacement; a verified pre-restore safety copy exists; interrupted stages remain recoverable.

**Input:** full/selective restore, selected `server.properties`, changed current path set after preview, remote/offline CLI restore hash, malicious path/link, failed safety backup, interrupted swap, and interrupted post-swap runtime reconciliation.

**Expected result:** added/replaced/removed paths are reviewed and bound to confirmation; both CLI modes require the exact `preview_hash` returned by the current preview; stale path previews fail before commit; selective restores preserve unselected/excluded data; panel-managed ports and RCON credentials remain current; a full verified safety backup exists; and a committed merged tree can be reconciled without reverting unselected files or runtime metadata.

**Command:** `go test -race -count=1 -timeout=5m ./internal/backups ./internal/api ./internal/files ./internal/importer ./cmd/control`

## TC005 — Modrinth and file transaction integrity

**Validated rule:** version compatibility, dependency resolution, URL/source validation, content hashes, unmanaged-file protection, and compensating rollback.

**Input:** compatible/incompatible versions, required dependency, changed unmanaged JAR, bad hash, unsafe URL, interrupted apply.

**Expected result:** plan blocks incompatible content; hashes are checked; unmanaged files remain unchanged; failed apply preserves prior state.

**Command:** `go test -race -count=1 -timeout=5m ./internal/modrinth ./internal/api`

## TC006 — Minecraft/Fabric/Java update recovery

**Validated rule:** reviewed plan hash and compatibility checks gate staged apply; startup is verified; rollback preserves world/configuration.

**Input:** valid metadata, bad artifact hash, unmet Java minimum, mod incompatibility, failed service start, interrupted update, and an instance kept offline during apply.

**Expected result:** no change before approval; unsafe versions block; offline updates remain recovering until an explicit verified start or rollback; failed startup preserves the prior runtime and instance data.

**Command:** `go test -race -count=1 -timeout=5m ./internal/fabric ./internal/updates ./internal/api`

## TC007 — Authentication and instance authorization

**Validated rule:** session, CSRF/origin, role, and per-instance boundaries are enforced by the backend.

**Input:** owner/admin/operator/viewer against permitted and unpermitted instance IDs; stale/invalid CSRF; session revocation.

**Expected result:** unauthorized calls fail with the expected status, no cross-instance data is returned, and secrets do not appear in errors/logs.

**Command:** `go test -race -count=1 -timeout=5m ./internal/auth ./internal/api`

## TC008 — File/archive safety and resumable upload

**Validated rule:** rooted paths, upload ownership, archive limits, safe links, and recovery are enforced.

**Input:** ZIP and TAR.GZ with traversal, symlink, collision, oversized members, interrupted/resumed upload, and overwrite preview.

**Expected result:** unsafe input is rejected before mutation; authorized operations are recoverable and isolated.

**Command:** `go test -race -count=1 -timeout=5m ./internal/files ./internal/importer ./internal/uploads ./internal/api`

## TC009 — Schedules, alerts, and retention

**Validated rule:** schedules are durable, timezone-aware, idempotent, and cannot prune the last verified recoverable data; notification history is instance-scoped; metric history distinguishes unavailable counters from reported zero values.

**Input:** schedule create/delete, time-window transitions, panel restart, missed run, failed notification, retention limit.

**Expected result:** durable job creation is traceable; notification delivery state is visible only within the user's instance grants; migrated metric rows retain their numeric values but are exposed as unavailable; new measured zeros remain numeric; no silent schedule loss or unsafe retention deletion.

**Command:** `go test -race -count=1 -timeout=5m ./internal/database ./internal/scheduler ./internal/api ./internal/notifications`

# Integration Tests

Integration tests use only disposable local SQLite/filesystem data. No test uses production or staging data.

## TC010 — Local HTTP and persistence smoke

**Tool:** local built panel binary from the current task-owned disposable snapshot.

**Start command:** `NEC_DATA_DIR="$RUN_TMP/connectpipe-data" NEC_LISTEN=127.0.0.1:18081 NEC_PUBLIC_URL=http://127.0.0.1:18081 "$RUN_TMP/connectpipe-app/bin/new-empire-control" serve`

**Request:** `curl -i http://127.0.0.1:18081/healthz`

**PASS:** HTTP 200 and body `{"status":"ok"}`. Port 8080 is occupied by an unrelated Docker service and remains untouched; this disposable app uses 18081. Capture response and server log; verify the owned PID and port are removed after QA.

## TC011 — Native helper and root-only installer boundaries

Run root ownership fixtures only in an isolated Linux container with a read-only source mount, no Docker Socket, network disabled, and `TMPDIR` on a private mode-0700 tmpfs.

**Invocation:** `python3 -B -m unittest test_deploy.InstallationAccessPathTests.test_service_relative_default_and_nested_paths_use_real_traversal test_deploy.InstallationAccessPathTests.test_unsafe_data_ancestors_do_not_display_code test_deploy.InstallerMainTests.test_installer_rejects_legacy_panel_owned_updater_state -v`

**PASS:** all three cases execute and pass with zero skips; source and host installation state remain unchanged.

## TC012 — Production and security gates

- `make test` from an isolated snapshot; frontend typecheck/Vitest/build, Python suites, and Go race suite must exit 0.
- `make build` from an isolated snapshot; embedded UI and Go binary must build with the supported pinned Go patch.
- `make security` from an isolated snapshot with the same supported Go toolchain; govulncheck and production npm audit must both pass.
- `scripts/quality/crap.sh`, `python3 scripts/quality/duplication.py`, and `scripts/quality/mutation.sh go|python|typescript` use their configured scopes/thresholds. Do not lower thresholds or run the full TypeScript mutation suite against the separate quality-remediation Intent's authorization. Any mandatory gate failure or inability to complete is recorded as FAIL/BLOCKED/NOT_TESTED.

## TC013 — Browser setup/login and operation feedback

**Tool:** Omowright owned `connectPipe` profile using Chrome at `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`.

**Start:** local panel with `NEC_DATA_DIR="$RUN_TMP/connectpipe-data"`, `NEC_LISTEN=127.0.0.1:18081`, `NEC_PUBLIC_URL=http://127.0.0.1:18081`.

**Page actions:** `page.goto("http://127.0.0.1:18081")`; inspect the first-run owner setup form at desktop 1440x900 and after true iPhone-14 emulation at CSS width 390. The Playwright production-readiness spec separately creates the disposable owner, signs out and back in, and inspects the empty-instance prerequisite.

**PASS:** the ConnectPipe setup page has the matching document title and visible heading; changed desktop/mobile pages have no page-level horizontal overflow, labelled table regions own intentional horizontal scroll, and mobile controls meet 44px targets. Its console/page error lists are empty. The Playwright setup flow has zero uncaught page errors; its three browser console resource errors correspond to the expected initial session `401` and missing Java allowlist `503` responses. Capture screenshots and workflow logs; do not record the setup token or password.

Evidence already captured for the pre-change surface is in `docs/evidence/minecraft-panel-production-readiness/`; the no-Java error in the disposable configuration is a host limitation, not a passing server creation flow.

# E2E Tests

## TC014 — Browser E2E runner

**Commands:** `npm --prefix web run test:e2e` and `npm --prefix web run test:e2e -- --project=chromium tests/e2e/production-readiness.spec.ts`

The runner builds and starts the embedded app with disposable data, runs `web/e2e/*.pw.ts` and `web/tests/e2e/*.spec.ts` Chromium workflows, captures desktop/mobile screenshots and action logs, and cleans up its owned server and browser profiles. It excludes `web/.stryker-tmp` from both the copied application and Playwright discovery so concurrent mutation testing cannot duplicate or race setup tests. Current UI scenarios cover setup/login, the global overview, unavailable-versus-zero measurements, schedule creation/reconnect and viewer controls, job status, duplication, archive/restore, Modrinth, selective backup preview, and file preview/edit permissions. The Files browser rejects an unsafe parent-path folder name with visible inline feedback, keeps its mobile file table horizontally scrollable to the action column without widening the page, requires confirmation before sending a text edit with its ETag and CSRF token, and suppresses listing, preview, and export requests for viewers because those backend routes require an administrator. The Modrinth and panel-update policy flows require explicit owner confirmation before enabling automatic changes and send the complete maintenance policies with CSRF protection. Flow fixtures stub API responses to make UI states deterministic; Go integration tests verify one durable scheduled job per due run, next-run persistence, rejection of new schedules for missing or archived instances, permissions, metrics migrations, backup hashes, and restore behavior. The runner builds the production frontend before launching Chromium.

## TC015 — Real Minecraft instance lifecycle and recovery

Run in a disposable supported Linux/systemd host environment with real Java and real Fabric instances. The scenario creates two independent instances, starts both, installs a compatible Modrinth mod, creates world/player fixture data, performs selective backup/restore, plans/applies an update, forces a controlled backend restart during a durable job, and confirms that the second instance remains manageable.

**PASS:** both actual instances reach verified expected states; backup/restore hashes and job recovery evidence are recorded; no mock runtime or skipped E2E substitutes for this test. If no safe supported environment is available, report NOT_TESTED and mark readiness NOT PRODUCTION READY.

# Regression Tests

- TC016 — A failing instance does not make another instance inaccessible or stop its process.
- TC017 — Existing unmanaged mods/configuration/world data remain unchanged after failed update or restore.
- TC018 — Existing roles, CSRF, session revocation, and audit history still work.
- TC019 — Panel restart/update does not implicitly stop healthy Minecraft systemd services.
- TC020 — Existing CLI, installer, embedded UI, file-recovery, and notification behavior stays green under local regression tests.

# Multi-Tenancy

The system is single-installation, not organization-multi-tenant. Verify instance-scoped access instead:

## TC021

An operator assigned to instance A cannot list, read, mutate, back up, or restore instance B; a viewer cannot submit protected actions.

# Security

## TC022

Invalid session/CSRF/origin, non-loopback HTTP listener configuration, path traversal, symlink/archive attacks, untrusted download URLs, hash mismatch, oversized content, and unsafe helper arguments fail at the backend boundary. Logs and browser responses do not expose session, setup, RCON, master-key, or password values.

# Performance

No numeric SLO exists. Measure only to identify resource exhaustion or cross-instance blocking; record environment and limits, do not invent an acceptance threshold.

# Evidence

Persist the final command output, HTTP response headers/body, browser action log/screenshots, server/job/backup/restore logs, root-only container result, and detector reports under `docs/evidence/minecraft-panel-production-readiness/`. Do not include generated credentials. Keep an execution copy in `RUN_TMP` and remove owned processes, profiles, ports, and temporary data at teardown.

# Checklist

- [x] All FRs mapped to scenarios.
- [x] Positive and negative/recovery scenarios defined.
- [x] Regression scenarios defined.
- [x] Instance-scoped authorization validated (organization tenancy is not applicable).
- [x] Security scenarios defined.
- [x] A local real-browser E2E runner is configured for critical UI workflows; mocked API fixtures do not substitute for backend integration.
- [ ] Real Minecraft E2E executed.
- [ ] Quality gates freshly pass.

# Next Step

Implement the approved, dependency-ordered ticket slices after OpenSpec artifacts are ready; execute the specified checks and attach evidence before marking each requirement complete.
