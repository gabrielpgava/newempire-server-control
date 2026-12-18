# Impact Analysis Report

> This document identifies all potential impacts of the feature before implementation.
>
> No implementation must begin without a completed impact analysis.
>
> The goal is not to approve the solution. The goal is to discover what could break.

---

# Metadata

## Title

## Slug

## Date

## Author

## Intent

`intent/<slug>.md`

## PRD

`intent/<slug>_prd.md`

---

# Executive Summary

Summary of the proposed change.

---

# Estimated Complexity

## Technical

* Low / Medium / High / Very High

## Business

* Low / Medium / High / Very High

## Operational

* Low / Medium / High / Very High

---

# Impacted Systems/Modules

Check all affected systems, as listed in `.ai/context/architecture.md`.

| System/Module | Impact   |
| ------------- | -------- |
| [fill in]     | Yes / No |

---

# Impact per System/Module

For each impacted system, describe:

## [System Name]

### Impacted Components

### Impacted APIs/Contracts

### Risk

* Low / Medium / High — Rationale.

---

# Impact on Data / Database (when applicable)

## Impacted Structures

## New Structures

## Required Indexes

## Data Volume

## Risk

* Low / Medium / High

---

# Impact on Multi-Tenancy (when applicable)

* [ ] tenant identifier validated
* [ ] isolation preserved
* [ ] queries reviewed
* [ ] permissions reviewed

---

# Impact on Security

* [ ] authentication reviewed
* [ ] authorization reviewed
* [ ] permissions reviewed
* [ ] sensitive data protected
* [ ] appropriate logging

---

# Impact on Performance

Assess reads, writes, reports, dashboards, APIs as applicable.

## Risk

* Low / Medium / High

---

# Impact on Integrations

For each relevant external integration (see `.ai/context/architecture.md`), assess the impact.

---

# Operational Impact

Expected impact on support, operations, commercial/sales, finance — according to profiles defined in `.ai/context/business.md`.

---

# Impact on Customer / User

Describe per relevant user profile.

---

# Impact on Metrics

Assess impact (positive / neutral / negative) and justify, according to indicators defined in `.ai/context/business.md`.

---

# Identified Risks

## Risk 01

### Description

### Likelihood

* Low / Medium / High

### Impact

* Low / Medium / High

### Mitigation

---

# Potential Regressions

What could stop working?

## PR001

---

# Rollback Strategy

Describe what to do if implementation fails.

---

# Test Strategy

## Unit

## Integration

## E2E

---

# Implementation Approval

* [ ] Have all impacts been identified?
* [ ] Do risks have mitigations?
* [ ] Is there a rollback strategy?
* [ ] Are tests defined?

---

# Final Assessment

## Recommendation

* Implement
* Implement with adjustments
* Re-evaluate
* Do not implement

## Rationale

## Next Step

Execute `$architecture-review` before implementation.
