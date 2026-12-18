# AGENTS.md

## Rule Zero — Mandatory Reading

Before performing any analysis, proposal, edit, test run, document generation, or implementation in this repository, the agent must read and comply with this `AGENTS.md`.

This reading is not optional and cannot be replaced by memory from previous conversations.

### Bootstrap Verification (mandatory, before anything else)

Read `.ai/context/project-status.md`.

* If `bootstrap: pending` or `bootstrap: in_progress` → **the only permitted action is to run `$bootstrap-project`**. No Intent, PRD, analysis, or implementation may begin. This repository is still an empty harness: it does not know what the project, architecture, or stack is.
* If `bootstrap: done` → proceed normally with this document.

After confirming that the bootstrap is completed, also consult, depending on the nature of the task:

* `.ai/context/business.md`
* `.ai/context/architecture.md`
* `.ai/context/coding-standards.md`
* `.ai/context/testing-standards.md`
* The applicable skill in `.agents/skills/<skill>/SKILL.md`

If there is a conflict between existing code and the official documents, the order of truth is:

```text
AGENTS.md
  ↓
Intent
  ↓
PRD
  ↓
ADR
  ↓
Code
```

Existing code never justifies violating a documented architectural rule.

---

## Mission

This repository is a **generic harness** for AI-assisted development: a secure and traceable process (Intent → PRD → Impact Analysis → Reviews → Implementation → Testing → Validation) applicable to any software project, plus a suite of skills invoked by the agent at each step.

On the initial run, it knows nothing about the application — this is resolved by the `$bootstrap-project` skill, which interviews the user and populates `.ai/context/*.md` with real project context.

<!-- BOOTSTRAP:PROJECT-STRUCTURE -->
### Project Structure

* `github.com/gabrielpgava/newempire-server-control` — one Go modular-monolith application. `cmd/control` is the executable; `internal/` contains backend domains and SQLite persistence/migrations.
* `web/` — React/TypeScript/Vite UI, built and embedded into the Go application.
* `deploy/` and `scripts/` — deployment support, tests, and repository tooling.
* `.agents/`, `.ai/`, `intent/`, and `docs/adr/` — agent skills, project context/templates, delivery governance, and ADRs.
* Runtime scope: self-hosted Linux/systemd panel for Minecraft Java/Fabric; see `.ai/context/architecture.md` for details and limitations.
<!-- /BOOTSTRAP:PROJECT-STRUCTURE -->

---

## Governance Structure

```text
.agents/
└── skills/
    ├── bootstrap-project/
    ├── orchestrator/
    ├── ub-mode/
    ├── grill-me/
    ├── grilling/
    ├── domain-modeling/
    ├── to-tickets/
    ├── resolving-merge-conflicts/
    ├── create-intent/
    ├── create-prd/
    ├── impact-analysis/
    ├── architecture-review/
    ├── business-review/
    ├── security-review/
    ├── observability-review/
    ├── generate-tests/
    ├── implementation-review/
    ├── validate-delivery/
    └── reintegrate-main/

.ai/
├── templates/
│   ├── intent_template.md
│   ├── prd_template.md
│   ├── impact_analysis_template.md
│   ├── test_plan_template.md
│   ├── validation_report_template.md
│   └── adr_template.md
│
└── context/
    ├── project-status.md
    ├── business.md
    ├── architecture.md
    ├── coding-standards.md
    └── testing-standards.md

intent/
└── <slug>.md, <slug>_prd.md, <slug>_impact.md, <slug>_test_plan.md, <slug>_*-review.md, <slug>_validation_report.md

docs/
└── adr/
    ├── README.md
    └── ADR-XXXX-<slug>.md
```

---

## Mandatory Workflow

Every development request must follow this workflow (coordinated by `$orchestrator`):

```text
IDEA
  ↓
UNDERSTANDING ($grilling / $grill-me)
  ↓
INTENT ($create-intent)
  ↓
PRD ($create-prd)
  ↓
IMPACT ANALYSIS ($impact-analysis)
  ↓
ARCHITECTURE REVIEW ($architecture-review)
  ↓
BUSINESS REVIEW ($business-review)
  ↓
TICKETS, when delivery requires more than one safe integration into main ($to-tickets)
  ↓
IMPLEMENTATION ($ub-mode)
  ↓
TESTS ($generate-tests)
  ↓
IMPLEMENTATION REVIEW ($implementation-review)
  ↓
SECURITY REVIEW ($security-review)
  ↓
OBSERVABILITY REVIEW ($observability-review)
  ↓
REINTEGRATION INTO MAIN ($reintegrate-main)
  ↓
PRD × DELIVERY VALIDATION ($validate-delivery)
  ↓
DELIVERY
```

