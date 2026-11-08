# Implementation Review

**Intent:** `intent/gui-quality-gates.md`\
**PRD:** `intent/gui-quality-gates_prd.md`\
**Impact:** `intent/gui-quality-gates_impact.md`\
**Date:** 2026-11-05

## Scope and Technical Quality

The change is confined to local development tooling, dev dependencies, lock/configuration, and quality documentation. Runtime Go packages, application UI source, API, database, authorization, installer behavior, and product tests were not changed. Existing Go, Python, and Vitest runners are reused; no new runtime dependency or service abstraction was added.

**Complexity:** Medium. Three language-specific toolchains require wrappers and normalizers, but this follows the approved ADR and existing test stack.\
**Technical quality:** Good for the intended tooling scope.\
**Technical risk:** High for delivery acceptance because every measured mandatory baseline is below its approved threshold; low/medium for runtime regression because no application behavior changed.\
**Technical debt:** Medium, primarily pinned-tool maturity and ongoing lockfile/wrapper upkeep.

## Review Findings

- Tool versions and source revisions are pinned; Python dependencies are locked and frontend mutation tools are dev-only.
- CRAP, Dryer, and mutation report parsing fail closed on invalid/unknown reports. Mutation scoring counts only killed mutants.
- Go Gremlins uses a bounded allowlisted temporary copy for both dry-run and any eligible actual run. The copier excludes data/cache/dependency directories, rejects symlinks, and preserves only tracked `internal/secrets` Go source/tests needed to compile. The copied workspace passed the full Go race suite.
- Python mutation uses an isolated copy; TypeScript uses Stryker copy mode. Reports remain in ignored `.quality/`; the Go temp workspace has exact-path EXIT cleanup.
- Reuse is appropriate: existing Go, unittest, and Vitest suites run without product-test expansion. The shared Python copier is small, and its default behavior remains compatible with the existing Mutmut caller.
- No migration or database review is applicable. No multi-tenancy surface is present in this tooling change.

## Gate and Test Evidence

| Check | Result |
|---|---|
| Quality helper tests | **Passed:** 16 tests |
| Existing regression suite | **Passed:** `make test` (Vitest 8 files/108 tests; Python 18 script tests and 50 deploy tests, 3 skipped; Go race suite; typecheck and Vite build) |
| Copied Go workspace | **Passed:** `go test -race -count=1 -timeout=5m ./...` |
| Go build | **Passed:** built to temporary output; existing `bin/new-empire-control` preserved |
| Go mutation preflight | **Failed safely:** 76.63% maximum; exit 2; full mutation did not start. `.quality/reports/mutation/gremlins-go-dry-summary-20261105T171607Z-78835.json` |
| Python mutation | **Failed baseline:** 0/2,262 killed (0%). `.quality/reports/mutation/mutmut-python-summary-20261105T004411Z-3170.json` |
| TypeScript mutation | **Failed baseline:** 1,707/4,327 killed (39.45%). `.quality/reports/mutation/stryker-typescript-summary-20261105T004919Z-14852.json` |
| CRAP | **Failed:** all three languages. `.quality/reports/coverage/crap-{go,python,typescript}-20261105T004717Z-13603.json` |
| Dryer | **Failed:** 30 candidates at or above 0.8. `.quality/reports/duplication/summary-20261105T000614Z-91184.json` |
| Wrapper syntax and diff | **Passed:** `bash -n scripts/quality/mutation.sh`, `git diff --check` |

## Risks and Technical Debt

- poly-crap has low adoption, Dryer is pinned to an unreleased commit, and Gremlins is 0.x. Pins and self-tests mitigate compatibility drift but do not remove maintenance risk.
- Go’s full mutation score remains unmeasured because the approved preflight stop rule correctly blocks a run below 80%; do not bypass it.
- Temporary workspaces are cleaned on normal exit/signals handled by the shell, but an uncatchable termination can leave a temp directory. No application data is included by the allowlist.
- `.quality/` evidence is local and ignored; it must be retained when needed for audit and is not published by this change.

## Verdict

**Status: REJECTED.** The implementation is structurally aligned with the architecture and the safety stop works, but the mandatory CRAP, duplication, and mutation gates fail their approved baselines. No exception authorizes weakening thresholds. Do not expand UI or product tests under this Intent. Reconsider delivery only after the owner authorizes an in-scope baseline remediation and the same gates pass.
