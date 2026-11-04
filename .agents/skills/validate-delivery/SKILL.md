---
name: validate-delivery
description: "Validates a delivery against Intent, PRD, Impact Analysis, implemented behavior, tests, and release criteria. Use at the conclusion of a change, before marking the task complete."
---

# Skill: Validate Delivery

## Objective

Validate whether the delivered implementation fully satisfies the Intent, PRD, and project quality criteria. This is the final stage of the lifecycle — no feature is considered complete without this validation.

## Main Rule

Implementation is not the source of truth. The source of truth is: Intent → PRD → Code. In case of discrepancy, the PRD prevails.

---

## Mandatory References

* `AGENTS.md`
* `.ai/context/business.md`, `architecture.md`, `coding-standards.md`, `testing-standards.md`
* Intent, PRD, Impact Analysis, ADR (when one exists), Test Plan, Implementation Review

## Input / Output

Input: `intent/<slug>.md`, `intent/<slug>_prd.md`, `intent/<slug>_impact.md`, `intent/<slug>_test_plan.md`, `intent/<slug>_implementation-review.md`, plus the entire implementation.
Output: `intent/<slug>_validation_report.md`, using `.ai/templates/validation_report_template.md`.

## Applicability of Validations

Requirements for build, application tests, and running environment, including those in the criteria/checklists below, assume an executable target or an impact on its behavior/configuration. For purely documentation changes lacking such impact, accept reasoned non-applicability documented in the Test Plan/Validation Report and require evidence of verification for modified artifacts. Relevant mandatory gates, including documentation checks, remain blocking; unavailability does not justify non-applicability.

---

## Process

1. **Validate original problem** — does the implementation resolve the problem outlined in the Intent? Yes/partially/no.
2. **Validate objectives** — was the expected outcome achieved?
3. **Validate Functional Requirements** — for each FR: implemented (yes/no), evidence, notes. Every FR requires evidence (code, test, execution, screenshot, log).
4. **Validate Business Rules** — for each BR: satisfied (yes/no), evidence. Reject if any BR is not implemented.
5. **Validate Non-Functional Requirements** — security, multi-tenancy (when applicable), performance, compatibility, observability.
6. **Validate Build** — was it executed? Outcome success/failure. Without an executed build: STATUS = REJECTED.
7. **Governance audit** — if the delivery created or renamed an Intent, PRD, ADR, or skill, run `scripts/governance-audit.sh`. Failing script (exit code ≠ 0): STATUS = REJECTED until resolved.
   For template maintenance expressly authorized by the requester with bootstrap pending, use `scripts/governance-audit.sh --template`, recording authorization, mode, and outcome. This does not waive application bootstrap. In this application-free maintenance, application build/environment/E2E are not applicable with justification; execute verification of modified artifacts and scripts.
8. **Validate tests** — unit, integration, and E2E tests genuinely executed (not merely written). Reject if unexecuted, failing, or absent.
9. **Validate environment** — the application was actually run (not just compiled), per the procedure in `.ai/context/testing-standards.md`.
10. **Validate multi-tenancy** (when applicable) — tenant identifier validated, isolation preserved, no data leaks.
11. **Validate security** — authentication, authorization, permissions, sensitive data.
12. **Validate regressions** — compare Impact Analysis with actual results; did any foreseen regression occur?
13. **Validate evidence** — screenshots, videos, logs, tests, build. Without evidence, do not consider validated.
14. **Validate reintegration into main** — when the delivery uses a dedicated branch, confirm with Git evidence that the branch was updated with `origin/main` prior to the final merge, that the final commit exists on local `main`, and that `origin/main` was updated. See `$reintegrate-main`.
15. **Validate `$ub-mode`** — check Implementation Review and gate evidence against `.ai/context/testing-standards.md`. Require status, outcome or justification and limitations; missing/failing mandatory gate rejects without an expressly approved and recorded exception. Document unconfigured/non-applicable gates and impractical tests without fabricating approval.

---

## Approval Matrix

Intent, PRD, FR, BR, Security, Multi-Tenancy (when applicable), Build, Tests, Regression, Reintegration into Main — each item: OK / NOK.

## Final Checklist

* [ ] Intent and objectives satisfied
* [ ] All FRs implemented
* [ ] All BRs implemented
* [ ] Security validated
* [ ] Multi-tenancy validated (when applicable)
* [ ] Build executed
* [ ] Tests executed
* [ ] E2E executed when applicable
* [ ] Application executed
* [ ] Evidence collected
* [ ] Delivery branch merged into `main`, when applicable
* [ ] `origin/main` published with final merge, when applicable

## Rejection Criteria

Unimplemented FR or BR, failing build or tests, application not run, security or multi-tenancy failure, lack of evidence, unmerged/unpublished dedicated branch.

## Approval Criteria

All requirements and rules satisfied, all evidence present, all tests passing, verified reintegration when applicable.

---

## External Uncommitted Changes

Worktree changes not belonging to the current Intent do not by themselves fail the delivery, provided they were excluded from the commit and are recorded in the report for handling in a dedicated Intent.

---

## Final Verdict

Status: APPROVED / APPROVED WITH RESERVATIONS / REJECTED, with rationale, pending items, and recommendations.

---

## Supreme Rule

Implemented code does not mean delivered functionality. Delivered functionality means: problem solved, requirements satisfied, tests executed, evidence gathered, validation approved. Only then can the delivery be considered complete.
