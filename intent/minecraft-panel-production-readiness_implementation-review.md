# Implementation Review — New Empire Server Control Production Readiness

## Scope

Reviewed the in-scope code and test changes in the shared worktree against the approved Intent, PRD, Test Plan, architecture, and coding standards. The worktree contained numerous pre-existing changes, including the separate quality-gates-remediation workstream; none were reset or staged.

## Overall classification

**Technical quality:** Fair. Functional behavior is covered by local race tests and browser regressions, but mandatory quality gates fail and runtime-update log evidence is incomplete.  
**Technical risk:** High until the supported-host runtime and recovery scenarios pass.  
**Technical debt:** High in the existing codebase's CRAP, duplication, and mutation baselines; this delivery did not alter those thresholds or the separate remediation workstream.

## Technical findings

1. **Medium — runtime-update completion does not capture startup logs.** `internal/api/runtime_jobs.go` completes after authenticated RCON readiness. Failure responses direct operators to logs, but the successful job result does not include startup-log evidence. PRD FR006 requires startup and log verification before success. Leave this as an explicit production-readiness blocker until an acceptance rule and regression test define what constitutes acceptable startup logs.
2. **Mandatory quality gates reject the current delivery.** The final root `make test` passed with 113 frontend tests, 18 script tests, 50 deployment tests (three skipped on macOS), and all Go race packages. The focused Files run also passed 113 Vitest tests and two Chromium tests; the full Chromium suite passed 18/18 before that final test-only addition. A later installer-output attempt failed because `deploy/bootstrap.py` pins the source hash; that change was reverted. The deploy suite then passed 50 tests with three root-only skips on the restored source. CRAP/complexity and duplication failed. The complete Python mutation run against the restored source reported zero killed mutants; the final retry exited before collecting statistics after a mutated bootstrap test failed. The final-source Go mutation run failed at 47.55% (3,063 of 6,442 mutants). The final-source TypeScript attempt exited 1 without a score or summary after its initial 113-test dry run passed. Per `.ai/context/testing-standards.md`, failures and incomplete results block approval; no thresholds or source scope were changed.

## Review by area

- **Architecture and layering:** The local-bind restriction belongs in configuration loading; schedule target validation belongs at the API boundary; file visibility is enforced in the UI and remains backed by administrator-only server routes. No database migration or new dependency was added in this continuation.
- **Security and isolation:** Viewer file queries are disabled and the server still returns 403 for viewer file listing. File edits preserve the server ETag and CSRF token, and require confirmation. New schedule creation rejects missing and archived instances. Non-loopback HTTP listeners are rejected.
- **Concurrency and idempotency:** `TestDueScheduleCreatesOneDurableJobAndAdvancesItsRun` covers repeated due ticks and persisted job identity. Existing instance/job race suites passed.
- **Frontend behavior:** The Files page now provides visible feedback for unsafe folder names, preserves viewer restrictions, and exposes the horizontally scrollable mobile table. The E2E runner excludes Stryker sandboxes from copying and test discovery; the corrected full suite ran 18 tests with no duplicates.
- **Dependencies:** No package was added for these changes. `make security` exited 0; `govulncheck` reported no reachable vulnerable call path, while noting one advisory in the required module graph that it did not find called. Production npm audit reported zero vulnerabilities.
- **Deployment output (residual):** The installer still advertises `http://localhost:8080` beside the default `127.0.0.1` origin. A local fix was reverted after the full suite detected that `deploy/bootstrap.py` pins `install.py` to a fixed source commit and hash. A safe correction requires a new trusted source revision; the runbook now says to use the Dashboard URL exactly.
- **Performance:** No new unbounded loops or storage paths were added. Host load and Minecraft throughput were not measured.

## Gate evidence

- Required Go race suites: `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/criterion-1.log`, `criterion-2.log`, and `criterion-3.log`.
- Repository suite: `commands-2026-11-16/make-test-final-2026-11-16.log`. Build/security: `commands-2026-11-15/build-security.log`.
- Superseded installer-origin experiment: `installer-origin-test-2026-11-15.log`; the temporary code correction was reverted after a bootstrap hash mismatch.
- Deployment regression suite on restored source: `deploy-tests-after-revert-2026-11-15.log`.
- Browser suite: `docs/evidence/minecraft-panel-production-readiness/playwright/full-suite-final-2026-11-15/` and its final command log.
- CRAP and duplication failures: `quality-crap.log`, `quality-duplication-restored-source-2026-11-15.log`, and their evidence JSON.
- Python mutation, TypeScript mutation, and Go mutation outcomes are recorded separately. Python and Go failed; the final TypeScript attempt is incomplete. Its command log and no-score receipt are in the readiness evidence directory.

## Verdict

**REJECTED** under the configured mandatory quality gates. The code changes are locally tested, but unresolved quality-gate failures and the runtime-update log-verification gap prevent approval. Real Linux/systemd/Minecraft acceptance is separately NOT_TESTED on the current host.
