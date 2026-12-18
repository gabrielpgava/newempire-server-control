---
name: create-intent
description: "Transforms a raw request into a clear intent document focused on the problem, affected users, expected outcome, risks, and success criteria. Use prior to PRD or any implementation."
---

# Skill: Create Intent

## Objective

Transform a raw request into a clear, objective, and actionable intent document.

The Intent is the first mandatory step of the development lifecycle. No implementation may begin without an Intent. No PRD may be created without an Intent.

---

## Prerequisite

`.ai/context/project-status.md` must indicate `bootstrap: done`. If it does not, halt and run `$bootstrap-project` first.

---

## Mission

Understand the problem before discussing the solution.

This skill does not define requirements, nor does it define architecture. It uncovers:

* What is the problem?
* Who is affected?
* What outcome is expected?
* Why is this important?

---

## Mandatory References

Before executing, consult:

* `AGENTS.md`
* `.ai/context/business.md`
* `.ai/context/architecture.md`

---

## Input

A request: new feature, bug fix, integration, refactoring, operational change.

## Output

`intent/<slug>.md`, using `.ai/templates/intent_template.md`.

---

## Responsibilities

Understand the problem, the context, identify stakeholders, impact and risks, define objective and success criteria.

## Out of Scope for this Skill

Do not define architecture, data schemas, endpoints, classes, components, technologies, or implementation details. These belong to the PRD and subsequent stages.

---

## Process

1. Identify the real problem. Mandatory question: "What problem is being solved?"
2. Identify impacted users/roles, based on `.ai/context/business.md`.
3. Identify impacted modules/systems, based on `.ai/context/architecture.md`.
4. Identify the current workflow: how it works today, what the pain points are, where friction exists.
5. Identify the expected outcome. Mandatory question: "How will we know the problem has been solved?"
6. Identify technical, operational, product, and regression risks.
7. Define measurable success criteria.

Poor: "Improve user experience." Good: "Reduce the number of clicks required to complete action X."

---

## Mandatory Rules

1. Describe the problem, never the solution. Poor: "The system should have a button." Good: "The user struggles to complete the task."
2. Focus on outcomes, not technology.
3. Record sufficient context so another agent can generate a PRD without interviewing the user again.
4. Every assertion must be justified.

---

## Quality Checklist

* [ ] Problem is clear
* [ ] Context is clear
* [ ] Objective is clear
* [ ] Impacted users identified
* [ ] Impacted modules identified
* [ ] Risks identified
* [ ] Success criteria defined
* [ ] No implementation discussion present

## Rejection Criteria

Missing clear problem, only proposed solution present, missing context, objective, impact, or success criteria.

## Approval Criteria

Any developer or agent can generate a PRD from it without material ambiguities.

---

## Mandatory Heuristics

Why is this necessary? For whom? What happens today? What happens if nothing is done? Is there an operational alternative (no code)?

Product questions, adapted to metrics defined in `.ai/context/business.md`: does this reduce support/manual work? Does it increase perceived value? Does it improve retention/activation? Is the benefit greater than the complexity?

---

## Expected Output

Generate `intent/<slug>.md`, ready for `$create-prd`.

---

## Supreme Rule

The Intent exists to ensure we are solving the right problem. Implementing the wrong solution perfectly is worse than implementing nothing at all. Understanding the problem always takes precedence over writing code.
