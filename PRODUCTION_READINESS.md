# New Empire Server Control Production Readiness

**Decision date:** 2026-11-16  
**Status:** **NOT PRODUCTION READY**

This report evaluates the current shared checkout and the evidence listed below. The worktree is intentionally dirty and contains pre-existing, separate quality-gates-remediation work. No existing files, credentials, or server data were reset or discarded. The linked command logs, browser artifacts, and review records identify the inspected behavior and source boundaries.

The PRD has 14 numbered functional requirements; the user-requested scope names 20 production-readiness areas. The table below is an explicit crosswalk derived from the Intent, PRD, test plan, and user objective, rather than a claim that the original prompt assigned these exact numbers.

## Decision summary

The required local Go race suites, final repository regression suite, production build, and security command completed successfully. The root `make test` run on 2026-11-16 passed 113 frontend tests, all Go race packages, 18 script tests, and 50 deployment tests with three root-only tests skipped on macOS. The complete Chromium workflow suite previously passed 18 tests after the E2E runner was corrected to exclude active Stryker sandboxes. The live HTTP endpoint returned the expected response, and the actual sign-in page was checked at desktop and mobile sizes.

Production readiness is still blocked. The physical workstation remains macOS, but a disposable Debian 12 arm64 QEMU guest now runs systemd 252.39 and Java 17.0.21. A current local source build was manually deployed as an unprivileged systemd service; `/healthz` returned HTTP 200 before and after restart, and the API reported one configured Java executable. The signed-release installer was not run. The real create API rejected an otherwise complete request with `eula: false`; no Fabric instance or Minecraft process was created, and no EULA was accepted. CRAP, duplication, Go mutation, and Python mutation fail; the final-source TypeScript mutation attempt ended without a score or summary. The update job verifies authenticated RCON readiness but does not capture or evaluate startup logs before reporting success.

## Requirement matrix

