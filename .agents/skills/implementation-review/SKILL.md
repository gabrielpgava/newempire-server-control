---
name: implementation-review
description: "Reviews implementation for correctness, regressions, missing requirements, maintainability, security, and test coverage. Use after code changes and before final validation."
---

# Skill: Implementation Review

## Objective

Conduct a thorough technical review of the implementation prior to final validation. This skill acts as a Senior Engineer Reviewer.

Its goal is not to validate business requirements, nor validate PRD coverage (that belongs to `$validate-delivery`). Its objective is to validate the technical quality of the implementation.

---

## Mandatory References

* `AGENTS.md`
* `.ai/context/architecture.md`
* `.ai/context/coding-standards.md`
* `.ai/context/testing-standards.md`
* `.agents/skills/ub-mode/SKILL.md`
* Intent, PRD, Impact Analysis, ADR (when one exists)

## Input / Output

Input: `intent/<slug>.md`, `intent/<slug>_prd.md`, `intent/<slug>_impact.md`, plus the full implementation.
Output: `intent/<slug>_implementation-review.md`

---

## Process

1. **Read artifacts** — Intent, PRD, Impact Analysis, ADR.
2. **Review changes** — files created, modified, removed.
3. **Complexity** — is the implementation more complex than necessary? Classify as low/medium/high.
4. **Reuse** — does the code reuse existing implementations (services, utilities, components)? Reject unnecessary duplication.
5. **Stack and layer adherence** — per `.ai/context/coding-standards.md` and `.ai/context/architecture.md`. Reject business rules in the wrong layer (e.g., in an endpoint/controller or in the persistence layer).
6. **Data/database** — migrations present when required, appropriate indexes; are there N+1 queries, unnecessary queries, or loops hitting the database?
7. **Clean Code** — clear names, small functions/methods, well-defined responsibilities, absence of dead code. "Could another developer maintain this?"
8. **Security** — checklist: authentication, authorization, and permissions preserved; sensitive data protected; proper logging.
9. **Multi-tenancy** (when applicable) — checklist: tenant identifier validated, isolation preserved, no data leaks.
10. **Performance** — classify as low/medium/high.
11. **New dependencies** — were they strictly necessary? Does the gain justify the cost?
12. **Technical debt** — identify shortcuts/workarounds/limitations and document reason, impact, and remediation plan.
13. **Application of `$ub-mode`** — cross-check the diff against standards, Test Plan, and evidence: behavior validated, root cause addressed, refactoring kept within scope, and configured quality gates executed. Record for each gate the command/result/evidence or reason for absence/non-applicability. A missing or failing mandatory gate results in rejection, unless an exception is expressly approved and recorded in governance; pending non-mandatory gates remain as limitations in the Validation Report. Coverage, CRAP, duplication, and mutation do not substitute for one another.

---

## Quality Checklist

* [ ] architecture respected
* [ ] coding standards respected
* [ ] `$ub-mode` verified; gate outcomes and limitations recorded
* [ ] code reused
* [ ] security reviewed
* [ ] multi-tenancy reviewed (when applicable)
* [ ] performance reviewed
* [ ] dependencies reviewed
* [ ] technical debt identified

## Rejection Criteria

Architectural violation, business rules in the wrong layer, significant duplication, security or multi-tenancy failure, critical performance flaw.

## Approval Criteria

Implementation is simple, maintainable, secure, and adheres to the architecture.

---

## Final Classification

Technical quality (excellent/good/fair/poor), technical risk (low/medium/high), technical debt (none/low/medium/high).

## Final Verdict

Status (APPROVED / APPROVED WITH RESERVATIONS / REJECTED), rationale, recommendations.

## Next Step

If approved, execute `$security-review` and `$observability-review`, followed by `$validate-delivery`.

---

## Supreme Rule

Working code is not necessarily approved code. An implementation is only complete when it works, is sustainable, is secure, respects the architecture, and can be maintained by the team.
