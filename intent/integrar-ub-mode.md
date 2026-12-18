# Intent — Code Writing Standards with ub-mode

## Metadata

- Slug: `integrar-ub-mode`
- Date: 2026-10-31
- Source: maintainer request to incorporate `https://github.com/unclebob/ub-mode` into governance and explain the update following tests.
- Status: approved for implementation under the scope confirmed in this session.

## Problem and Context

The harness already mentions Clean Code, but does not connect ub-mode to implementation nor require its outcomes to be examined during reviews. Simply copying a skill leaves its usage dependent on manual recall. Maintainers and agents need guidance that is integrated, traceable, and compatible with any stack.

The repository is the generic template; business and architecture for an application have not yet been defined. The user explicitly confirmed maintenance of the harness with `bootstrap: pending`, as an authorized exception to this session's guardrail. This authorization does not initialize an application nor alter the default rule for future users.

## Objective and Expected Outcome

Make code writing standards actionable during execution and verifiable upon delivery, without inventing stacks, installing external tools, or producing fabricated quality evidence.

## Current Process and Pain Points

The orchestrator directs implementation to generic standards. There is no local ub-mode skill, no configuration for its gates, and no guidance on handling unavailable tools. The current audit script searches for `pending` throughout the entire status document, including in the enumeration of possible values, causing false failures even when bootstrap is complete.

## Benefits and Indicators

- Agents: explicit entry point to apply standards.
- Maintainers: evidence, limitations, and provenance readily available during review.
- Indicators: integration present across all affected workflow stages; positive and negative audit tests passing; bootstrap and placeholders preserved.

## Known Constraints, Risks, and Rules

- BR001: preserve the generic harness and pending status.
- BR002: the skill complements the existing hierarchy and permissions; it does not authorize cleanup, broad refactoring, or package installation.
- BR003: an unexecuted tool does not equal an approved gate.
- Risks: conflicting rules, tools incompatible with a future stack, and false positive audit passes. Mitigation: local adaptation, project-level gate configuration, failure tests, and an explicit template mode.
- Data, database, APIs, multi-tenancy, and production: not applicable to this template maintenance.

## Success Criteria

- SC001: local skill discoverable and referenced across AGENTS, execution, testing, and reviews.
- SC002: template audit passing, without relaxing standard application audits.
- SC003: documentation explains usage, provenance, adaptations, and handling of unexecuted tools.
- SC004: delivery tested, reviewed, reintegrated, and published to `origin/main`.

## Alternatives and Criteria for Not Implementing

Merely documenting a link does not ensure enforcement. Copying upstream without adaptation conflicts with a stack-agnostic template. Do not implement if the solution requires artificially completing the bootstrap or running tools without configuration.

## Open Questions

None within the confirmed scope. Specific tool choices for each application belong to future bootstrap.
