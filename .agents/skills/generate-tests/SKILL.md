---
name: generate-tests
description: "Generates a focused test plan for changes, including unit, integration, E2E, regression, and validation scenarios. Use after requirements and impact analysis to define verification work."
---

# Skill: Generate Tests

## Objective

Generate a comprehensive test strategy to validate the implementation, ensuring every requirement in the PRD has objective proof of functionality. No feature is considered complete without tests.

Every requirement must answer: "how will we prove this works?"

---

## Mandatory References

* `AGENTS.md`
* `.ai/context/testing-standards.md`
* `.ai/context/coding-standards.md`
* `.ai/context/architecture.md`
* Intent, PRD, Impact Analysis

## Input / Output

Input: `intent/<slug>.md`, `intent/<slug>_prd.md`, `intent/<slug>_impact.md`
Output: `intent/<slug>_test_plan.md`, using `.ai/templates/test_plan_template.md`

---

## Process

1. **Read the PRD** and extract FRs (functional requirements), BRs (business rules), and NFRs (non-functional requirements).
2. **Map coverage** — for each requirement, "how will it be validated?"
3. **Test matrix** — for each FR, generate happy path, alternative scenario, and error scenario, with expected evidence.
4. **Unit tests** — mandatory for every new or modified business rule. Question: "which rule is being validated?"
5. **Integration tests** — mandatory whenever there is inter-layer integration or interaction with databases/external services. If accessing a database, use exclusively the authorized database in `.ai/context/testing-standards.md`.
6. **E2E tests** — use the tool defined in `.ai/context/testing-standards.md`. Mandatory for changes with visual or workflow impact. Before execution: run the build for the affected project (command in `.ai/context/testing-standards.md`); if it fails, stop.
7. **Regression** — "what could stop working?" Create a specific scenario for each risk raised in the Impact Analysis.
8. **Multi-tenancy** (when applicable) — scenario ensuring that one tenant cannot view another tenant's data.
9. **Security** — scenario ensuring that an unauthorized user cannot access protected resources.
10. **Performance** (when applicable) — scenarios for volume-sensitive queries, reports, or dashboards.
11. **`$ub-mode` standards** — anticipate behavioral tests prior to fixes where applicable, refactoring regression tests, and gates configured in `.ai/context/testing-standards.md`. For each gate, record command/version, scope, threshold, requirement level, and expected evidence; absence or non-applicability must have explicit rationale and limitations, never automatic approval. For work without executable behavior, define verification suited to the artifact instead of artificial tests.

---

## Minimum Coverage

Functional requirements: 100%. Business rules: 100%. Multi-tenancy (when applicable): 100%. Security: 100%.

---

## Checklist

* [ ] All FRs covered
* [ ] All BRs covered
* [ ] Positive and negative scenarios defined
* [ ] Regression defined
* [ ] Multi-tenancy defined (when applicable)
* [ ] Security defined
* [ ] E2E defined when applicable

## Rejection Criteria

FR or BR without tests, absence of negative scenarios, missing regression coverage, missing security or multi-tenancy validation when applicable.

## Approval Criteria

Every requirement and rule has test coverage; every validation has defined expected evidence.

---

## Next Step

After implementation, execute the tests from this plan and proceed to `$validate-delivery`.

---

## Supreme Rule

If a requirement lacks a test, it lacks evidence. Without evidence, there is no guarantee of correct operation. Every requirement must be tested.
