# Impact Analysis — integrar-ub-mode

Date: 2026-10-31. References: [Intent](integrar-ub-mode.md), [PRD](integrar-ub-mode_prd.md).

## Summary and Impacted Systems

Technical complexity: medium; business and operational: low. Single repository: `god_harness`. Branch `codex/integrar-ub-mode`, created from clean main after `git fetch --prune origin`; base `3902eca620ffa1cbd6333e50d933ab2c7db88ea8`, containing `origin/main`. No pre-existing local uncommitted changes.

| Component | Impact |
|---|---|
| AGENTS and README | Registration, mandatory invocation, and explanation of adaptation |
| Coding/testing standards | Generic foundation of standards and gate configuration; stack placeholders preserved |
| ub-mode skill | New local guidance with pinned source and revision |
| Orchestrator, bootstrap, generate-tests, implementation-review, validate-delivery | Skill selection, configuration, verification, and evidence |
| Audit and tests | Status evaluated by effective declaration; explicit template mode and regression suite |
| intent/ | Traceability for this maintenance |
| Validation Report template | Explicit recording of substantiated non-applicability; without waiving relevant gates |
| Application, data, integrations, database, production | No impact: the harness does not define an application yet |

## Risks and Mitigations

| Risk | Probability / Impact | Mitigation |
|---|---|---|
| Upstream rules overriding permissions and scope | Medium / High | Adaptation subordinate to harness; no unauthorized installation, cleanup, or refactoring |
| Unavailable gate appearing approved | Medium / High | State, justification, command, threshold, and evidence; missing/failing mandatory gate blocks delivery |
| Template mode becoming application clearance | Medium / High | Explicit flag with warning, strict default mode; invalid/in-progress status rejected in both |
| Audit confusing enum with status | High / Medium, already observed in review | Parse only canonical line or bootstrap section; reject multiple declarations; negative tests |
| Undeclared upstream license dependency | Medium / Medium | Local integration text, avoiding verbatim copying; record provenance and absence of identified license |
| Modifying application scaffolding | Low / Medium | Preserve status and placeholders, inspect diff |

## Security, Observability, and Performance

No querying user data, authentication, tenant, secrets, or databases. Reading source does not execute remote code. Audit messages and reports serve as operational evidence; no new telemetry. Minimal local processing, no benchmark requirements.

## ADR and Decisions

No application architecture changes or new runtime dependencies. Local adaptation is reversible and does not meet the three ADR criteria in `$domain-modeling`; decision and boundaries recorded in this report and skill provenance. Do not create an ADR solely to add documentation.

## Testing, Regressions, and Rollback

Cover all audit risks using subprocesses in temporary fixtures; instructional review covers scope conflicts and gates. Re-run real audit and skill validator. Application build and E2E not applicable; `bash -n` validates the modified executable. Reverting the Intent commits completely unwinds delivery without data or service migrations.

## Recommendation

Implement within PRD scope. Bootstrap exception authorized solely for this session; do not alter default harness rule.

## Adjustment Identified in Review

Independent review found unconditional build/environment requirements conflicting with guidance against artificial testing for documentation. Applicability clarified in orchestrator, testing-standards, validate-delivery, and its template. Exemption is restricted to exclusively documentation work without executable impact, requires justification and artifact verification, and preserves relevant mandatory gates. The Bash script modified in this delivery remains subject to real execution and tests.
