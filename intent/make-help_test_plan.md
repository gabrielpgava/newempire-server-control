# Test Plan: Discoverable Make Commands

## Metadata

- **Slug:** `make-help`
- **Date:** 2026-11-05
- **Author:** Agent
- **Intent:** `intent/make-help.md`
- **PRD:** `intent/make-help_prd.md`
- **Impact Analysis:** `intent/make-help_impact.md`

## Summary and Coverage

Validate the root Makefile's default target listing locally. This is a repository CLI change, not an application workflow; no database or running application is involved.

| Requirement/rule | Happy path | Alternative/error | Regression | Evidence |
|---|---|---|---|---|
| FR001 / BR001 / BR002 | Bare `make` exits 0 and includes each declared phony target exactly once. | `make help` prints the same list. | Confirm no other target recipe runs. | Captured command output and exit status. |
| FR002 | Run a non-invasive Make dry-run for an existing explicit target and confirm its recipe remains selected. | Unknown target retains Make's non-zero error behavior. | Review diff to ensure existing target recipes are unchanged. | Command output and diff review. |

## Executable Validation

### TC001 — Default target lists commands

- **Input:** `make`
- **Expected:** exit status 0; every name in the canonical phony target list appears once; output is limited to help text.
- **Evidence:** captured terminal output and status.

### TC002 — Explicit help is equivalent

- **Input:** `make help`
- **Expected:** same command listing as TC001.
- **Evidence:** captured terminal output.

### TC003 — Explicit target and unknown target regression

- **Input:** `make -n frontend` and a harmless unknown target invocation.
- **Expected:** dry-run selects the existing `frontend` recipe without executing it; unknown target exits non-zero.
- **Evidence:** captured output and exit statuses.

## Unit, Integration, E2E, Security, and Multi-Tenancy

- No separate unit/integration test suite exists for Makefile target listing; direct command assertions are the honest behavioral test.
- Application build, UI E2E, database, security-permission, and tenant-isolation tests are not applicable: application/runtime code and protected data are untouched.

## Quality Gates

- CRAP/complexity, duplication, and mutation gates are configured for Go, Python, and TypeScript scopes. They are **not applicable to this change** because only the Makefile and delivery documentation are in scope; none of those gate scopes is modified. This does not represent the existing baseline failures as passing.
- Do not run `make check`, release, or sandbox targets as validation; project standards document missing backing files for those targets.

## Evidence

Record output for TC001–TC003 in the validation report. No app build/environment startup is required for this tooling-only change.
