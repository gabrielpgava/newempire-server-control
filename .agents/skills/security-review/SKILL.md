---
name: security-review
description: "Reviews changes for authentication, authorization, data exposure, credentials, multi-tenancy, input handling, and security regressions. Use before delivery whenever protected data or permissions are involved."
---

# Skill: Security Review

## Objective

Conduct a comprehensive security review of the proposed solution and the implemented code.

This skill acts as a Security Engineer. If the project is multi-tenant (see `.ai/context/architecture.md`), the core question is:

```text
Could a malicious user access data from another tenant/organization?
```

If the answer is potentially yes: STATUS = REJECTED.

## Core Principle

Functionality without security is not functionality. Security takes precedence over convenience.

---

## Mandatory References

* `AGENTS.md`
* `.ai/context/architecture.md`
* `.ai/context/coding-standards.md`
* `.ai/context/testing-standards.md`
* Intent, PRD, Impact Analysis, ADR (when one exists), implemented code

## Input / Output

Input: `intent/<slug>.md`, `intent/<slug>_prd.md`, `intent/<slug>_impact.md`, plus the implementation.
Output: `intent/<slug>_security-review.md`

---

## Process

1. **Classify the risk** of the change: low / medium / high / critical. Typical high risks: login, permissions, financial data, payments, public APIs, PII (personally identifiable information), external integrations.
2. **Multi-tenancy** (when applicable) — is there any possibility of one tenant accessing another tenant's data? Checklist: tenant identifier validated, isolation preserved.
3. **Authentication** — is the user genuinely who they claim to be? Can authentication be bypassed?
4. **Authorization** — can the user only perform actions permitted for their role? Can privilege escalation occur?
5. **IDOR** — can a user alter IDs/parameters to access resources they do not own?
6. **APIs/endpoints** — is all critical validation executed on the server, never solely on the client? Does the API blindly trust client-supplied input?
7. **Database** — does every query include correct isolation filters where applicable?
8. **Sensitive data** — identity, contact details, financial records, tokens: are they protected, unexposed, and excluded from logs?
9. **Logs** — does the system log passwords, tokens, or secrets anywhere? If so, reject.
10. **Secrets** — are there hardcoded secrets in the code? If so, reject.
11. **External integrations** — authentication, signing, origin verification; can an external call be spoofed/forged?
12. **Uploads** (when applicable) — file type and size validation.
13. **Frontend/client** — never a security boundary; every critical rule must be enforced on the server.

---

## Vulnerability Classification

Critical (unauthorized access, data leak, privilege escalation) / High (compromises security/integrity) / Medium (partial mitigation) / Low (minor impact).

## Final Checklist

* [ ] authentication validated
* [ ] authorization validated
* [ ] multi-tenancy validated (when applicable)
* [ ] APIs reviewed
* [ ] queries reviewed
* [ ] sensitive data reviewed
* [ ] secrets reviewed
* [ ] integrations reviewed

## Rejection Criteria

IDOR, tenant data leak, privilege escalation, hardcoded secrets, sensitive data exposure, improper authentication.

## Approval Criteria

No critical or high vulnerabilities; isolation, authentication, and authorization verified.

---

## Final Verdict

Status (APPROVED / APPROVED WITH RESERVATIONS / REJECTED), risk level, vulnerabilities discovered, recommendations.

## Next Step

If approved, execute `$observability-review`.

---

## Supreme Rule

The greatest threat is not an isolated code bug — it is a breakdown in isolation between users/tenants. Every security review must begin by asking: "is there any way for a user to access another user's data?" Unless the answer is an absolute "no": STATUS = REJECTED.
