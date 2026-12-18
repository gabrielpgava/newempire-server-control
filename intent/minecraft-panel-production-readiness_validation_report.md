# Delivery Validation Report

## Metadata

**Feature:** New Empire Server Control Production Readiness  
**Slug:** `minecraft-panel-production-readiness`  
**Validation date:** 2026-11-16  
**Responsible:** Omo  
**Intent:** `intent/minecraft-panel-production-readiness.md`  
**PRD:** `intent/minecraft-panel-production-readiness_prd.md`  
**Test plan:** `intent/minecraft-panel-production-readiness_test_plan.md`

## Executive summary

The requested Go race suites, final root `make test`, production build/security scan, local health check, and browser workflows have executed. The 2026-11-16 root test run passed 113 frontend tests, all Go race packages, 18 script tests, and 50 deployment tests with three root-only tests skipped on macOS. Backend, security, and UI fixes were added for schedule target validation, non-loopback HTTP binds, viewer file access, unsafe folder-name feedback, and E2E discovery of mutation sandboxes.

The delivery is **REJECTED** as production-ready. The physical workstation is macOS, but a disposable Debian 12 arm64 QEMU guest now runs systemd 252.39 and Java 17.0.21. A source-built panel was manually deployed as an unprivileged systemd service; `/healthz` returned HTTP 200 before and after restart, and the API reported one configured Java executable. This did not exercise the signed-release installer. The API rejected instance creation without explicit EULA acceptance; no Fabric instance or Minecraft process was created, so the requested two-real-instance lifecycle, mod install, world restore, update rollback, and backend-restart-during-job scenarios remain NOT_TESTED. CRAP and duplication fail. A fresh 2026-11-16 Python mutation run completed stats collection but still killed 0 of 2,262 mutants (1,714 survived; 548 had no tests); the earlier scoreless retry is superseded, with its root cause still unknown. Go mutation fails at 47.55% (3,063 of 6,442 mutants), and the final-source TypeScript attempt exited without a score or summary. Successful runtime-update completion still lacks startup-log evidence.

## Overall status

**REJECTED** for production-readiness approval. The required report decision is **NOT PRODUCTION READY**.

## Intent coverage

**Original problem:** Source and mocked tests alone did not prove that independent Minecraft instances, backup/restore, runtime updates, recovery, security, and deployment work safely on a supported host.

**Was the problem solved?** Partially. Proven local gaps were corrected and reproducible tests/evidence were added. Supported-host and real Minecraft acceptance remains untested.

**Evidence:** `PRODUCTION_READINESS.md`, the command logs under `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/`, live HTTP/browser evidence, and the current host-prerequisite artifact.

## PRD coverage

**Total functional requirements:** 14 numbered FRs in the PRD, mapped to 20 readiness areas in `PRODUCTION_READINESS.md`. The 20-area list is an explicit crosswalk from the user objective and PRD scope; the original prompt does not define 20 separate IDs.

**Implemented or locally verified:** 14 FRs have source and automated evidence at unit, integration, or browser-fixture scope.

**Pending/unverified:** Real Linux/systemd/Fabric lifecycle and recovery, live Modrinth installation against Minecraft, successful real-world selective restore, installed panel self-update/failed-health rollback, physical amd64, offsite disaster recovery, and the runtime-update startup-log acceptance rule.

**Coverage:** Partial; automated tests do not replace the required supported-host scenario.

## Functional requirements validation

