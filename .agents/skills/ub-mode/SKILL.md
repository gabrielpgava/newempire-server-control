---
name: ub-mode
description: "Applies code writing, modification, and review standards with behavioral testing and quality gates. Use during implementation and implementation-review, under the rules and scope of the harness."
---

# ub-mode in God Harness

Local adaptation of engineering practices from [unclebob's ub-mode](https://github.com/unclebob/ub-mode), not a full copy. Consult [provenance and differences](references/upstream.md) when updating this skill.

## Governance Contract

Read `AGENTS.md`, the Intent/PRD/Impact Analysis, `architecture.md`, `coding-standards.md`, `testing-standards.md` in `.ai/context/`, and the delivery's Test Plan. The `$orchestrator` invokes this skill to write/modify code; `$implementation-review` verifies its application. It complements these phases and does not replace requirements, approvals, or security rules. Direct invocation also respects the bootstrap and the minimum order prior to coding.

## During Implementation

1. Define the observable outcome of the smallest slice of the PRD. Reproduce the defect when applicable. Plan how to verify each slice before moving to the next.
2. Use TDD when executable behavior exists: relevant test failing for the expected cause, minimal fix, test passing, and validated refactoring. If an honest test is impractical, document the reason and an alternative verification in the Test Plan; do not create dummy text tests to simulate behavioral coverage.
3. Keep names and data aligned with the domain; consult `$domain-modeling` when terms or decisions require recording. Prevent invalid states using stack facilities, validate inputs at boundaries, and preserve authentication, authorization, and isolation across every protected operation.
4. Keep business logic decoupled from I/O, maintain clear responsibilities, and assign a defined owner to mutable state. Evaluate concurrency and idempotency wherever retries or repetition exist. Do not introduce abstractions or tools without verifiable benefit.
5. Address root causes and remove complexity or duplication in the touched code. After repeated attempts failing for the same reason, re-evaluate underlying assumptions before attempting another fix. Broad redesigns return to the orchestrator to evaluate scope/ADR. Refactoring preserves verified behavior.

## Quality Gates and Review

Official configuration resides in `.ai/context/testing-standards.md`; do not invent commands or install tools to fill gaps. The bootstrap defines compatible tools or equivalents, version, command, scope, threshold, and mandatory status for each gate.

Upstream references: Crapper for per-function CRAP (`< 10`), Dryer for duplication similarity (`< 0.8`), and Mutator to evaluate test gaps and surviving mutants. These are distinct metrics; a passing test does not validate these gates. Alternative thresholds, equivalents, and exclusions require rationale in the project configuration.

Record in the Test Plan and in the review, for each gate, one of the following states:

| State | Usage and Consequence |
|---|---|
| Passed | Command executed, result within threshold, and evidence attached |
| Failed | Execution outside threshold or errored; blocks delivery when mandatory |
| Not Configured | Missing command, compatibility, or tool; record reason, limitation, and next action; blocks delivery when mandatory |
| Not Applicable | Absence of relevant target justified, such as documentation without executable code |

Investigate uncovered code, surviving/equivalent mutants, and dead code based on required behavior. Do not drop requirements or weaken tests merely to satisfy numbers. A missing or failing mandatory gate blocks delivery, unless an exception is expressly approved and recorded in project governance; pending non-mandatory gates remain as limitations in the Validation Report.

## Evidence and Wrap-up

Use Intent artifacts to record decisions, relevant commands, outcomes, and limitations; keep in chat only the summary necessary to proceed. Reuse delegation mechanisms only when authorized in the environment.

Execute `$implementation-review` with the diff, Test Plan, and gate evidence. Reintegration, commits, and push belong to `$reintegrate-main`. This skill does not authorize deleting worktrees, discarding uncommitted changes, altering credentials, installing dependencies, or refactoring outside the Intent. Remove only temporary files created by this execution and confirmed unused.