For small bugs and low-risk operational fixes, `$orchestrator` defines a Decision Matrix with a streamlined path — rigor is proportional to risk, not bureaucracy for bureaucracy's sake.

---

## Mandatory Execution Strategy

### Context Isolation

Every request that generates an Intent must be treated as an isolated work stream.

* Do not mix two Intents in the same delivery.
* Do not reuse a PRD from another demand to justify current implementation.
* Do not alter files outside the scope of the Intent/PRD, except for indispensable fixes documented in the Impact Analysis.
* If the tool allows creating or using a separate thread/session, each Intent must run in its own thread/session.
* If not supported, maintain the Intent slug as a strict context boundary and record any deviation in the Validation Report.

### Mandatory Understanding

Before creating an Intent, every request undergoes an understanding interview (`$grilling`, or `$grill-me` for non-technical requests). Verifiable facts in the repository/tooling must be investigated by the agent; the user only decides on preferences, priorities, business logic, or design choices. Do not create an Intent, PRD, Impact Analysis, ADR, or implementation while decisions remain open or without confirmed shared understanding.

Whenever the discussion touches on domain vocabulary (ambiguous terms, project glossary, `CONTEXT.md`) or a candidate decision for a lightweight ADR, use `$domain-modeling` to keep the glossary and decisions recorded as they crystallize — alongside the other workflow steps, not as a replacement for them.

### Tickets for Large Deliveries

After PRD, Impact Analysis, and Architecture Review, execute `$to-tickets` when the change requires more than one safe integration into `main`. Each ticket must be a verifiable vertical slice, with explicit blockers and self-contained scope.

### Mandatory Parallelization of Analysis

When there are multiple independent sources to read or inspect, parallelize context gathering whenever the tool allows (e.g., read `AGENTS.md`, the applicable skill, and `.ai/context/*` in parallel; search for references across multiple modules in parallel). Protracted sequential exploration is prohibited when parallelization tools are available.

### Minimum Order Before Coding

Before any code modification, the agent must have: read this `AGENTS.md`, identified the correct module/project, created/updated Intent, PRD, and Impact Analysis, created an ADR whenever an architectural change is made, and executed an Architecture Review. If any mandatory item is missing, implementation must be blocked.

### Mandatory Synchronization Before Implementing

Before starting code, migrations, tests, or configuration changes in any involved repository or module:

1. Identify all involved Git repositories and modules;
2. Run `git fetch --prune origin` in each one;
3. Verify whether the working branch contains current `origin/main`; if not, integrate it before implementation;
4. Record any pre-existing local changes and preserve them without using destructive commands;
5. Block implementation if synchronization cannot be completed safely.

Initial synchronization does not replace final reintegration (`$reintegrate-main`). Pending changes outside the current Intent do not block delivery, but they must be preserved, excluded from commits, and listed in the Validation Report.

---

<!-- BOOTSTRAP:FLOW-CONFIG -->
## Workflow Configuration

- Full flow for features and architectural changes; streamlined flow for small, low-risk bugs.
- Ticket tracking: local files in `.scratch/` when work needs multiple safe delivery slices.
- Branch convention: `main` is the sole local working branch. The owner explicitly chose direct work on `main`; do not create task branches or worktrees. Respect remote protections and never bypass them. The prior `dev` history was merged into `main` locally; local `dev` was removed. Remote `origin/dev` has not been deleted and remains pending explicit authorization for remote branch cleanup.
- Pushes remain subject to the mandatory workflow/protection check; do not trigger cloud workflows without explicit authorization.
- No additional credential-versioning rule was requested; the absolute credential-preservation rule above remains in force.
<!-- /BOOTSTRAP:FLOW-CONFIG -->

---

## Credential Modification Rule

Existing credentials are operational project configuration. The agent must never remove, replace, rotate, mask, or move them independently.

Removing any key, token, password, certificate, configuration placeholder, or credential line from any file under the assumption that the value will be available in the environment, in a secret manager, in environment variables, or in another file is strictly prohibited. The absence of a value in the environment never authorizes modifying, clearing, or deleting existing configuration.

