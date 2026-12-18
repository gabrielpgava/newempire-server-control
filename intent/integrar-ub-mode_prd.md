# PRD — ub-mode Integration

## Metadata and Scope

Slug: `integrar-ub-mode`. Date: 2026-10-31. Source: [Intent](integrar-ub-mode.md). Status: approved for implementation.

Template maintenance explicitly authorized with pending bootstrap. Audience: maintainers and agents using the harness. A single integration into main accommodates the skill, its call points, documentation, and audit script; separate tickets are not necessary.

## Functional Requirements and Acceptance Criteria

| ID | Requirement | Acceptance Criteria |
|---|---|---|
| FR001 | Add `.agents/skills/ub-mode/SKILL.md` with local adaptation and pinned provenance | Valid frontmatter; source and SHA recorded; code writing, testing, and review covered; without verbatim copying of upstream |
| FR002 | Integrate the skill into governance | AGENTS lists and requires `$ub-mode`; orchestrator invokes it before/during implementation; implementation-review verifies evidence |
| FR003 | Define test application and quality gates | Coding/testing standards, bootstrap, generate-tests, and validate-delivery distinguish passed, failed, unconfigured, and not applicable; missing or failing mandatory gates block delivery; unconfigured gates include explicit justification and limitations |
| FR004 | Validate template maintenance without changing its status | `scripts/governance-audit.sh --template` accepts only valid `pending` or `done` status; default mode requires `done`; in-progress, missing, invalid, or ambiguous status fails; all other checks remain active |
| FR005 | Explain and substantiate the update | README updated; test plan, behavioral tests, reviews, and Validation Report with evidence; delivery published to main |

## Business Rules

BR001 — Preserve `.ai/context/project-status.md`, business/architecture placeholders, and stack-specific sections.

BR002 — AGENTS, Intent/PRD, and project conventions prevail. The skill does not expand scope, permissions, or access to credentials; commits/push follow `$reintegrate-main`.

BR003 — Crapper, Dryer, and Mutator serve as references for configurable gates, without automatic installation or execution. Mandatory gates cannot be marked approved without execution. Exceptions must be documented and approved in project governance.

## Non-Functional Requirements

- Compatibility: Markdown skill, no application runtime dependencies; audit script remains Bash; tests use standard Python 3.
- Security: no secret modification or execution of upstream code; no automatic cleanup.
- Performance: local file analysis only; no services or databases.
- Observability: audit outputs mode, status, and failure causes; results are recorded in the report.
- Multi-tenancy, UI, APIs, and migrations: not applicable.

## Workflows and Errors

Following a real bootstrap, orchestrator reads the skill, plans tests/gates, applies standards during implementation, runs configured commands, and reviews evidence before delivery. In the absence of a configured tool, it records the limitation; if mandatory, it blocks. Documentation without executable code undergoes proportional review, without artificial tests.

In this authorized maintenance, `--template` mode validates harness structure while keeping application configuration pending. It does not grant authorization to develop an application without bootstrap. Unknown arguments or invalid statuses fail.

## Out of Scope

Initializing an application, installing global skills, running companion tools, enabling CI, creating text linters to prove semantic quality, altering production workflows, or reformatting unrelated code.

## Tests and Expected Evidence

Tests using minimal temporary fixtures: valid/invalid statuses, default/template modes, CLI arguments, unlisted skills, duplicate/unindexed ADRs, and divergent suffixes. Validate skill with `quick_validate.py`, Bash syntax with `bash -n`, diff with `git diff --check`, and actual audit execution with `--template`. Review instructional application scenarios without claiming that documentation analysis executed Crapper/Dryer/Mutator.

## Risks and Rollback

Revert commits associated with this Intent, preserving subsequent changes. No migrations or production rollbacks needed. Review and publication are acceptance conditions; execution details will appear in the Validation Report.
