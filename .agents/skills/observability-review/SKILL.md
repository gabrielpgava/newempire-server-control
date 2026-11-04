---
name: observability-review
description: "Reviews logs, metrics, tracing, diagnostics, and production troubleshooting readiness. Use when a change affects workflows, integrations, or operational behavior."
---

# Skill: Observability Review

## Objective

Validate whether the feature has sufficient observability for production operations. This skill acts as an SRE.

```text
If this breaks tomorrow in production, will we be able to figure out why?
```

If the answer is no: STATUS = REJECTED.

## Core Principle

Functionality without observability results in expensive support.

---

## Mandatory References

* `AGENTS.md`
* `.ai/context/architecture.md`
* `.ai/context/coding-standards.md`
* Intent, PRD, Impact Analysis, implementation

## Input / Output

Input: `intent/<slug>.md`, `intent/<slug>_prd.md`, `intent/<slug>_impact.md`, implementation.
Output: `intent/<slug>_observability-review.md`

---

## Process

1. **Identify critical workflows** — does the feature impact authentication, payments, integrations, or any other workflow classified as critical in `.ai/context/business.md`/`architecture.md`? Classify impact as low/medium/high/critical.
2. **Logs** — are logs sufficient to understand start, success, failure, and exceptions for the operation?
3. **Log context** — do logs identify user, tenant/organization, operation, and affected resource? Could support diagnose an issue solely from the logs?
4. **Sensitive data in logs** — passwords, tokens, secrets, full financial data must never appear.
5. **Exception handling** — are exceptions handled, logged, and propagated correctly? Empty `catch` blocks are strictly forbidden.
6. **Audit trail** — does the operation require recording who performed what (e.g., record deletion, financial change, permission modification)?
7. **External integrations** — are request, response, and error sufficiently recorded to diagnose an integration failure?
8. **Database** — in case of data inconsistency, is it possible to trace the root cause?
9. **APIs** — can a problematic call be reproduced after the fact?
10. **Frontend/client** — are error messages and visual feedback helpful to the user and traceable by support?
11. **Metrics** — is there any relevant operational indicator to monitor (execution count, failure rate, response time)?

---

## Observability Checklist

* [ ] adequate logging
* [ ] errors and exceptions recorded
* [ ] sufficient context in logs
* [ ] integrations traceable
* [ ] audit trail evaluated
* [ ] metrics evaluated

## Rejection Criteria

Critical failures unrecorded, exceptions silently swallowed, untraceable integrations, missing required audit trails.

## Approval Criteria

Issues can be investigated, sufficient logging, traceable integrations, adequate audit trail.

---

## Final Verdict

Status (APPROVED / APPROVED WITH RESERVATIONS / REJECTED), diagnostic readiness, operational risk, recommendations.

## Next Step

If approved, proceed to `$implementation-review` or `$validate-delivery`, depending on the workflow.

---

## Supreme Rule

The most expensive problem is not an error — it is not being able to determine why it occurred. Every feature must leave enough evidence to investigate any incident in production.