| PRD requirement | Implemented | Evidence | Notes |
|---|---|---|---|
| FR001 — Independent instance lifecycle | Yes, automated scope | `criterion-1.log`, archive/duplicate Go tests, Chromium archive/duplicate workflows | Actual Linux services were not run. |
| FR002 — Durable asynchronous jobs | Yes, automated scope | `criterion-1.log`, job recovery/concurrency tests | Controlled systemd restart during a Minecraft job is NOT_TESTED. |
| FR003 — Consistent selective backups | Yes, automated scope | `criterion-2.log`, backup/save recovery tests | Real online `save-off`/`save-on` consistency is NOT_TESTED. |
| FR004 — Safe restore workflow | Yes, automated scope | `criterion-2.log`, restore preview/hash tests, selective-backup browser workflow | No real Minecraft world restore was performed. |
| FR005 — Modrinth management | Yes, deterministic integration scope | `criterion-3.log`, Modrinth/content tests, browser policy workflow | Live Modrinth install/update/remove on Minecraft is NOT_TESTED. |
| FR006 — Minecraft/Fabric/Java updates | Partially | `criterion-3.log`, runtime recovery tests | Actual startup/rollback is NOT_TESTED; success currently depends on RCON readiness and does not capture/evaluate startup logs. |
| FR007 — Administrative interface | Yes, browser-fixture and live login scope | Full Chromium results, live screenshots and WCAG report | API-fixture workflows do not prove a real runtime. |
| FR008 — Safe file/archive management | Yes, automated scope | `criterion-2.log`, file safety tests and Files Chromium tests | Host ACL, large-volume, and disk-full drills are NOT_TESTED. |
| FR009 — Administrative automation | Yes, automated scope | Scheduler race test, schedule and policy Chromium tests | Live player postponement/maintenance window behavior is NOT_TESTED. |
| FR010 — Security and local isolation | Yes, automated scope | Authentication/API/filesystem tests, `criterion-1.log`, `criterion-2.log`, security log | Deployed HTTPS proxy and privileged-host permissions are NOT_TESTED. |
| FR011 — Native deployment | Partially | Root-only installer tests passed in an isolated container; the source-built panel ran under systemd in a disposable Debian guest and survived restart with health HTTP 200. See `commands-2026-11-16/linux-systemd-guest-bringup-2026-11-16.txt`. | Signed-release installer acceptance and real Minecraft systemd service lifecycle remain NOT_TESTED. |
| FR012 — Observability and diagnostics | Partially | Local `/healthz` response, operator runbook, job and metrics tests | Runtime-update startup-log verification and host metrics are NOT_TESTED. |
| FR013 — Operational documentation | Yes, artifact review | `README.md`, `docs/operator-runbook.md`, recovery and dashboard operations docs | Docs preserve unverified boundaries. |
| FR014 — Production readiness matrix | Yes, artifact review | `PRODUCTION_READINESS.md` | Correctly ends NOT PRODUCTION READY with blockers. |

## Business rules validation

| Rule | Satisfied | Evidence |
|---|---|---|
| BR001 — Preserve server data and credentials | Yes in tested paths | Restore/hash/path tests; no production data or credentials were used. |
| BR002 — Per-instance independence | Automated evidence only | `criterion-1.log`; real host behavior NOT_TESTED. |
| BR003 — Honest operation state | Yes in tested paths | Job recovery, metrics availability, and browser operation-feedback tests. |
| BR004 — Explicit destructive approval | Yes in tested paths | Backup/file/policy E2E and Go API tests. |
| BR005 — Evidence-based readiness | Yes | `PRODUCTION_READINESS.md` marks missing critical host evidence NOT_TESTED and ends NOT PRODUCTION READY. |

## Non-functional requirements

**Performance:** No SLO is defined. The required test suites ran; no sustained real-host or Minecraft performance measurement was performed.  
**Security:** Security review is APPROVED WITH RESERVATIONS for reviewed code. The local security command passed; host-level controls remain untested.  
**Multi-tenancy:** Organization tenancy is not applicable; per-instance access boundaries have automated coverage.  
**Compatibility:** Linux/systemd is the supported runtime, but current host acceptance is NOT_TESTED.  
**Observability:** Panel health, durable jobs, and metrics availability are represented. Runtime update startup-log capture and real host logs remain a gap.

## Security validation

- Authentication, session revocation, CSRF/origin checks, and role enforcement: covered by `make test`.
- File read/mutation authorization: backend routes require administrator permission; viewer UI sends no file request.
- Sensitive data: no credential values were printed or modified; browser artifacts redact setup/password values.
- Dependency checks: `make security` exited 0; govulncheck reports zero reachable code vulnerabilities and one required-module advisory it did not find called; production npm audit reports zero vulnerabilities.
- Loopback exposure: non-loopback HTTP listeners are rejected by config validation and its regression test.

## Technical validation

