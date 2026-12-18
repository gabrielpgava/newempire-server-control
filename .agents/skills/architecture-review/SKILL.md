---
name: architecture-review
description: "Reviews a planned change for architectural adherence, stack conventions, multi-tenancy, security, performance, and compatibility. Use before implementation or when architectural risk is identified."
---

# Skill: Architecture Review

## Objective

Validate whether the proposed solution respects the project's official architecture, described in `.ai/context/architecture.md`.

This skill acts as a Senior Software Architect. Its mission is not to find the perfect architecture — it is to prevent unnecessary architectural changes.

## Core Principle

Existing architecture takes precedence over idealized architecture.

---

## Mandatory References

* `AGENTS.md`
* `.ai/context/architecture.md`
* `.ai/context/coding-standards.md`
* `.ai/context/business.md`
* Intent, PRD, Impact Analysis

## Input

`intent/<slug>.md`, `intent/<slug>_prd.md`, `intent/<slug>_impact.md`

## Output

`intent/<slug>_architecture-review.md`

---

## Process

1. **Understand the solution** — read Intent, PRD, Impact Analysis.
2. **Identify the correct module/system** — cross-reference against `.ai/context/architecture.md`. Mandatory question: "is the change being proposed in the right place?"
3. **Reuse** — does a similar implementation already exist? Reuse takes precedence over creation.
4. **Complexity** — classify as low/medium/high; does a simpler solution exist?
5. **Stack adherence** — validate against the conventions described in `.ai/context/coding-standards.md` (layers, naming, framework). Reject business rules in the wrong layer (e.g., in a controller/endpoint instead of a service).
6. **Data/database** — does the change require a migration? Is there an impact on query performance?
7. **New dependencies** — can the problem already be solved with what exists? Does the gain justify the cost? Can the team maintain it?
8. **Technical debt** — does the solution introduce technical debt? If so, document reason, impact, and remediation timeline.
9. **ADR necessity** — see `.agents/skills/domain-modeling/ADR-FORMAT.md` and Step 4 of `$impact-analysis`.

---

## Architectural Checklist

* [ ] correct module/system identified
* [ ] reuse evaluated
* [ ] complexity evaluated
* [ ] adherence to stack and project conventions
* [ ] dependencies evaluated
* [ ] technical debt evaluated

## Rejection Criteria

Simpler solution exists, unnecessary duplication, unnecessary framework/dependency, architectural break, excessive coupling.

## Approval Criteria

Solution respects existing architecture, is simple, maintainable, compatible, and reusable.

---

## Final Verdict

Classify: APPROVED / APPROVED WITH RESERVATIONS / REJECTED, with rationale and recommendations.

## Next Step

If approved, execute `$business-review`.

---

## Supreme Rule

The best code is not the most modern one. It is the one that solves the problem while respecting the existing architecture. Every abstraction must justify itself. Every complexity must pay for itself. Every architectural change must be treated as an exception.
