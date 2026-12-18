# Intent

## Metadata

**Title:** GUI review and project quality gates\
**Slug:** `gui-quality-gates`\
**Date:** 2026-11-04\
**Author:** User / Agent\
**Status:** Approved

## Executive Summary

Review the operator panel for verified usability and safety issues, and establish the required project-wide quality gates. The approved baseline review found operational UI issues, but the user's later direction is to finish gate configuration only and hold all UI implementation and product-test expansion because the Go mutation ceiling is below the approved minimum.

## Problem

### Core Problem

Operators may be presented with enabled lifecycle actions while instance status is unknown, and mobile users may miss horizontally overflowed job data. Separately, mandatory project quality gates have no reproducible configuration, so changes cannot be consistently evaluated.

### Symptoms and Evidence

The approved Impeccable review of `web/src/pages/Dashboard.tsx` (snapshot `2026-11-04T01-27-17Z`) found: Start/Stop/Restart enabled on an unknown/503 status; no visible mobile scroll cue for the Jobs table at 390px; eight instance destinations grouped together; and a dense backup caveat. The review used mocked API states and did not validate the live backend. Project testing standards also identify CRAP, duplication and mutation testing as mandatory but unconfigured.

## Business Context

The panel serves self-hosted Minecraft operators. Trustworthy lifecycle controls and legible operational state protect server availability and reduce recovery/support work. Missing quality gates make regressions harder to detect. If no action is taken, the UI observations remain unresolved and required quality checks remain unavailable.

## Objective

Configure reproducible local quality gates for Go, Python and TypeScript using the user-approved tools and limits. Report the existing Go mutation upper bound. Do not implement UI changes or add/expand product tests in this continuation.

## Expected Benefits

Operators benefit from reliable gates before any later UI refinement; maintainers receive repeatable local evidence and explicit blockers instead of silent omissions.

## Impacted Users

Owner, admin, operator and viewer roles; this delivery changes development tooling only and does not change runtime permissions or user-facing behavior.

## Impacted Modules/Systems

Repository quality scripts/configuration, Go/Python/TypeScript test runners and quality documentation. The reviewed React dashboard remains unchanged in this continuation.

## Current Process and Pain Points

The existing `make test` covers current Go, Python and frontend tests, but the three required quality gates have no configured tools or thresholds. The dashboard review identified a safety-state issue and mobile readability issues. A Gremlins dry-run found a maximum possible Go score below the approved floor, so improving application tests to chase that metric is explicitly not authorized now.

## Expected Outcome

Every configured gate has a pinned tool, reproducible local command, scope, threshold, failure behavior and evidence. The Go blocker is reported accurately. UI work remains queued until a future authorization addresses the baseline.

## Constraints

### Technical

Use the approved exact versions and thresholds; keep tools development-only and run mutation tools sequentially on copied/temp trees. No Makefile edits, runtime dependency changes, UI edits or product-test expansion.

### Operational

Run locally only; preserve unknown/user-owned files; do not use production server data or run installer/network setup paths.

### Financial / Legal

Do not trigger cloud CI or spend on cloud services. Preserve project licenses and third-party notices.

## Known Business Rules

- BR001 — CRAP must be strictly below 10 per function.
- BR002 — Structural duplication similarity must be strictly below 0.8.
- BR003 — Mutation score must be at least 80% per language; only killed mutants count as kills. Survivors, timeouts, uncovered and unresolved outcomes are not kills. Exclude non-viable/equivalent cases only with a recorded review reason.
- BR004 — If any pre-change language baseline is below 80%, stop before UI implementation or product-test expansion unless the user explicitly changes direction.

## Assumptions and Risks

The selected tools can run locally on supported platforms; their maturity limitations are documented in the ADR. UI review evidence is mocked and not live-backend verification. Existing tests are used as-is; no new product tests are authorized.

## Expected Impact on Metrics

Operational reliability: positive in the long term; no immediate runtime behavior or product metric change. Maintenance cost increases modestly due to pinned development tools.

## Success Criteria

- SC001 — CRAP, duplication and mutation commands are reproducible and fail closed at approved thresholds.
- SC002 — Go’s 76.63% mutation upper bound is reported as a failed gate, not an actual mutation score; no UI fixes or product-test expansion are made.
- SC003 — All user-owned changes and runtime behavior remain untouched.

## Non-Implementation Criteria

No UI code, UI copy, server behavior, permissions, APIs, database schema, production dependency, or additional product tests may be changed in this continuation.

## Alternatives Considered

Use one cross-language companion suite versus individually selected language tools; the user approved a pinned hybrid stack to match language coverage and existing runners.

## Open Questions

None for the scoped gate configuration. UI remediation remains deferred pending future authorization and a viable mutation baseline.

## Intent Approval

Approved by the user through the explicit tool/threshold choices and later direction to finish gates only.