| # | Requirement area | Status | Evidence and correction | Residual risk |
|---|---|---|---|---|
| 1 | Independent instance isolation and same-instance job conflicts | PASS | `criterion-1.log`; Go race tests cover independent instances and conflicting work. | A real Linux service pair was not operated. |
| 2 | Durable job state, progress, cancellation, and recovery | PASS | `criterion-1.log`; repository race suite and `e2e-full-final-2026-11-15.log`. | Real service restart during an active Minecraft job was not tested. |
| 3 | Authentication, roles, CSRF, sessions, and instance permissions | PASS | `make-test.log`; setup/sign-in browser workflow and API authorization tests. | Deployed HTTPS-proxy cookie behavior was not tested on a supported host. |
| 4 | Safe backup and save-coordination behavior | PASS | `criterion-2.log`; backup integrity and recovery tests pass. | Live Minecraft `save-off`/`save-on` coordination was not exercised. |
| 5 | Selective restore previews and exact confirmation hashes | PASS | `criterion-2.log`; offline and remote CLI restore paths require the current preview hash. | Restore against a real Minecraft world was not exercised. |
| 6 | Recoverable instance archive and reactivation | PASS | `criterion-2.log`; `e2e-full-final-2026-11-15.log` covers the browser archive workflow. | Host-specific service restoration was not exercised. |
| 7 | Filesystem path, symlink, traversal, and archive isolation | PASS | `criterion-2.log`; server-side path and archive tests reject unsafe inputs. | Large-volume and disk-full host drills were not run. |
| 8 | File browser, uploads, imports, and viewer restrictions | PASS | Full Chromium E2E and file screenshots; viewers trigger no file listing, preview, export, or mutation request. Invalid folder names now show inline validation. | Large resumable uploads and host ACL behavior remain untested. |
| 9 | Modrinth compatibility, dependencies, and plan integrity | PASS | `criterion-3.log`; plan/hash/compatibility tests pass. | Live Modrinth installation and update against Minecraft were not run. |
| 10 | Fabric metadata, launcher integrity, and Java compatibility | PASS | `criterion-3.log`; metadata and integrity checks pass. | Live server provisioning on the current host is unavailable. |
| 11 | Minecraft runtime update, startup verification, and rollback | NOT_TESTED | Unit/API recovery evidence is in `criterion-3.log`; the host prerequisite is recorded in `runtime-host-prerequisite-2026-11-15.txt`. | No real Fabric process was started, updated, failed, or rolled back. The successful update path does not capture a startup-log snapshot before completion. |
| 12 | Dashboard accuracy and unavailable-versus-zero metrics | PASS | `e2e-full-final-2026-11-15.log`; Go metrics tests and responsive screenshots distinguish missing values from measured zero. | Host systemd counters were not measured on Linux. |
| 13 | Schedules and content/panel update policies | PASS | `e2e-full-final-2026-11-15.log`; schedule persistence/idempotency tests and owner-confirmed policy tests pass. | Player-postponement behavior with live players was not exercised. |
| 14 | Notifications, audit history, and actionable feedback | PASS | Repository Go tests and overview browser workflow. | External delivery providers and retry behavior were not exercised live. |
| 15 | Panel update staging, restart, health rollback, and Minecraft independence | PARTIAL | The source-built panel service restarted successfully in the disposable Debian guest; `/healthz` remained HTTP 200. Evidence: `commands-2026-11-16/linux-systemd-guest-bringup-2026-11-16.txt`. | Signed panel update, failed-health rollback, and restart while observing a real Minecraft PID/world were not tested. |
| 16 | HTTP exposure, secrets, upload authorization, and privileged boundaries | PASS, HOST RESERVATION | Listener validation tests reject wildcard/non-loopback HTTP; `build-security.log` reports zero reachable Go vulnerabilities and zero production npm vulnerabilities; guest sudoers syntax passed `visudo`. | One required module advisory is reported as not called; per-instance helper authorization has not been exercised against a real Minecraft instance; the installer still advertises a `localhost` alias that does not match its default exact `public_url`. |
| 17 | Native Linux/systemd installer and service lifecycle | PARTIAL | The Debian guest passed the utility/version check and ran the source-built panel under systemd, including restart and health checks. Root-only installer tests passed in the isolated container; logs are in `deployment-2026-11-15/`. | The signed-release installer was not executed; no real Minecraft systemd unit or lifecycle was exercised. |
| 18 | Health checks, metrics, logs, and operating procedures | PASS | `http-response-2026-11-15.txt`, `http-server.log`, and `docs/operator-runbook.md`. `/healthz` is documented as liveness only. | Startup logs are not evaluated in the successful Minecraft runtime-update path. |
| 19 | Desktop/mobile accessibility and browser operation feedback | PASS | Live sign-in screenshots, WCAG A/AA audit (0 violations), and the 18-test Chromium suite. The file table’s mobile scroll exposes its action column without widening the page. | The `connectPipe` helper was unavailable in this session; the real page was captured with an isolated `agent-browser` session. |
| 20 | Required quality gates and real two-instance production E2E | FAIL | `commands-2026-11-16/make-test-final-2026-11-16.log`, `commands-2026-11-16/quality-crap-final-2026-11-16.log`, `build-security.log`, `e2e.log`, `e2e-full-final-2026-11-15.log`, the Linux guest bring-up record, and the latest Python mutation report are preserved. Setup/login and Linux panel health/restart smoke pass; no Fabric server was created. | CRAP and duplication fail; the latest Python Mutmut run completed but killed 0/2,262 (1,714 survived, 548 had no tests); Go mutation fails at 47.55% (3,063/6,442); the final-source TypeScript attempt exited 1 without a score. The required two-instance Fabric, mod install, selective world restore, runtime rollback, and backend-restart-during-job scenario is NOT_TESTED. |

## Executed local checks

