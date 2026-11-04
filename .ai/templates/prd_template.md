# Product Requirements Document (PRD)

> This document describes in detail the solution to be implemented.
>
> The PRD is derived from an approved Intent. Code must be validated against this document.
>
> In case of conflict: Intent → PRD → Code.

---

# Metadata

## Title

[Feature name]

## Slug

[feature-slug]

## Date

[YYYY-MM-DD]

## Author

[User | Agent | Developer]

## Origin

Related Intent: `intent/<slug>.md`

## Status

* Draft
* In Review
* Approved
* Implemented
* Validated
* Cancelled

---

# Executive Summary

Summary description of the feature, main objective, and delivered value.

---

# Problem

Summary of the problem described in the Intent.

---

# Objectives

## Primary Objective

## Secondary Objectives

## Non-Functional Objectives

Examples: improve performance, reduce support tickets, simplify workflow.

---

# Scope

## In Scope

List explicitly.

## Out of Scope

List explicitly. Anything not listed here must be considered out of scope.

---

# Impacted Personas/Profiles

Describe impact per relevant profile (see `.ai/context/business.md`).

---

# Impacted Systems/Modules

Check all involved systems and modules (see `.ai/context/architecture.md`).

---

# Functional Requirements

Every requirement must be testable.

## FR001

### Name

### Description

### Acceptance Criteria

* [ ]
* [ ]

## FR002

### Name

### Description

### Acceptance Criteria

* [ ]
* [ ]

---

# Non-Functional Requirements

## NFR001 - Performance

Description and expected metrics.

## NFR002 - Security

Description.

## NFR003 - Multi-Tenancy

Description — mandatory when the project is multi-tenant (see `.ai/context/architecture.md`).

## NFR004 - Compatibility

Description.

## NFR005 - Observability

Description. Required logs and monitoring.

---

# Business Rules

## BR001

## BR002

---

# Primary Flow

Describe step by step.

## Step 1

## Step 2

---

# Alternative Flows

## AF001

---

# Error Cases

## EC001

Condition. Expected behavior.

---

# UX / Interface

## Objective

Describe expected user experience.

## Screen Changes

## Messages

## Responsiveness / Accessibility

---

# Integrations

## Involved Systems

## Impacted APIs

## Impacted Contracts

---

# Data / Database (when applicable)

## Impacted Structures

## New Structures

## Migration

Mandatory for any structural change (see `.ai/context/coding-standards.md`).

---

# Technical Impact

Describe per relevant system/module (see `.ai/context/architecture.md`).

---

# Security

Mandatory checklist:

* [ ] tenant/permission validation
* [ ] authentication/authorization validation
* [ ] protection against unauthorized access
* [ ] sensitive data protection
* [ ] appropriate logging

---

# Multi-Tenancy (when applicable)

Mandatory checklist:

* [ ] tenant identifier validated
* [ ] isolation guaranteed
* [ ] no query crosses tenants

---

# Migration Strategy

## Required?

* Yes
* No

## Description

## Rollback

---

# Test Plan

Mandatory — see `.ai/context/testing-standards.md`.

## Unit Tests

## Integration Tests

## E2E Tests

---

# Expected Evidence

List: screenshots, videos, logs, reports, command outputs.

---

# Acceptance Criteria

The feature will only be considered complete when:

* [ ] All FRs implemented
* [ ] All BRs implemented
* [ ] Tests created and executed
* [ ] Build executed successfully
* [ ] Validation Report approved

---

# Rejection Criteria

The feature must be rejected if there are unimplemented requirements, ignored business rules, critical defects, or absence of tests/validation where applicable.

---

# Known Risks

---

# Dependencies

---

# Open Questions

---

# PRD Approval

* [ ] Is the scope clear?
* [ ] Are the acceptance criteria clear?
* [ ] Are the requirements testable?
* [ ] Is it ready for implementation?

---

# Next Steps

1. `$impact-analysis`
2. `$architecture-review`
3. `$business-review`
4. implementation
5. `$generate-tests`
6. `$validate-delivery`
