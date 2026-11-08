# Test Plan

## Metadata

**Title:** GUI review and project-wide quality gates\
**Slug:** `gui-quality-gates`\
**Date:** 2026-11-04\
**Intent:** `intent/gui-quality-gates.md`\
**PRD:** `intent/gui-quality-gates_prd.md`\
**Impact:** `intent/gui-quality-gates_impact.md`

## Summary and Coverage Matrix

Validate gate setup, thresholds, report parsing, fail-closed behavior and current baseline. No UI edits or product-test expansion are in this continuation.

| FR | Happy path | Error/boundary | Evidence |
|---|---|---|---|
| FR001 | Pinned tools install and report exact version | Checksum/version mismatch | Local setup output |
| FR002 | All CRAP functions below 10 | `>=10`, missing coverage, malformed report | Per-language JSON |
| FR003 | No duplicates at/above 0.8 | Exact 0.8, higher, parser/tool error | Dryer output and wrapper test |
| FR004 | Each language score reaches 80% | Survivors/timeouts/uncovered/unknown status | Raw and normalized reports |
| FR005 | Go upper bound permits run | Ceiling below 80% stops before actual run | Gremlins dry-run JSON and summary |
| FR006 | Commands/states documented | Missing tool/report is not passing | Updated testing standards |

## Test Cases

### TC001 — Pinned tool bootstrap

Run the local bootstrap script; verify checksums and exact versions. A wrong checksum or missing tool must fail before installation.

### TC002 — Coverage and CRAP gate

Run existing Go tests with coverage, existing Python unittests with coverage, and existing Vitest coverage. Run poly-crap 0.8.2 per language using threshold 9.99 and `--fail-above`; verify report includes per-function scores and errors fail closed.

### TC003 — Dryer wrapper boundaries

Use synthetic output for scores below 0.8, exactly 0.8, above 0.8, malformed candidate and empty report. Only the below-threshold/no-candidate case may pass. Then run pinned Dryer against production roots.

### TC004 — Go mutation preflight

Run `scripts/quality/mutation.sh go`. The isolated dry-run returned exit 2 as expected: 4,426 `RUNNABLE`, 1,350 `NOT COVERED` of 5,776, max possible score 76.63%. The full mutation run did not start. Evidence: `.quality/reports/mutation/gremlins-go-dry-20261105T171607Z-78835.json`, matching `.log` and `gremlins-go-dry-summary-20261105T171607Z-78835.json`.

### TC005 — Python mutation aggregation

Run Mutmut 3.8.0 with `--max-children 1` on copied production modules only. Validate killed, survived, no-tests, skipped, suspicious, timeout, interrupted, segfault and unclassified handling. Never use the native badge formula.

### TC006 — TypeScript mutation aggregation

Run Stryker 10.1.1 with Vitest runner against production TS/TSX only, capped concurrency, copy mode, JSON report and threshold 80. Validate status parser; only `Killed` counts in numerator.

### TC007 — Wrapper self-tests and regression suite

Run focused standard-library tests for status/threshold parser boundaries and the existing repository test/build commands only as appropriate. Do not add product tests or tests intended to raise application mutation coverage. Record any failing required gate.

### TC008 — E2E status

Playwright remains unconfigured. The user’s prior exception allows the mocked review/local checks but not a claim of E2E pass; record E2E as Not Configured / not approved under the explicit exception.

## Security, Operations and Evidence

No production/staging data, installer execution, secrets, cloud CI or database access. Mutation tools must use copies/temp paths and one worker. Keep evidence under ignored `.quality/`/`.metrics/`. Existing user-owned files are not to be staged or removed.

## Execution results — 2026-11-05

| Case | Result | Evidence / notes |
| --- | --- | --- |
| TC001 — pinned tool bootstrap | **Passed** | `scripts/quality/bootstrap-tools.sh` installed and verified poly-crap 0.8.2 and Gremlins 0.6.0; the locked quality environment pins Dryer and Mutmut. |
| TC002 — CRAP boundaries and baselines | **Failed** | `scripts/quality/crap.sh` ran the existing Go, Python, and Vitest suites; all three CRAP reports exceed the limit. `.quality/reports/coverage/crap-go-20261105T004717Z-13603.json`, `crap-python-20261105T004717Z-13603.json`, and `crap-typescript-20261105T004717Z-13603.json`. |
| TC003 — Dryer boundaries and baseline | **Failed** | `python3 scripts/quality/duplication.py` found 30 candidates with similarity `>=0.8`. `.quality/reports/duplication/summary-20261105T000614Z-91184.json` (plus matching `.txt` and `.edn`). |
| TC004 — Go mutation preflight | **Failed safely** | Isolated Gremlins dry-run found 4,426 RUNNABLE and 1,350 NOT COVERED of 5,776; maximum possible score 76.63%, below 80%. The runner returned the expected exit 2 and stopped before full mutation. `.quality/reports/mutation/gremlins-go-dry-summary-20261105T171607Z-78835.json` (plus raw JSON/log). |
| TC005 — copied production Python mutation | **Failed** | Mutmut generated 2,262 mutants: 0 killed, 183 survived, 2,079 NO_TESTS; score 0.00%. `.quality/reports/mutation/mutmut-python-summary-20261105T004411Z-3170.json` (plus raw JSON/log). No product tests were added or changed. |
| TC006 — TypeScript Stryker and report handling | **Failed baseline; wrapper passed** | Full Stryker result: 1,707/4,327 killed, normalized score 39.45%; `.quality/reports/mutation/stryker-typescript-summary-20261105T004919Z-14852.json` (plus raw JSON/log). Stryker dry-run completed with 4,327 mutants and all 108 existing Vitest tests; synthetic wrapper cases verified a valid below-threshold report and missing-report failure. The full mutation run was not repeated. |
| TC007 — wrapper tests and existing regressions/build | **Passed** | `PYTHONDONTWRITEBYTECODE=1 make test` passed: Vitest 8 files/108 tests, Python 18 script tests and 50 deploy tests (3 skipped), Go race tests all packages, TypeScript typecheck and Vite build. All 16 quality-helper tests and copied-workspace Go race tests passed; `bash -n scripts/quality/mutation.sh` passed. Go `go build -mod=readonly -trimpath` passed to a temporary output path; the existing `bin/new-empire-control` was preserved. |
| TC008 — Playwright E2E | **Not Configured (approved exception)** | Retained the existing testing-standards exception; no Playwright setup or E2E run was added to this tooling-only delivery. |

**Overall: REJECTED / blocked.** The mandatory CRAP, duplication, and mutation baselines fail their approved thresholds. The Go runner correctly prevented an actual mutation run below the 80% ceiling. No UI or product-test changes were made. `make local` was not run because it uses application data; `make build` was avoided because its configured output would overwrite the existing binary. The TypeScript wrapper’s synthetic test reports are separate from the actual full-run evidence above.
