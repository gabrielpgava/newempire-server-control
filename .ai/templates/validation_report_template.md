# Delivery Validation Report

> This document validates whether the implementation fully satisfies the Intent and the PRD.
>
> No feature is considered complete without this report.
>
> The goal is not to validate code. The goal is to validate delivery.

> For exclusively documentation work without an executable target/impact, record a substantiated non-applicability of build, environment, and application tests, pursuant to `$validate-delivery`. Require evidence of artifact verification. A missing or failing relevant mandatory gate is not "not applicable".

---

# Metadata

## Feature

## Slug

## Validation Date

## Responsible

## Intent

`intent/<slug>.md`

## PRD

`intent/<slug>_prd.md`

---

# Executive Summary

Summary of the implemented feature.

---

# Overall Status

* APPROVED
* APPROVED WITH RESERVATIONS
* REJECTED

---

# Intent Coverage

## Original Problem

## Was the problem solved?

* Yes / Partially / No

## Evidence

---

# PRD Coverage

## Total Functional Requirements

## Implemented Requirements

## Pending Requirements

## Coverage

[%]

---

# Functional Requirements Validation

## FR001

### Implemented

* Yes / No

### Evidence

### Notes

---

# Business Rules Validation

## BR001

### Satisfied

* Yes / No

### Evidence

---

# Non-Functional Requirements Validation

## Performance

Satisfied? Yes / No — Notes.

## Security

Satisfied? Yes / No — Notes.

## Multi-Tenancy (when applicable)

Satisfied? Yes / No — Notes.

## Compatibility

Satisfied? Yes / No — Notes.

## Observability

Satisfied? Yes / No — Notes.

---

# Multi-Tenancy Validation (when applicable)

* [ ] tenant identifier validated
* [ ] isolation preserved
* [ ] queries reviewed
* [ ] permissions reviewed
* [ ] no data leakage

---

# Security Validation

* [ ] authentication validated
* [ ] authorization validated
* [ ] permissions reviewed
* [ ] no sensitive data exposure
* [ ] appropriate logging

---

# Technical Validation

For each impacted system/module (see `.ai/context/architecture.md`):

## [System/Module]

Status: OK / NOK — Notes.

---

# Test Validation

## Unit Tests

Executed? Yes / No — Result.

## Integration Tests

Executed? Yes / No — Result.

## E2E Tests

Executed? Yes / No — Result.

---

# Test Evidence

## Screenshots / Videos / Logs

Links or paths.

---

# Build

## Build Executed

* Yes / No / Not Applicable — Rationale.

## Result

* Success / Failure / Not Applicable — Rationale.

---

# Validated Environment

## Project

## Environment

* Local / Staging / Production

---

# Reintegration into Main

## Delivery Branch

## Origin Main (SHA of `origin/main` used to sync)

## Integration Type

* Fast-forward / Merge commit / Direct change on main

## Final SHA of Main

## Publishing Evidence (`git push origin main`)

* Success / Failure — Notes.

---

# External Pending Items Outside Scope

List changes found in the worktree that do not belong to the current Intent. They do not cause delivery rejection when excluded from the commit and recorded here to be handled in their own Intent.

---

# Regressions Found

## RG001

Description. Status.

---

# Divergences Found

List any divergence between Intent, PRD, and code.

---

# Pending Items

---

# Generated Technical Debt

---

# Residual Risks

---

# Final Assessment

## Does the feature satisfy the Intent?

* Yes / Partially / No

## Does the feature satisfy the PRD?

* Yes / Partially / No

## Did all tests pass?

* Yes / No

## Is there any blocking risk?

* Yes / No

---

# Final Decision

## Status

* APPROVED
* APPROVED WITH RESERVATIONS
* REJECTED

## Rationale

---

# Release Checklist

* [ ] Intent satisfied
* [ ] PRD satisfied
* [ ] FRs implemented
* [ ] BRs implemented
* [ ] Build executed
* [ ] Tests executed
* [ ] E2E executed when applicable
* [ ] Multi-tenancy validated when applicable
* [ ] Security validated
* [ ] Validation Report approved
* [ ] Delivery branch merged into `main`, when applicable
* [ ] `origin/main` published with final integration, when applicable
* [ ] External uncommitted changes recorded or confirmed absent

---

# Supreme Rule

If a requirement is in the PRD and is not implemented: STATUS = REJECTED.

If tests were not executed: STATUS = REJECTED.

If there is a critical risk without mitigation: STATUS = REJECTED.

The implementation is only considered complete when the report is APPROVED.
