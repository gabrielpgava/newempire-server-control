# Architecture Decision Record (ADR)

> This document records relevant architectural decisions for the project.
>
> The objective is to preserve the context of the decision for future maintenance. ADRs do not describe features — ADRs describe decisions.
>
> For small and reversible decisions, use the lightweight format described in `.agents/skills/domain-modeling/ADR-FORMAT.md` instead of this full template. Use this full template for larger decisions that benefit from documenting evaluated alternatives.

---

# Metadata

## ADR

ADR-XXXX

Consult `docs/adr/README.md` for the next available number before creating the file. Never reuse a number already recorded in that index.

## Title

## Date

[YYYY-MM-DD]

## Author

[User | Agent | Developer]

## Status

* Proposed / Approved / Implemented / Superseded / Deprecated

## Related

Intent: `intent/<slug>.md`
PRD: `intent/<slug>_prd.md`
Impact Analysis: `intent/<slug>_impact.md`

---

# Executive Summary

Summary of the decision.

---

# Context

Describe the scenario that motivated the decision: what problem/limitation/need existed.

---

# Problem

Clearly describe the problem.

---

# Objectives

What does the decision seek to achieve?

---

# Constraints

Describe known constraints (technical, schedule, cost, compatibility).

---

# Options Considered

## Option A

### Advantages

### Disadvantages

## Option B

### Advantages

### Disadvantages

---

# Decision

Clearly describe the chosen decision.

---

# Rationale

Why was this option chosen? Why were the other options discarded?

---

# Expected Impacts

## Positive

## Negative

---

# Architectural Impact

Describe impact per relevant system/module (see `.ai/context/architecture.md`).

---

# Impact on Security

---

# Impact on Multi-Tenancy (when applicable)

---

# Impact on Performance

---

# Technical Debt

Does the decision incur technical debt? If so, describe reason, impact, and future plan.

---

# Consequences

## Short Term

## Medium Term

## Long Term

---

# Risks

## Risk 01

Description. Mitigation.

---

# Rollback Plan

Describe what to do if the decision needs to be reversed.

---

# Review Criteria

When should this ADR be revisited? (e.g., user growth, technology migration, new performance issue)

---

# Final Decision

## Status

* Approved / Rejected

## Final Rationale

---

# Lessons Learned

To be filled in later — what did we learn after implementation?

---

# Golden Rule

Every relevant architectural decision must have an ADR. If someone asks "why did we do this?", the answer must be in this document.
