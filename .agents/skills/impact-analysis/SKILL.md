---
name: impact-analysis
description: "Analyzes technical, product, business, data, security, and operational impacts of a change. Use before Architecture Review or implementation to uncover risks and affected modules."
---

# Skill: Impact Analysis

## Objective

Identify all technical, operational, functional, and business impacts of a change before implementation.

It does not validate requirements. It uncovers: what will be affected, what could break, what risks exist, and which systems must be considered.

---

## Mandatory References

* `AGENTS.md`
* `.ai/context/business.md`
* `.ai/context/architecture.md`
* `.ai/context/coding-standards.md`
* `.ai/context/testing-standards.md`
* Associated Intent and PRD

## Input

`intent/<slug>.md`, `intent/<slug>_prd.md`

## Output

`intent/<slug>_impact.md`, using `.ai/templates/impact_analysis_template.md`.

---

## Process

1. **Understand the change** — read Intent and PRD.
2. **Identify impacted systems/modules** — review each item listed in `.ai/context/architecture.md` and mark yes/no.
3. **Identify impacted users/roles** — review the roles from `.ai/context/business.md`.
4. **Evaluate production impact** — how does this affect users/clients currently using the system? Does it alter behavior, workflow, or require training?
5. **Evaluate compatibility** — is there a risk of breaking an existing API, contract, or integration?
6. **Evaluate multi-tenancy** (when applicable) — tenant identifier, queries, and permissions affected.
7. **Evaluate security** — authentication, authorization, permissions, sensitive data, logging.
8. **Evaluate data/database** — new structures, indices, volume, query performance degradation risk.
9. **Evaluate performance** — reads, writes, reports, dashboards, APIs.
10. **Evaluate operational impact** — support, finance, sales, or whatever is relevant per `.ai/context/business.md`.
11. **Evaluate impact on metrics** defined in `.ai/context/business.md`.
12. **Identify potential regressions** — "what could stop working?"
13. **Define rollback strategy**.

Every identified risk must include description, probability, impact, and mitigation.

---

## Mandatory Checklist

* [ ] Impacted systems identified
* [ ] Impacted users identified
* [ ] Impacted modules identified
* [ ] Multi-tenancy analyzed (when applicable)
* [ ] Security analyzed
* [ ] Database analyzed
* [ ] Performance analyzed
* [ ] Regressions identified
* [ ] Rollback strategy defined

## Rejection Criteria

Ignoring impacted systems, production users, multi-tenancy, security, or potential regressions.

## Approval Criteria

All impacts visible, all risks documented, mitigation and rollback plans established.

---

## ADR Decision

Finally, answer: does this change require an ADR? Criteria (see also `.agents/skills/domain-modeling/ADR-FORMAT.md`): significant new data structure, new integration, architectural modification, authentication/authorization/multi-tenancy change, significant new dependency, deliberate technical debt.

---

## Next Step

If approved, execute `$architecture-review`.

---

## Supreme Rule

Every change seems simple until someone discovers who else depends on it. The mission of this skill is to uncover that before production.
