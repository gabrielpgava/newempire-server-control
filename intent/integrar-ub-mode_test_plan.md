# Test Plan — integrar-ub-mode

Date: 2026-10-31. References: [PRD](integrar-ub-mode_prd.md), [Impact Analysis](integrar-ub-mode_impact.md).

| Requirement | Positive Scenario | Negative / Regression Scenario | Evidence |
|---|---|---|---|
| FR001 | Valid skill with pinned source | Incomplete frontmatter; improper instructions for installation/cleanup | quick_validate and documentation review |
| FR002 | Invocation of ub-mode across designated stages | Skill missing from list or implementation lacking standards review | Audit script and review of integration touchpoints |
| FR003 | Configured gates include command, threshold, and evidence | Tool missing, failure, artificial test, documentation without runtime | Scenario evaluation during review; without claiming execution of external tools |
| FR004 | `done` in default mode; `pending` in `--template` | Standard `pending`, `in_progress`, unknown/missing/duplicate, invalid argument | Python subprocess tests |
| FR004 | Consistent structure passes in both modes | Duplicate/unindexed ADR, wrong suffix, unlisted skill continue failing | Temporary fixtures, without modifying actual repository |
| FR005 | README explains usage and limitations; delivery published | Report lacking evidence or pending publication blocked from final approval | Audit, diff, logs, and Git |

## Planned Execution

1. Create and run audit tests prior to implementation changes; observe failures for expected reasons.
2. Adjust audit script and re-run tests.
3. Run `bash -n scripts/governance-audit.sh`, `scripts/governance-audit.sh --template`, and `git diff --check`.
4. Run `quick_validate.py` from skill-creator for the local skill, using PyYAML in a temporary environment if needed.
5. Review scenarios: bug with meaningful test; documentation without code; missing mandatory gate; legacy code without out-of-scope refactoring; preservation of worktrees/credentials.

## Not Applicable and Limitations

Application build, database, multi-tenancy, UI, and E2E do not exist in this template. Crapper, Dryer, and Mutator were not configured nor will be installed in this delivery. Structural governance tests and scenario evaluations do not guarantee future compliance by every agent; they provide evidence of integration and its boundaries.

## Evidence

Actual results will be recorded in the Validation Report, including the expected failure of the default audit while bootstrap remains pending.
