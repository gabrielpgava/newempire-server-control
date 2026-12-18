# Intent Template

> This document describes the understanding of the business need.
>
> No implementation must begin without an approved Intent.
>
> The Intent describes the problem. The PRD describes the solution.

---

# Metadata

## Title

[Short feature name]

## Slug

[feature-slug]

## Date

[YYYY-MM-DD]

## Author

[User | Agent | Developer]

## Status

* Draft
* Under Analysis
* Approved
* Cancelled
* Superseded

---

# Executive Summary

Describe in a few lines what is being requested.

---

# Problem

## Core Problem

What real problem is being faced? Describe without proposing a solution.

## Symptoms

What symptoms indicate the existence of this problem? (e.g., excessive support tickets, rework, operational slowness, user drop-off)

## Evidence

What evidence supports the existence of the problem? (support tickets, complaints, metrics, feedback, operational observations)

---

# Business Context

Describe the context required to understand the request, consulting `.ai/context/business.md`.

Mandatory questions:

* Why is this important?
* What happens today?
* What happens if nothing is done?

---

# Objective

What outcome do we wish to achieve? Do not describe implementation; describe the outcome.

Bad: "Add payment button."
Good: "Make payment easier for the end user."

---

# Expected Benefits

Describe per relevant persona/user profile (defined in `.ai/context/business.md`).

---

# Impacted Users

Check all user profiles involved (see `.ai/context/business.md`).

---

# Impacted Modules/Systems

Check all impacted modules and systems/repositories (see `.ai/context/architecture.md`).

---

# Current Process

Describe how the user currently performs the activity, step by step.

---

# Pain Points of Current Process

List issues in the current workflow.

---

# Expected Outcome

Describe how the ideal scenario should work, without detailing implementation.

---

# Constraints

## Technical

## Operational

## Financial

## Legal

---

# Known Business Rules

List known rules with an identifier.

Example:

BR001 — [rule description]

---

# Assumptions

What assumptions are being made?

---

# Risks

## Technical Risks

## Operational Risks

## Product Risks

## Regression Risks

---

# Expected Impact on Metrics

Assess impact (positive / neutral / negative) on relevant indicators defined in `.ai/context/business.md` (e.g., churn, retention, activation, revenue, support load).

---

# Success Criteria

The feature will be considered successful when:

## SC001

## SC002

---

# Non-Implementation Criteria

List situations or conditions that would invalidate the need.

---

# Alternatives Considered

What alternatives have already been evaluated?

---

# Open Questions

List unanswered questions or unresolved doubts.

---

# Intent Approval

* [ ] Does the Intent clearly describe the problem?
* [ ] Is there business value?
* [ ] Is the objective clear?
* [ ] Is it ready to generate a PRD?

---

# Next Step

If approved, generate `intent/<slug>_prd.md` with `$create-prd`.
