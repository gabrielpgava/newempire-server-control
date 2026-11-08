# Architecture Decision Record (ADR)

## Metadata

**ADR:** ADR-0001\
**Title:** Project-wide quality gates\
**Date:** 2026-11-04\
**Author:** Agent\
**Status:** Approved\
**Related:** `intent/gui-quality-gates.md`, `intent/gui-quality-gates_prd.md`, `intent/gui-quality-gates_impact.md`

## Executive Summary

Adopt pinned local development tools to enforce CRAP, structural duplication and mutation score across Go, Python and TypeScript, using the existing language-specific test suites.

## Context and Problem

The project requires CRAP `<10`, duplication similarity `<0.8`, and mutation testing, but had no configured commands or compatible tools. A single cross-language mutation engine was not mature enough for all three current stacks; tool-native denominators also differ and can silently omit statuses.

## Objectives and Constraints

Use reproducible, local-only, development-scoped tooling; retain the approved strict thresholds; keep source trees safe; report every non-killed status; do not weaken gates to complete the pending GUI work. No Makefile change, production dependency, cloud run or product-test expansion.

## Options Considered

### Option A — Single companion tool suite

Advantages: fewer commands, common implementation. Disadvantages: companion mutation tool has known maturity/Go reporting concerns; Dryer’s normal exit code does not enforce findings; source installs require extra pinning.

### Option B — Language-appropriate pinned tools with common wrappers (chosen)

Advantages: uses Go-, Python- and Vitest-compatible mutators and an explicitly chosen multi-language CRAP tool; preserves current test frameworks. Disadvantages: more configuration and wrapper maintenance; some tools have low adoption or 0.x status.

## Decision

- CRAP: poly-crap 0.8.2 for Go/TypeScript/Python, `--threshold 9.99 --fail-above --min 0`.
- Duplication: Dryer at commit `66ff6d21a42c04afcad89c78a80066176d1294b0`; lock all Python dependencies and fail wrapper on any reported Jaccard score `>=0.8`.
- Mutation: Gremlins 0.6.0 for Go, Mutmut 3.8.0 for Python, StrykerJS/core and Vitest runner 10.1.1 for TypeScript.
- Per-language floor: `killed / generated mutants >=80%`; only killed is a kill. Survivors, timeouts, uncovered, skipped, suspicious, untested and unknown outcomes remain non-kills/denominator unless a non-viable/equivalent exclusion is manually reviewed and reasoned.
- Run Go dry-run first. If its best possible score is below 80%, mark the gate failed and do not start full Go mutation, UI changes or product-test expansion.

## Rationale and Expected Impacts

This hybrid matches existing language and test stacks, while explicit wrappers normalize inconsistent native status formulas. The setup is development-only and does not affect the embedded UI or deployed Go binary. Maintenance cost and tool maturity are accepted because the project’s existing standards make these gates mandatory.

## Security, Performance and Multi-tenancy

Verify release checksums and pin Git/Python/NPM dependencies. Do not expose secrets. Run mutation sequentially and on copies/temp workspaces; keep reports ignored. No tenant or production data is involved.

## Technical Debt and Risks

Poly-crap is new/low-adoption; Dryer has no release tag and needs full dependency locking; Gremlins is v0.x. Keep versions pinned, add parser boundary tests, record limitations, revisit on incompatible releases or upstream fixes. Avoid broadening allowed exclusions to obtain a passing score.

## Rollback Plan

Revert only the delivery’s tooling/config/docs and remove only generated files proven owned by this task. No application migration or runtime rollback.

## Review Criteria

Revisit if an upstream release fixes the immaturity gaps, project language/test stack changes, or gate runtime becomes unsafe. Do not revise threshold without renewed owner decision.

## Final Decision

Approved by the user’s explicit selection of tools, thresholds and stop rule.