| Check | Result | Evidence |
|---|---|---|
| `go test -race -count=1 -timeout=5m ./internal/api ./internal/instances ./internal/jobs` | PASS, exit 0 | `commands-2026-11-15/criterion-1.log` |
| `go test -race -count=1 -timeout=5m ./internal/api ./internal/backups ./internal/files ./internal/importer` | PASS, exit 0 | `commands-2026-11-15/criterion-2.log` |
| `go test -race -count=1 -timeout=5m ./internal/modrinth ./internal/fabric ./internal/updates ./internal/api` | PASS, exit 0 | `commands-2026-11-15/criterion-3.log` |
| `GOTOOLCHAIN=go1.27.4 make test` | PASS, final root run exit 0: 113 frontend tests, 18 script tests, 50 deployment tests (3 root-only tests skipped on this host), and all Go race packages passed | `commands-2026-11-16/make-test-final-2026-11-16.log` |
| Deployment suite after restoring the bootstrap-pinned installer source | PASS, 50 tests with three root-only cases skipped on the host | `commands-2026-11-15/deploy-tests-after-revert-2026-11-15.log` |
| Installer alias correction experiment | REVERTED after the full suite detected a bootstrap SHA-256 mismatch; do not treat its focused pass as current-source evidence | `commands-2026-11-15/installer-origin-test-2026-11-15.log` and `commands-2026-11-15/make-test-installer-attempt-reverted-2026-11-15.log` |
| `make build && make security` | PASS, exit 0; `govulncheck` found no reachable code vulnerability; npm production audit found zero vulnerabilities | `commands-2026-11-15/build-security.log` |
| `curl -i http://127.0.0.1:8080/healthz` | PASS, HTTP 200 and exact body `{"status":"ok"}`; owned server stopped and port verified free | `live-http-2026-11-15/` and `commands-2026-11-15/` |
| `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -mod=readonly -trimpath -o /private/tmp/nec-linux-host.pQWJfA/new-empire-control ./cmd/control` | PASS, exit 0; statically linked ARM64 ELF; SHA-256 `b2230e1b4bfd08311e1d983f549df83f4e035ae8fe8a6d4927f1b130183ce56e` | `commands-2026-11-16/linux-systemd-guest-bringup-2026-11-16.txt` |
| Linux Go race/coverage follow-up (`golang:1.27.3`, `linux/arm64`, isolated allowlisted copy) | PASS, exit 0 for all Go packages; subsequent Go CRAP calculation still FAILS at 272/984 functions >=10 | `quality-gates-2026-11-16/go-linux-coverage-2026-11-16.txt` and the associated raw coverage, test log, and CRAP report |
| Disposable Debian 12 arm64 panel service smoke | PASS for manual source-build deployment only: systemd service active, restart changed PID, `/healthz` stayed HTTP 200, Java API returned one configured executable | `commands-2026-11-16/linux-systemd-guest-bringup-2026-11-16.txt` |
| Authenticated Linux create request with `eula: false` | PASS for the explicit-consent rejection: HTTP 400 and instance list remained empty | `commands-2026-11-16/linux-systemd-guest-bringup-2026-11-16.txt` |
| Task-owned QA cleanup | PASS; disposable HTTP data, `web/.stryker-tmp`, and the final `RUN_TMP` root are absent; no local listeners remain | `commands-2026-11-16/qa-cleanup-2026-11-16.txt` |
| `npm --prefix web run test:e2e -- --project=chromium tests/e2e/production-readiness.spec.ts` | PASS for its implemented setup/sign-in/empty-instance workflow; it does not exercise two real Fabric servers | `commands-2026-11-15/e2e.log` and `playwright/production-readiness-2026-11-15/` |
| Complete Chromium E2E suite | PASS, 18/18 after the runner excluded `.stryker-tmp` from app copying and test discovery | `commands-2026-11-15/e2e-full-final-2026-11-15.log` |
| Root-only installer tests | PASS in isolated Linux container, 3 passed with no skips | `deployment-2026-11-15/` |
| `make check` | NOT_TESTED; the configured target references missing `scripts/check.sh` | `.ai/context/testing-standards.md` |
| CRAP/complexity | FAIL in all three languages. The macOS run found 397/984 Go, 15 Python, and 53 TypeScript functions at or above 10; the Linux Go follow-up found 272/984 at or above 10 and reduced Go mismatches from 12 source-only/1 coverage-only to 6 source-only/0 coverage-only. The TypeScript scope mismatch remains. | `commands-2026-11-16/quality-crap-final-2026-11-16.log`, `quality-gates-2026-11-16/crap-*.json`, and `quality-gates-2026-11-16/go-linux-coverage-2026-11-16.txt` |
| Duplication | FAIL, 27 candidates at or above the configured 0.8 threshold on the restored final source | `commands-2026-11-15/quality-duplication-restored-source-2026-11-15.log` and `quality-gates-2026-11-15/summary-20261115T223923Z-65833.json` |
| Mutation | Python FAIL (fresh 2026-11-16 run completed stats/clean tests, but killed 0/2,262; 1,714 survived and 548 had no tests); Go FAIL (3,063/6,442 killed, 47.55%; 622 lived, 1,269 not covered, 1,488 timed out); TypeScript INCOMPLETE (final-source attempt exited 1 without a score or summary) | `quality-gates-2026-11-16/mutmut-python-20261116T211743Z-35216.log`, `quality-gates-2026-11-16/mutmut-python-summary-20261116T211743Z-35216.json`, prior `commands-2026-11-15/mutation-python-retry-after-installer-origin-2026-11-15.log`, Go and TypeScript logs under `commands-2026-11-15/`, and the quality-gates evidence directories |