| Module | Status | Notes |
|---|---|---|
| `internal/api`, `internal/jobs`, `internal/instances` | OK in automated scope | Criterion 1 race suite passed. |
| `internal/backups`, `internal/files`, `internal/importer` | OK in automated scope | Criterion 2 race suite passed. |
| `internal/modrinth`, `internal/fabric`, `internal/updates` | OK in automated scope | Criterion 3 race suite passed. |
| `internal/config` | OK | Loopback bind tests passed in `make test`. |
| `web/` | OK in tested browser scope | The final root `make test` passed all 113 Vitest tests. The focused Files run also passed 113 Vitest tests and two Chromium tests; the earlier full Chromium run passed 18/18 before the last test-only addition. |
| `deploy/` | Partial | After restoring the bootstrap-pinned installer source, all 50 deployment tests passed with three root-only cases skipped on the host; the isolated root container run passed all three. Actual systemd install is NOT_TESTED. |
| Deployment/runtime update | NOT_TESTED on supported host | Darwin has no systemd manager; no real Fabric instance was launched. |

## Test validation

**Unit/integration:** Yes. Criterion suites and repository Go/Python/frontend tests passed.  
**E2E:** Yes for implemented setup/sign-in and UI workflows; no for the required real two-Fabric-instance workflow.  
**Live environment:** The embedded application ran on the Mac with disposable data; `/healthz` returned HTTP 200 and `{"status":"ok"}`, and the owned process was stopped with port 8080 verified free. Separately, the source-built Linux arm64 panel ran as a systemd service in the disposable Debian guest; service restart changed its PID and `/healthz` remained HTTP 200. No Fabric server was created or started.

The direct live sign-in browser smoke recorded zero console and page errors. The fresh setup E2E recorded three expected API resource errors (pre-authentication session 401 and missing-Java-allowlist 503 responses) and zero uncaught page errors; the UI displayed the missing prerequisite and kept creation disabled.

## Test evidence

- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/criterion-1.log`
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/criterion-2.log`
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/criterion-3.log`
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/make-test-final-2026-11-15.log`
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-16/make-test-final-2026-11-16.log`
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/build-security.log`
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/installer-origin-test-2026-11-15.log` (temporary change test; installer output was reverted)
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/make-test-installer-attempt-reverted-2026-11-15.log`
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/deploy-tests-after-revert-2026-11-15.log`
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/governance-audit-final-2026-11-15.log` — governance audit passed.
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/openspec-validate-strict-2026-11-15.json` — strict validation passed for the readiness change.
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-16/openspec-validate-strict-final-2026-11-16.json` — strict validation passed after all OpenSpec tasks were checked complete.
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-16/qa-cleanup-2026-11-16.txt` — records that the owner removed the permission-restricted cache and the final task root was verified absent.
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-16/linux-systemd-guest-bringup-2026-11-16.txt` — source-build hash, guest prerequisites, manual service smoke/restart, Java allowlist API, and EULA rejection; it does not claim signed-installer or Fabric acceptance.
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/e2e.log`
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/e2e-full-final-2026-11-15.log`
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/files-e2e-unit-corrected-2026-11-15.log`
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/mutation-go-final-2026-11-15.log`
- `docs/evidence/minecraft-panel-production-readiness/quality-gates-2026-11-15/gremlins-go-summary-20261115T174745Z-78188.json`
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/mutation-python-retry-after-installer-origin-2026-11-15.log`
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/mutation-typescript-incomplete-2026-11-15.log`
- `docs/evidence/minecraft-panel-production-readiness/quality-gates-2026-11-15/typescript-mutation-incomplete-2026-11-15.txt`
- `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-16/quality-crap-final-2026-11-16.log`
- `docs/evidence/minecraft-panel-production-readiness/quality-gates-2026-11-16/crap-*.json`
- `docs/evidence/minecraft-panel-production-readiness/quality-gates-2026-11-16/go-linux-coverage-2026-11-16.txt` and its associated Go race log, coverage profile, and Linux CRAP JSON/log; Linux race tests pass, but the Go CRAP gate remains failed.
- `docs/evidence/minecraft-panel-production-readiness/playwright/production-readiness-2026-11-15/playwright-workflow.json`
- `docs/evidence/minecraft-panel-production-readiness/live-http-2026-11-15/browser-workflow.json`
- `docs/evidence/minecraft-panel-production-readiness/deployment-2026-11-15/`
- `docs/evidence/minecraft-panel-production-readiness/live-http-2026-11-15/`
- `docs/evidence/minecraft-panel-production-readiness/runtime-host-prerequisite-2026-11-15.txt`

