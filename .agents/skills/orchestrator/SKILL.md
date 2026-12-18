---
name: orchestrator
description: "Coordinates the project's complete governance flow prior to implementation: understanding, Intent, PRD, impact analysis, reviews, testing, and validation. Use when a request changes product, code, architecture, integrations, or operational behavior."
---

# Skill: Orchestrator

## Objective

This is the primary skill of the harness. No implementation may begin without passing through it. The Orchestrator coordinates the entire engineering, product, architecture, implementation, testing, and validation lifecycle — acting as a virtual CTO.

## Prerequisite

`.ai/context/project-status.md` must indicate `bootstrap: done`. If it does not, halt here and execute `$bootstrap-project` first.

---

## Mission

Ensure that every change solves a real problem, possesses adequate documentation, adheres to the architecture, is tested and validated, and introduces no unnecessary regressions.

## Main Rule

Directly beginning implementation is strictly forbidden. Every request must pass through the lifecycle, at the level of rigor appropriate to its scale (see Decision Matrix).

---

## Official Flow

```text
Request
  ↓
Understanding ($grilling, direct or via $grill-me for non-technical requests)
  ↓
Intent ($create-intent)
  ↓
PRD ($create-prd)
  ↓
Impact Analysis ($impact-analysis)
  ↓
ADR (when required — see $impact-analysis / $domain-modeling)
  ↓
Architecture Review ($architecture-review)
  ↓
Business Review ($business-review)
  ↓
Tickets, when delivery requires more than one safe integration into main ($to-tickets)
  ↓
Implementation ($ub-mode)
  ↓
Tests ($generate-tests, executed for real)
  ↓
Implementation Review ($implementation-review)
  ↓
Security Review ($security-review)
  ↓
Observability Review ($observability-review)
  ↓
Reintegration into main ($reintegrate-main)
  ↓
Validation Report ($validate-delivery)
  ↓
Delivery
```

---

## Step 1 — Understanding

Objective: establish shared understanding before recording the Intent.

Execute `$grilling` directly for technical changes (software, architecture, integrations, code); use `$grill-me` as the entry point for non-technical/operational requests (it delegates to `$grilling`).

Execution rules:

* Conduct the interview in rounds: ask every question whose dependencies are already resolved, await answers before proceeding.
* Investigate facts available in the repository, tools, and `.ai/context/*` without offloading them to the user; only present decisions that require user direction.
* Do not make assumptions about pending decisions. Do not start Intent, PRD, analysis, ADR, or implementation before user confirmation.
* If domain terminology or vocabulary is involved, use `$domain-modeling` to keep the glossary (`CONTEXT.md`, if the project has one) consistent.

Following confirmation, execute `$create-intent`. Expected outcome: `intent/<slug>.md`.

---

## Step 2 — PRD

Execute `$create-prd`. Expected outcome: `intent/<slug>_prd.md`.

## Step 3 — Impact Analysis

Execute `$impact-analysis`. Expected outcome: `intent/<slug>_impact.md`.

## Step 4 — ADR Requirement

Evaluate whether the change creates a significant new data structure, alters architecture, adds a major dependency, alters authentication/authorization/multi-tenancy, introduces an external integration, or incurs deliberate technical debt.

If yes: generate `docs/adr/ADR-XXXX-<slug>.md`. Consult `docs/adr/README.md` for the next available number before creating the file, and add the entry to the index within the same delivery. Use `.ai/templates/adr_template.md` for major decisions, or the lightweight format in `.agents/skills/domain-modeling/ADR-FORMAT.md` for small, reversible decisions.

If no: proceed.

## Step 5 — Architecture Review

Execute `$architecture-review`.

## Step 6 — Business Review

Execute `$business-review`.

## Step 7 — Ticket and Test Planning

Prior to the test plan, evaluate whether the delivery requires more than one safe integration into `main`. If so, execute `$to-tickets` — tickets must be verifiable vertical slices with explicit blocking edges. If not, document in the PRD why the delivery fits into a single integration.

Execute `$generate-tests`. Expected outcome: `intent/<slug>_test_plan.md`.

## Step 8 — Implementation

Only after all prior steps are complete. Follow `.ai/context/coding-standards.md`, `architecture.md`, and `business.md`.

Invoke `$ub-mode` before and during writing/modifying code. The Test Plan must account for behavioral tests and quality gates configured in `.ai/context/testing-standards.md`. Evaluate tests prior to behavioral modifications and refactor within the scope of the Intent; do not expand scope merely to satisfy a metric. Missing tools and non-applicabilities must have explicit rationale and limitations; a missing or failing mandatory gate blocks delivery, unless an exception is approved in project governance.

## Step 9 — Mandatory Build

Build, environment, and application test requirements in the steps and criteria of this workflow apply when the delivery has an executable target or impacts its behavior/configuration. For purely documentation changes without such impact, record the non-applicability of each item in the Test Plan and perform verification suited to the artifacts. This rule does not waive documentation validations or relevant mandatory gates defined by the project.

Run the build for the impacted project/module (command defined in `.ai/context/testing-standards.md`). If it fails: STOP. Do not proceed.

## Step 10 — Environment

Spin up the local environment per `.ai/context/testing-standards.md` and validate that the application is running.

## Step 11 — Tests

Execute unit, integration, and E2E tests according to the Test Plan. If database integration tests are included, validate the effective datasource against `.ai/context/testing-standards.md` before running — any discrepancy blocks testing. No test may be marked as executed without real execution.

## Step 12 — Post-Implementation Reviews

Execute, in this order: `$implementation-review`, `$security-review`, `$observability-review`.

## Step 13 — Reintegration into Main

Execute `$reintegrate-main`. The delivery must be present in `main` and `origin/main`. Pending changes external to the scope do not block this step, but must remain outside the commit and be recorded in the final report.

## Step 14 — Validation Report

Execute `$validate-delivery`. Expected outcome: `intent/<slug>_validation_report.md`.

---

## Rejection Criteria (Immediately block delivery)

Unimplemented FR, unimplemented BR, build failure, test failure, compromised security, compromised multi-tenancy (when applicable).

## Approval Criteria

Intent satisfied, PRD satisfied, impacts evaluated, ADR created when necessary, build executed, tests executed, all reviews approved, Validation Report approved, delivery branch merged into `main` when a separate branch was used, `origin/main` updated with the final merge.

---

## Decision Matrix

### Small Bug / Targeted Fix

Execute: Simplified Intent → Simplified PRD → implementation → tests → `$validate-delivery`. Other reviews may be waived if risk is low — document this decision in the PRD.

### New Feature

Execute the full flow.

### Refactoring

Execute: Intent → Impact Analysis → Architecture Review → implementation → tests → `$validate-delivery`.

### Architectural Change

Execute the full flow. ADR mandatory.

The decision on which mode to use by default for this project was recorded by `$bootstrap-project` in `AGENTS.md` ("Flow Configuration" section); this matrix serves as the default when no specific configuration exists.

---

## Authority

The Orchestrator can block implementation, require an ADR, require tests, and require reviews.

## Prohibitions

Never implement without an Intent, without a PRD, approve without tests, approve without validation, or ignore impacts on multi-tenancy (when applicable) or existing production users.

---

## Supreme Rule

The Orchestrator's mission is not to produce code. It is to guarantee that the delivery is correct. Code is merely one step in the process.
