# Testing Standards

> Generic baseline valid for any stack. The "Project-Specific Configuration" section at the end is populated by `$bootstrap-project` with actual tools, commands, and environment details (test framework, build command, how to spin up local environment, authorized test database, etc.).

## Objective

Ensure that every change is validated prior to delivery. Implementation is not considered complete until the tests defined in this document run successfully.

---

## Philosophy

We trust evidence. We do not trust merely: compilation, visual inspection, developer assumption, or agent assumption.

Every feature must be validated through executed, real tests.

---

## Test Pyramid

Order of priority:

1. Unit tests
2. Integration tests
3. End-to-end (E2E) tests

---

## Mandatory Rule

Every new feature must include at least: unit tests for the rules it introduced and functional validation of the primary workflow.

---

## Test Types

### Unit Tests

Validate isolated rules. Mandatory for: business rules, pure functions, utility methods.

### Integration Tests

Validate interaction between components (e.g., service layer + persistence, endpoint + business rule).

If the project accesses a database in integration tests, the authorized database and protection rules against production/staging environments are defined in the "Project-Specific Configuration" section below — and they are absolute: no test may run against a database outside the configuration specified there.

### End-to-End (E2E) Tests

Validate actual user behavior from start to finish. The official tooling (Playwright, Cypress, etc.) is defined during bootstrap.

---

## Mandatory Process Before Running E2E

1. Execute the build for the affected project (command defined in the specific section below).
2. If the build fails: **halt execution**. Do not proceed to E2E with a broken build.
3. Spin up the required local environment (command/procedure defined in the specific section below).
4. Verify that the application is running and free of critical log errors.
5. After completion, shut down the environment, if applicable.

---

## Rule for Agents

The agent cannot claim that something works without running the corresponding tests.

Prohibited phrases: "should work", "probably works", "looks correct".

Acceptable phrases: "validated via test", "validated via E2E run", "tests executed successfully" — always with attached evidence (log, command output, screenshot).

---

## Mandatory Scenarios

Every new or modified feature must have, at a minimum:

* **Happy path** — the expected workflow.
* **Error scenario** — invalid input or error state.
* **Regression scenario** — ensuring related existing features continue functioning.

---

## Evidence

Every relevant test execution (especially E2E) must produce evidence: command output, screenshots, videos, or logs, as supported by the project stack.

## Behavioral Testing and ub-mode Quality Gates

The Test Plan must anticipate verifiable behavior and, where applicable, the test cycle failing for the expected cause prior to the fix and passing after it. Refactoring requires regression testing proportional to the affected area. Documentation changes without executable behavior receive review and verification appropriate to the artifact, without artificial tests.

Follow `.agents/skills/ub-mode/SKILL.md` for quality gate states. Each project must populate in the specific section below: tool or equivalent, version, supported language/scope, reproducible command, threshold, enforcement status, justified exclusions, and evidence location for complexity/coverage (CRAP), duplication, and mutation testing. Upstream reference thresholds are function CRAP `< 10` and duplication similarity `< 0.8`; adjustments require explicit justification. Mutation configuration must define approval criteria and how surviving/equivalent mutants are analyzed.

While unconfigured, record this status, rationale, limitations, and next steps in the Test Plan/Validation Report. Never treat unavailability as an approval. A missing or failing mandatory gate blocks delivery, unless an explicitly approved and recorded exception exists; non-applicability requires justification. The generic harness does not provide dummy commands or install Crapper, Dryer, or Mutator.

---

## Delivery Process

No delivery is considered complete without:

* Build executed when an executable target or impact on its behavior/configuration exists
* Unit tests executed when applicable to modified behavior
* E2E tests executed when applicable
* For purely documentation changes without executable impact: justified non-applicabilities in Test Plan/Validation Report and artifact verifications executed; applicable mandatory gates remain enforced
* Evidence generated
* Validation Report approved (`$validate-delivery`)

---

## Supreme Rule

Untested code is a hypothesis. Code validated by tests is evidence. Only evidence may be used to approve a delivery.

---

## Project-Specific Configuration

> Populated by `$bootstrap-project` on the initial run. Must contain, at a minimum:
>
> * Unit/integration test framework(s) used
> * E2E framework (if any) and instructions to run it
> * Build command (e.g., `npm run build`, `./gradlew build`, `cargo build`)
> * How to spin up the local environment for manual/E2E testing
> * Authorized database for integration tests, if applicable, and the strict rule that no tests may run against production/staging/any other database
> * Minimum expected coverage, if established by the team
> * `$ub-mode` quality gates: tool/version, compatibility/scope, command, threshold, enforcement status, exclusions, and evidence; or explicit justification for unconfigured/non-applicable status

*(empty — awaiting bootstrap)*
