# Product Requirements Document (PRD)

## Metadata

**Title:** GUI review and project-wide quality gates\
**Slug:** `gui-quality-gates`\
**Date:** 2026-11-04\
**Author:** Agent\
**Origin:** `intent/gui-quality-gates.md`\
**Status:** Tooling and gate configuration implemented; delivery REJECTED/blocked because measured CRAP, duplication, and mutation baselines fail the approved thresholds.

## Executive Summary

Configure reproducible local CRAP, duplication and mutation gates for Go, Python and TypeScript. The previously reviewed dashboard improvements remain deferred: the Go mutation ceiling is below the approved 80% floor and the user explicitly selected no UI edits or product-test expansion.

## Scope

### In Scope

- Pin/install local-only development tools and their dependencies.
- Add reproducible commands, wrappers, threshold/status checks and focused tests for the wrappers.
- Generate local coverage and CRAP reports for Go, Python and TypeScript.
- Enforce CRAP `<10`, duplication similarity `<0.8`, and mutation score `>=80%` separately for each language.
- Run the Go mutator dry-run, report its upper bound, and stop before actual mutation execution when the ceiling is below 80%.
- Update `.ai/context/testing-standards.md` with exact versions, scope, commands, thresholds, exclusions and current gate states.

### Out of Scope

- Any dashboard/page/style/copy changes, including the four accepted review findings.
- Adding or changing product tests to increase coverage or mutation score.
- API, permission, runtime, data, database, installer, Makefile or production dependency changes.
- Playwright installation or E2E setup; the prior E2E exception is narrow and does not waive quality gates.

## Impacted Personas and Modules

Development/maintenance affects the repository toolchain and test systems. Runtime users and role permissions are unaffected. Paths: `scripts/quality/`, root `pyproject.toml`, `web/package.json`/lock/config, `.gitignore`, `.ai/context/testing-standards.md`, and delivery documentation.

## Functional Requirements

### FR001 — Reproducible tool installation

Pin tool versions, source revisions, checksums and Python dependency lock; setup must be local and fail on checksum/version mismatch.

### FR002 — CRAP gate

Generate coverage using existing tests and run poly-crap 0.8.2 per language. A function score `>=10`, missing/invalid coverage, or tool failure returns nonzero. Reports retain per-function evidence.

### FR003 — Duplication gate

Run the approved Dryer source revision against production paths. Any Jaccard candidate `>=0.8`, malformed candidate output, or tool error returns nonzero, notwithstanding Dryer’s normal exit code 0 for findings.

### FR004 — Mutation gates

Use Gremlins 0.6.0 for Go, Mutmut 3.8.0 for Python, and StrykerJS/core plus Vitest runner 10.1.1 for TypeScript. Only killed mutants count in the numerator. Keep all other generated outcomes in the denominator unless an explicitly reviewed exclusion is documented. Fail below 80% per language and fail on incomplete/malformed reports.

### FR005 — Baseline stop

Perform a Go dry-run upper-bound check first. If maximum possible score is below 80%, report `Failed` with the evidence and do not start expensive actual Go mutation tests or any UI/product-test changes.

### FR006 — Documentation and evidence

Record exact tool versions, commands, scope, thresholds, exclusions, local evidence paths and actual states in testing standards and the final report.

## Non-Functional Requirements

- Development-only dependencies; no runtime image/package impact.
- Local execution only; bounded, sequential mutation jobs; no unsafe source mutation.
- Fail closed on unknown statuses, missing files, wrong versions, report parsing errors or tool failures.
- Preserve user data and existing repository conventions; no database or multi-tenancy changes.

## Business Rules

- BR001 — CRAP `<10` per function.
- BR002 — Dryer Jaccard similarity `<0.8`.
- BR003 — Mutation score `>=80%` per language; killed/generated viable mutants, with unresolved outcomes treated conservatively as non-kills.
- BR004 — A below-floor baseline blocks UI implementation and test expansion; this delivery records the blocker rather than weakening the threshold.

## Primary Flow

1. Verify synchronization and working tree; preserve external work.
2. Set up pinned tools and generate wrapper boundary self-tests.
3. Run existing coverage suites and CRAP/duplication gates.
4. Run Go dry-run preflight; stop actual Go mutation if upper bound is below 80%.
5. Run other language mutation baselines only with existing product tests and bounded local resources.
6. Document exact results/states and stop UI work on any below-floor baseline.

## Error Cases

Missing tool, checksum mismatch, malformed report, unknown status, test failure, unsupported platform or score below threshold must produce a nonzero gate and explicit evidence; none may be reported as passing.

## Integrations / Data

No application API, runtime integration or database change. Tool downloads are pinned development artifacts; no secrets are used.

## Test Plan

Use `intent/gui-quality-gates_test_plan.md`. Test wrappers with synthetic boundary/status fixtures; run existing tests only. Playwright remains unconfigured under the previously approved exception and is not a passing gate.

## Acceptance Criteria

- All three gate families have deterministic local commands, documented scopes and thresholds.
- Go dry-run ceiling is recorded correctly as a failed baseline if below 80%.
- No GUI source or product-test change is made in this continuation.
- All executed checks have real local evidence; overall delivery remains blocked while any required gate fails.