The first full E2E attempt collected mutation sandbox tests and failed two duplicate setup cases. The runner now excludes `.stryker-tmp` both during application copying and Playwright discovery; the corrected full suite passed 18/18. The final root `make test` on 2026-11-16 passed the complete 113-test Vitest suite, and the focused Files run passed 113 Vitest tests plus two Chromium tests. The 18-test full Chromium pass preceded the last test-only regression; a later full-suite attempt under active mutation load timed out four Vitest workers and is preserved separately as `e2e-full-resource-contended-2026-11-15.log`.

A local installer-message correction was reverted when the full suite detected the bootstrap's pinned `install.py` hash mismatch. The restored source passed the deployment suite; the remaining localhost-origin mismatch is documented in the runbook and as a release-level residual.

## Corrections made

- Pinned the Go toolchain to the patched release identified by the security advisory.
- Required preview hashes for offline and remote CLI restore and prevented preview from creating a missing backup store.
- Added truthful metric availability, admin-only file browsing, explicit invalid-folder feedback, and 44px mobile upload-source controls.
- Validated schedule targets against active instances and tested persisted single-run scheduling.
- Prevented generated Stryker sandboxes from being copied or discovered as browser tests.
- Documented that operators must use the exact Dashboard URL; the installer-output correction remains a release-level item because the bootstrap process pins installer bytes to a trusted source commit and hash.
- Added operator documentation for local health checks, service logs, loopback-only HTTP, diagnostics, and recovery.

## Residual risks and blockers

1. **Real Minecraft acceptance remains untested.** The physical host is Darwin, but a disposable Debian 12 arm64 guest now runs the source-built panel under systemd with one Java allowlist entry. The panel service restart/health smoke passes. No EULA was accepted, the API rejected instance creation without it, and no Fabric server has been installed or launched. The earlier macOS E2E fixture still receives HTTP 503 for `/api/v1/java`; the current `production-readiness.spec.ts` tests setup/sign-in and the disabled empty-instance state only. The requested two-real-instance lifecycle scenario remains NOT_TESTED.
2. **Mandatory quality gates fail or remain incomplete.** The final CRAP run, duplication, Python mutation, and Go mutation fail. A fresh Python mutation run completed stats collection but still scored 0/2,262; the older scoreless retry is superseded. The final-source TypeScript mutation attempt exited 1 without a summary or score. An earlier TypeScript attempt also ended without a report after an idle period. These thresholds were not weakened.
3. **Runtime-update log verification is incomplete.** The successful path uses systemd/RCON readiness but does not snapshot or evaluate the startup logs before completing the job.
4. **Historical Linux evidence is not current acceptance.** `docs/acceptance.md` records a prior Debian/systemd run where Fabric started but Authlib discovery failed under blocked DNS; RCON, backup/restore, and successful restart recovery were not reached.
5. **No physical amd64, installed signed-release upgrade, offsite disaster recovery, or failed-health rollback was performed on a supported host.**
6. **Installer URL alias mismatch.** The installer also prints `http://localhost:8080` while the fresh-install `public_url` is `http://127.0.0.1:8080`, and CSRF Origin validation is exact. Use the Dashboard URL exactly. A code fix needs a new pinned bootstrap source revision; no uncommitted hash change was left in place.
7. **The shared worktree remains dirty.** Existing work was preserved, including the separate `quality-gates-remediation` workstream. No commit or push was performed.

**Final decision: NOT PRODUCTION READY**
