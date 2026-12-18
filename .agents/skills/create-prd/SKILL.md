---
name: create-prd
description: "Creates a PRD from an approved Intent, translating business needs into requirements, rules, acceptance criteria, and constraints. Use when the request requires product specifications prior to implementation."
---

# Skill: Create PRD

## Objective

Transform an approved Intent into a complete, detailed, testable, and implementable Product Requirements Document (PRD).

The PRD is the official source of truth for implementation. Every implementation must be validated against the PRD.

---

## Mandatory References

* `AGENTS.md`
* `.ai/context/business.md`
* `.ai/context/architecture.md`
* `.ai/context/coding-standards.md`
* `.ai/context/testing-standards.md`
* The associated Intent

## Input

`intent/<slug>.md`

## Output

`intent/<slug>_prd.md`, using `.ai/templates/prd_template.md`.

---

## Responsibilities

Detail the solution; define functional requirements, non-functional requirements, and business rules; define acceptance criteria; define test strategy; define scope and out of scope.

## Out of Scope for this Skill

Implement code, create migrations, modify databases, choose specific classes, write tests.

---

## Process

### Step 1 — Read the Intent

Understand problem, context, objective, impact, risks.

### Step 2 — Validate Intent Quality

If the Intent does not clearly answer what problem exists, who is impacted, and what result is expected, stop and request refinement. Never generate a PRD from an incomplete Intent.

### Step 3 — Define Scope

What will be done, and explicitly what will NOT be done.

### Step 4 — Functional Requirements

Every observable behavior becomes an FR, with identifier, description, and acceptance criteria.

Poor: "The system should be fast." Good: "FR005 — The system must display [result] within N seconds."

### Step 5 — Business Rules

Every rule receives an identifier (BR001, BR002, … / RN001, RN002, …), objective, verifiable, and independent.

### Step 6 — Non-Functional Requirements

Mandatory evaluation: performance, security, observability, compatibility, and when the project is multi-tenant (see `.ai/context/architecture.md`), tenant isolation and permission validation.

### Step 7 — Flows

Happy path (step by step), alternative flows, error cases.

### Step 8 — Impacted Systems/Modules

Check against `.ai/context/architecture.md` and mark all affected components.

### Step 9 — Test Strategy

For each FR, define positive and negative scenarios, per `.ai/context/testing-standards.md`. Include E2E scenarios when there is visual or workflow impact, and account for the fact that implementation will be validated using the build command defined in `.ai/context/testing-standards.md`.

---

## Acceptance Criteria

Every requirement must have objective criteria. Poor: "User-friendly interface." Good: "The user can complete [action] in N steps, without errors."

---

## PRD Quality Checklist

* [ ] All FRs have an identifier and acceptance criteria
* [ ] All BRs have an identifier
* [ ] Happy path, alternative flows, and error cases defined
* [ ] Impacted systems identified
* [ ] Tests defined
* [ ] Multi-tenancy analyzed (when applicable)
* [ ] Security analyzed
* [ ] Out of scope defined

## Rejection Criteria

Ambiguous or untestable requirement, missing business rule, missing acceptance criteria, missing impact analysis.

## Approval Criteria

Another developer or agent can implement without questions; QA can validate without questions.

---

## Mandatory Heuristics

Does this solve the original problem? Does it add unnecessary complexity? Is there a simpler solution? Is there an impact on existing users/data/integrations?

---

## Produced Artifact

`intent/<slug>_prd.md`, ready for `$impact-analysis`.

---

## Supreme Rule

Implementation quality will never exceed the quality of the PRD. An incomplete PRD inevitably generates incomplete code. Before writing code, make the PRD impossible to interpret ambiguously.
