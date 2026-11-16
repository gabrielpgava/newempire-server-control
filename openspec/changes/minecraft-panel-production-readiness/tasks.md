# Tasks

## 1. Go toolchain security

- [x] 1.1 Pin Go 1.27.4 in `.go-version` and the matching architecture context, then verify the selected local version while keeping the Go language directive unchanged.
- [x] 1.2 Run `make build` and `make security` in a disposable snapshot with the pinned toolchain; preserve command output and require both gates to pass.

## 2. Browser E2E foundation

- [x] 2.1 Add pinned Playwright development tooling and a reproducible local configuration without changing production dependencies; verify installation and browser discovery.
- [x] 2.2 Add real-browser setup, login, and first-instance workflow coverage with disposable data; run the E2E command and verify screenshots, action results, and browser console output.
- [x] 2.3 Document local browser setup and execution, including cleanup; verify the documented command runs successfully.

## 3. Independent instance lifecycle

- [x] 3.1 Close only proven instance lifecycle or isolation gaps, including verified-backup archival and restoration, in the owning packages; add focused regression tests and verify the affected Go package tests pass.
- [x] 3.2 Verify two-instance independence, invalid identity/root/port rejection, authorization, safe duplication, and archive/restore state transitions in disposable data; record executed results and document any host-only case that cannot run locally.

## 4. Durable job recovery

- [x] 4.1 Close proven job persistence, conflict, cancellation, or restart-reconciliation gaps, including crash-safe online-backup save recovery; add failure-injection tests and verify affected job, API, and scheduler package tests pass.
- [x] 4.2 Exercise reconnect, same-instance conflict, independent-instance concurrency, and interrupted save recovery; verify durable history and recovery outcomes in disposable data and document operator-visible states.

## 5. Consistent selective backup and restore

- [x] 5.1 Close proven backup consistency, selection, retention, or integrity gaps with focused tests; verify backup package tests and manifest/hash checks pass.
- [x] 5.2 Exercise selective restore preview, verified pre-restore recovery, conflict blocking, and interrupted-stage recovery against disposable instance data; verify before/after hashes and document recovery steps.

## 6. Safe Modrinth management

- [x] 6.1 Close proven compatibility, dependency, source-validation, or advertised-hash gaps with deterministic tests; verify the Modrinth package tests pass.
- [x] 6.2 Exercise managed, pinned, unmanaged, and locally changed mod behavior plus failed-apply recovery; verify prior files remain intact and update operator documentation.

## 7. Recoverable runtime updates

- [x] 7.1 Close proven Minecraft, Fabric, or Java update planning and staging gaps with focused compatibility and integrity tests; verify update and metadata package tests pass.
- [x] 7.2 Exercise approved apply, offline recovery, and failed-start rollback with deterministic fixtures; attempt verified startup on a supported disposable host when available, preserve configuration/world data, and record the exact unsupported-host NOT_TESTED case.

## 8. Safe file and archive workflows

- [x] 8.1 Close proven rooted-path, upload-resume, archive-limit, link, collision, or state-check gaps with security regression tests; verify files/import/API package tests pass.
- [x] 8.2 Exercise upload, browse, edit, archive import, overwrite preview, traversal rejection, and recovery on disposable roots; verify no writes escape the instance and document supported limits.

## 9. Automation and operator dashboard

- [x] 9.1 Close proven schedule, alert, retention, or dashboard gaps with focused backend and frontend tests; verify scheduler/API/Vitest suites pass.
- [x] 9.2 Exercise persisted schedules, job feedback, permission-specific controls, and truthful unavailable metrics in the real browser; verify desktop/mobile layout and document operator workflows.

## 10. Native readiness audit and evidence

- [x] 10.1 Exercise supported native Linux/systemd installation, panel restart, and independent Minecraft service lifecycle in a disposable host when available; verify service state and preserve logs, otherwise record exact BLOCKED or NOT_TESTED evidence.
- [x] 10.2 Update deployment, upgrade, backup/restore, API/job, troubleshooting, and recovery documentation to match executed behavior; verify documented commands and support boundaries.
- [x] 10.3 Complete `PRODUCTION_READINESS.md` for every requested area with status, test/scenario, evidence, residual risks, and deployment procedure; verify the report ends with `NOT PRODUCTION READY` whenever a critical gate or E2E case is failed, blocked, or untested.
- [x] 10.4 Run the required local full tests, build, security and configured quality gates in disposable snapshots; run `openspec validate --strict` and the repository governance audit when applicable, preserving failures without weakening thresholds.

## Workflow follow-up

- Archive the change only after implementation review, security review, observability review, and validation report are complete.
- Verify the archived capability specifications and readiness evidence.