The repository also contains the failed resource-contended full-suite attempt and earlier harness failures. The final passing command output is identified separately; no failure is suppressed.

## Build

**Build executed:** Yes.  
**Result:** Success. `make test` and the final E2E runner builds succeeded; `make build && make security` exited 0. The final UI-only validation test was subsequently verified by the frontend typecheck/Vitest/build in the E2E runner.

## Quality gates

- **CRAP/complexity:** FAIL. The 2026-11-16 macOS run reports 397/984 Go, 15 Python, and 53 TypeScript functions at or above 10. A later Linux/arm64 Go race-and-coverage run passed, then reduced the Go CRAP count to 272/984 and the Go scope mismatch from 12 source-only/1 coverage-only file to 6/0; the overall Go gate still fails. The TypeScript scope mismatch remains. Evidence: `commands-2026-11-16/quality-crap-final-2026-11-16.log`, `quality-gates-2026-11-16/crap-*.json`, and `quality-gates-2026-11-16/go-linux-coverage-2026-11-16.txt`.
- **Duplication:** FAIL. The restored-source report has 27 candidates at or above the unchanged 0.8 similarity threshold. Log: `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/quality-duplication-restored-source-2026-11-15.log`.
- **Python mutation:** FAIL. The latest complete run on 2026-11-16 killed 0 of 2,262 mutants (1,714 survived; 548 had no tests). Mutant generation, stats collection, clean tests, and forced-fail checks completed; see `quality-gates-2026-11-16/mutmut-python-20261116T211743Z-35216.{json,log}` and `mutmut-python-summary-20261116T211743Z-35216.json`. Per-mutant module/function associations and sampled `tests-for-mutant` results are in `quality-gates-2026-11-16/mutmut-python-association-diagnostic-2026-11-16.txt`. The 2026-11-15 retry exited 2 before collecting statistics and had no score; its precise cause remains unknown, and it was not reproduced by the current full run.
- **Go mutation:** FAIL. The dry run reported 5,173 runnable mutants, 1,269 not covered, and a maximum possible score of 80.3%. The completed run killed 3,063 of 6,442 mutants (47.55%); 622 lived, 1,269 were not covered, and 1,488 timed out. The report is `quality-gates-2026-11-15/gremlins-go-summary-20261115T174745Z-78188.json`.
- **TypeScript mutation:** INCOMPLETE. The final-source attempt instrumented 5,124 mutants and its initial Vitest dry run passed all 113 tests, but the command exited 1 without a score or summary. Evidence is in `commands-2026-11-15/mutation-typescript-incomplete-2026-11-15.log` and `quality-gates-2026-11-15/typescript-mutation-incomplete-2026-11-15.txt`.

These mandatory gates block approval under `.ai/context/testing-standards.md`; no threshold or source/test scope was changed.

## Validated environment

**Project:** New Empire Server Control.  
**Environment:** Local disposable macOS data, isolated browser profiles, and a disposable Debian 12 arm64 QEMU guest. No production or staging database was used.

**Host evidence:** The physical workstation is Darwin without host `systemctl`. The guest has systemd 252.39, OpenJDK 17.0.21, required installer utility paths, one configured Java executable, and a running source-built panel service. The earlier macOS E2E setup still returns HTTP 503 for `/api/v1/java` because that separate fixture has no allowlist. No EULA was accepted and no Minecraft/Fabric process was launched; real two-instance acceptance remains NOT_TESTED.

## Reintegration into main

**Delivery branch:** `main` (shared checkout).  
**App source baseline used for the Linux guest build:** `4e33053f52f0c3e901ddb4c2742b3177e6a36bfd`.

