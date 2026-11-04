# Test Plan

> This document translates the PRD into verifiable test scenarios. No requirement is considered covered without a test scenario here and evidence of actual execution.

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

## Impact Analysis

`intent/<slug>_impact.md`

---

# Summary

Summary of what will be validated.

---

# Coverage Matrix

For each Functional Requirement in the PRD, map the test scenarios.

| FR    | Happy Path    | Alternative Scenario | Error Scenario   | Expected Evidence   |
| ----- | ------------- | -------------------- | ---------------- | ------------------- |
| FR001 | TC001         | TC002                | TC003            | [log/screenshot/…]  |

---

# Unit Tests

Mandatory for every new or modified business rule.

## TC001

### Validated Rule

### Input

### Expected Result

---

# Integration Tests

Mandatory when there is integration between layers (service + persistence, endpoint + business rule) or with external systems.

If the test accesses a database, use exclusively the authorized test database in `.ai/context/testing-standards.md`. Any divergence blocks the test.

## TC0XX

---

# E2E Tests

Mandatory for changes with visual or workflow impact. Tool defined in `.ai/context/testing-standards.md`.

Before execution: run the build of the affected project; if it fails, abort.

## TC0XX

---

# Regression Tests

What could stop working after this change? Create a specific scenario for each risk identified in the Impact Analysis.

## TC0XX

---

# Multi-Tenancy (when applicable)

## TC0XX

User/tenant A cannot view data from tenant B.

---

# Security

## TC0XX

User without permission cannot access protected resource.

---

# Performance (when applicable)

Scenarios for queries, reports, or dashboards sensitive to volume/latency.

---

# Evidence

For each executed test, indicate where the evidence (log, screenshot, video, command output) is recorded.

---

# Checklist

* [ ] All FRs covered
* [ ] All BRs covered
* [ ] Positive and negative scenarios defined
* [ ] Regression defined
* [ ] Multi-tenancy defined (when applicable)
* [ ] Security defined
* [ ] E2E defined when applicable

---

# Next Step

After implementation, execute the tests from this plan with real evidence and proceed to `$implementation-review` and `$validate-delivery`.