Upon identifying an exposure risk, the agent must report the risk without printing the value and preserve existing content.

---

## Mandatory Testing

See `.ai/context/testing-standards.md` for project-specific configuration (frameworks, build command, local environment, authorized test database).

Rule for agents: do not claim something works without running the corresponding test. Prohibited: "should work", "probably works", "looks correct". Acceptable: "validated via test", "tests executed successfully" — always with evidence attached.

---

## Multi-Tenancy (when applicable)

If `.ai/context/architecture.md` specifies that this project is multi-tenant, every query and operation must respect the isolation identifier defined there. No data may cross tenants. Every implementation must be reviewed from an isolation standpoint (`$security-review`).

---

## Database

Every structural change must have a versioned migration (using the tool defined in `.ai/context/coding-standards.md`). Never modify schema manually in production. Every migration must have a documented rollback or be reversible.

---

## Implementation Review

Every delivery passes through skills `$implementation-review`, `$security-review`, and `$observability-review`, validating respectively: technical quality/architectural adherence; security and isolation; and production diagnostic readiness.

### Code Authoring Standards

Trigger `$ub-mode` before and during writing or modifying code, adhering to `.ai/context/coding-standards.md` and `.ai/context/testing-standards.md`. The skill guides implementation, behavioral testing, and refactoring within the Intent/PRD. It complements governance; it does not replace bootstrap, reviews, or document hierarchy.

`$implementation-review` verifies adherence to these standards and evidence from configured quality gates. An unexecuted or failing mandatory gate blocks delivery, unless an explicitly approved and recorded exception exists. Unconfigured or non-applicable tools must have their justification and limitations recorded; they are never declared approved without execution.

---

## Final Validation

Every delivery generates `intent/<slug>_validation_report.md`, using `.ai/templates/validation_report_template.md`, via `$validate-delivery`. Validation cross-examines PRD against implemented code, item by item.

---

## Governance Audit

The repository contains an automated validation script for the structural rules of this document:

```bash
scripts/governance-audit.sh
```

For generic template maintenance expressly authorized by the requester while keeping `bootstrap: pending`, use `scripts/governance-audit.sh --template` and record authorization in the Validation Report. This mode validates harness structure; it does not authorize application development before bootstrap. Standard mode continues to require `bootstrap: done`.

It validates: duplicate ADR numbers in `docs/adr/`, ADRs missing from the `docs/adr/README.md` index, inconsistent file suffixes in `intent/`, and skills present in `.agents/skills/` that are not listed in this `AGENTS.md`.

The agent must run this script as part of the `$validate-delivery` skill whenever a delivery creates or renames an Intent, PRD, ADR, or skill. A script failure blocks Validation Report approval until corrected.

---

## Supreme Rule

The system truth hierarchy is: Intent → PRD → Code. Code never takes precedence over the PRD.

Every Intent must run in a separate thread/session when supported by tooling to prevent context degradation.

---

## Completion Criteria

No delivery is considered complete without:

* Intent created
* PRD created
* Impact Analysis created
* Code implemented
* Tests implemented and executed
* Reviews approved (implementation, security, observability)
* Validation Report approved
* When a branch was created for delivery, its final content merged into `main` before completion
* Resulting `main` pushed to remote repository via `git push origin main`

Upon completing any delivery, the agent always pushes changes to the corresponding remote branch, unless explicitly instructed otherwise.

### Mandatory Code Reintegration

At the conclusion of any task that modifies code or governance artifacts, the agent must ensure, before considering delivery complete (see `$reintegrate-main`):

1. Fetch current `origin/main`;
2. Integrate `origin/main` into the delivery branch and resolve any conflicts (`$resolving-merge-conflicts`);
3. Re-run proportional validations if integration changed delivery files;
4. Commit and push the delivery branch to remote;
5. Switch to `main`, merge the delivery branch (fast-forward when possible), and resolve conflicts if any;
6. Re-run proportional validations if the merge introduces conflict resolutions;
7. Push resulting `main` to `origin/main` via `git push origin main`;
8. Record the source branch, final `main` SHA, merge type, and push evidence in the Validation Report.

Changes external to the current delivery do not prevent reintegration. They remain outside staging/commits and are listed in the Validation Report as uncommitted items.

This rule may only be waived when the requester expressly requests not to reintegrate, commit, or push.

The agent must always list which files/classes were modified for visual verification by the requester and to facilitate rollback.
