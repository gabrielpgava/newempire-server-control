# Coding Standards

> This file provides a generic baseline (Clean Code) valid for any stack. The "Project-Specific Conventions" section at the end is populated and expanded by `$bootstrap-project` and subsequent ADRs with the concrete rules of the chosen stack (naming, layers, frameworks).

## Objective

Define the mandatory development standards for this project.

The goal is not to produce academic code. The goal is to produce code that is:

* Readable
* Secure
* Testable
* Maintainable
* Consistent
* Compatible with the existing architecture

---

## Philosophy

Always prioritize in this order:

1. Clarity
2. Simplicity
3. Maintainability
4. Security
5. Performance

Code is read far more often than it is written.

---

## Primary Rule

All code must be understandable by another developer (or another agent) within a few minutes.

If it requires extensive explanation, the code is likely too complex.

---

## Naming

Names must reveal intent.

Bad: `x`, `data`, `process()`, `handleStuff()`

Good: `totalActiveUsers`, `calculateInvoiceTotal()`, `notifyCustomer()`

---

## Methods and Functions

Must do only one thing. Separate responsibilities belong in separate functions.

Preferred size: up to ~30 lines. Above that, evaluate extraction — though readability matters more than blindly adhering to this number.

Avoid deep nesting (`if` inside `if` inside `if`); prefer guard clauses.

---

## Classes and Modules

Must have a clear single responsibility. Red flags: more than ~1,000 lines or dozens of mixed responsibilities.

---

## Comments

First improve the code. Then add comments where necessary.

Acceptable to comment: complex business rules, external integrations, historical context/non-obvious rationale (consider an ADR instead when the decision is significant — see `$domain-modeling`).

---

## Duplication

Before creating new code, search for existing similar implementations in the project. Reuse takes precedence over creation.

---

## Error Handling

Never ignore exceptions silently (empty `catch { }` is prohibited). Always log or propagate explicitly.

---

## Logging

Logs must assist support and diagnosis (see `$observability-review`). Never log passwords, tokens, or sensitive data.

---

## Security

All external input is untrusted. Always validate permissions, user/tenant identity, and incoming data on the server — never rely solely on frontend validation.

---

## Multi-Tenancy (when applicable)

If the project is multi-tenant, every query and operation must respect tenant isolation (e.g., `owner_id`, `tenant_id`, `organization_id` — the exact name is defined during bootstrap). No data may cross tenants. This must be treated as an absolute rule, not a best practice.

---

## Database Migrations (when applicable)

Every structural database change must have a versioned migration (the specific tool — Liquibase, Flyway, Prisma Migrate, Alembic, etc. — is defined during bootstrap). Never alter schema manually in production. Every migration must have a documented rollback or be reversible.

---

## Testing

Every new feature must have tests (see `.ai/context/testing-standards.md`).

## Application of ub-mode

Use `$ub-mode` when writing and modifying code and verify its results in `$implementation-review`. The operational definition is located in `.agents/skills/ub-mode/SKILL.md`; this document remains the official baseline for project standards.

Plan meaningful tests before changing behavior; record an alternative in the Test Plan when an honest executable test is not feasible. Gates, commands, and exceptions belong in `.ai/context/testing-standards.md`; metrics do not replace requirements, security, or readability. Refactoring remains limited to the scope of the Intent/PRD.

---

## Refactoring

When touching code, apply the Boy Scout Rule: "Leave the campground cleaner than you found it." Small improvements are encouraged; large refactorings require their own Intent/ADR.

---

## Performance

Measure before optimizing. Do not introduce complexity to solve hypothetical problems.

---

## Dependencies

Before adding a new library, ask:

1. Can the problem already be solved with what exists?
2. Does the gain outweigh the cost (overhead, maintenance, attack surface)?
3. Can the team/project maintain this long-term?

---

## Mandatory Checklist Before Finalizing Any Implementation

* [ ] Code compiles/runs without errors
* [ ] Tests pass
* [ ] `$ub-mode` applied; gate evidence and limitations recorded in review
* [ ] No unnecessary duplicate code
* [ ] No relevant compiler/linter warnings
* [ ] No lingering debug logs
* [ ] Multi-tenant isolation validated (when applicable)
* [ ] Security validated
* [ ] Project standards (section below) respected

---

## Supreme Rule

Always prefer simple, working code over sophisticated code that is difficult to maintain. The system exists to serve real users, not to showcase technical cleverness.

---

## Project-Specific Conventions

> Populated by `$bootstrap-project` on the initial run and evolved through ADRs. While empty, the bootstrap has not yet run or has not yet gathered this section.

### Go and frontend organization

- Keep the current Go module and idiomatic `cmd/control` + `internal/<domain>` organization. Put behavior in its existing owning package; avoid new layers and wrappers that do not solve a current need.
- Follow the existing React/TypeScript component, hook, and module patterns in `web/`; keep UI work in the frontend and update the corresponding API caller/tests when behavior changes.
- Preserve the versioned HTTP/JSON API under `/api/v1`. There is no external compatibility promise during evaluation, but changes must remain safe for existing local state and documented security boundaries.

### Dependencies and persistence

- Go dependencies use Go modules (`go.mod`/`go.sum`); frontend dependencies use npm with the committed lockfile. New dependencies are allowed when justified; follow the generic maintenance, security, and attack-surface review above.
- SQLite schema changes use embedded, numbered SQL migrations under `internal/database/migrations/`, applied through `internal/database`. Never edit a live schema manually; migrations must be versioned and safe/reversible.
- Preserve the single-installation trust boundary, instance-scoped authorization, least privilege, and existing credential-preservation rules.