**Local `origin/main` ref:** `8f4c313420f66078621a94ca222d27e39caf854d`; the initial fetch found `main` 19 commits ahead and 0 behind. Local commits `6284eb3`, `4b07ba1`, `00cd668`, `a30ce03`, and `6daabc0` brought it to 24 ahead and 0 behind immediately before this report refresh commit.
**Integration:** Direct local work in the existing checkout; no dedicated branch was created. The worktree was already dirty at task start and all unrelated/uncommitted items were preserved.  
**Commit/push:** Readiness source commit `4e33053f52f0c3e901ddb4c2742b3177e6a36bfd`, Linux guest evidence commit `6284eb3afb51adf80b7dcdb99691a6ca04ee0287`, validation evidence commit `4b07ba154893efca84980c7fe8341337731b6478`, Python mutation evidence commit `00cd66806f99cbaae5da96683d76ad1d7e69bd55`, readiness report commit `a30ce03835aee1c78da6da5e3afb5695e0589680`, and Linux Go coverage evidence commit `6daabc09a1d17df7059e8e2232778bb97fa9cd3d` are local. No remote push or cloud workflow was triggered.

## External pending items outside scope

The separate `quality-gates-remediation` Intent and its tickets remain distinct. Its existing source/tooling edits and planning files remain uncommitted and unstaged; only the readiness and run-specific evidence commits listed above were staged and committed. No remote push or cloud workflow was triggered.

## Regressions found

1. The first full E2E attempt discovered `.stryker-tmp` sandboxes as duplicate tests, causing shared setup-state failures. The runner now excludes the directory during copying and Playwright discovery; a corrected 18-test suite passed.
2. Viewer Files UI attempted to query administrator-only routes and displayed an API error. The query and export controls are now suppressed for non-admins; backend authorization remains unchanged.
3. Invalid parent-folder input was silently ignored. The UI now shows explicit inline validation and the mutation is not sent.
4. The first `make test` log wrapper reported an invalid exit-code string after the suite completed. A corrected captured run exited 0.
5. Installer output advertises `http://localhost:8080` beside the default `127.0.0.1` origin, which can fail the exact Origin check. A local correction was reverted because the bootstrap installer verifies the pinned `install.py` SHA-256; correcting it requires a new trusted source revision. The runbook directs operators to use the exact Dashboard URL.

## Divergences

- The current `production-readiness.spec.ts` implements setup, sign-in, and the safe empty-instance state. It does not implement the requested real two-instance Minecraft scenario; that remains NOT_TESTED because this host has no systemd manager or configured Java allowlist.
- The current Go/TypeScript mutation gates do not have final successful evidence. Thresholds and source scopes were not modified.
- The source crosswalk in `PRODUCTION_READINESS.md` expands the request scope to 20 areas because the approved PRD has 14 numbered FRs and the original objective does not supply 20 separate IDs.

## Pending items and residual risk

- Real Linux/systemd/Fabric creation, startup, Modrinth installation, selective live-world restore, runtime rollback, and controlled backend restart.
- Successful systemd-log verification during runtime update completion.
- Required CRAP, duplication, and mutation gate approval.
- Physical amd64, installed signed-release upgrade, offsite disaster recovery, and real failed-health updater rollback.
- Separate quality-remediation source/planning work remains uncommitted; the readiness and evidence commits remain local and unpushed.

## Final assessment

**Does the delivery satisfy the Intent?** Partially.  
**Does the delivery satisfy the PRD?** No; real host and quality-gate criteria remain unsatisfied.  
**Did all required tests pass?** The required functional suites passed; mandatory quality gates fail or remain incomplete.  
**Is there a blocking risk?** Yes — real systemd/Minecraft acceptance is absent and mandatory quality gates fail or are incomplete.

## Final decision

**Status: REJECTED.**  
**Rationale:** The evidence proves broad local behavior, but not the required real Linux/systemd/two-Fabric workflow. Mandatory quality gates fail or remain incomplete, and runtime update completion does not verify startup logs. Do not describe the product as production ready.

## Release checklist

- [x] Intent and objectives assessed
- [ ] PRD fully satisfied
- [x] Local implementation and regression tests executed
- [x] Browser E2E executed for implemented workflows
- [x] Security and observability reviews recorded
- [x] Readiness report records blockers
- [ ] Mandatory quality gates approved
- [ ] Real Linux/systemd/two-Fabric E2E passed
- [ ] Validation report approved
- [x] Readiness, Python mutation, and Linux Go coverage evidence commits recorded locally; no remote push performed

**Final validation status: REJECTED — NOT PRODUCTION READY.**
