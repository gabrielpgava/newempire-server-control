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

### Existing test frameworks and commands

- Go: standard `testing` package; the `make test` target runs `go test -race -count=1 -timeout=5m ./...`.
- Python: standard-library `unittest`; `make test` discovers tests under `scripts/` and `deploy/` with `python3 -B -m unittest`.
- Frontend: Vitest with React Testing Library and jsdom. `make test` runs the frontend target, which performs `npm ci`, TypeScript typecheck, Vitest, and the Vite production build.
- Main local suite: `make test` (frontend, Python, and Go race tests).
- Build: `make build` builds the frontend and then `bin/new-empire-control` from `./cmd/control`.
- Manual local run: `make local` installs frontend dependencies, builds the UI, and runs `NEC_DATA_DIR=./data/local go run ./cmd/control serve`. Run as a non-root user; the local app uses SQLite and is available at `http://127.0.0.1:8080`. Keep this data directory separate from any valuable server state.
- Security target: `make security` runs govulncheck v1.9.0 and production dependency `npm audit`; it runs locally but may contact upstream advisory/package services.
- Tests and manual/E2E checks must use disposable local data only. There is no authorized production or staging database/environment for tests.
- No minimum coverage percentage is set.

### Required quality gates and E2E

- E2E is required for relevant UI/user-workflow deliveries. Playwright `1.65.0` is pinned in `web/package-lock.json`, with `web/playwright.config.ts` and `npm run test:e2e`. From `web/`, install the locked dependencies and Chromium with `npm ci` and `npm run test:e2e:install`, then run `npm run test:e2e`. The runner type-checks tests, copies the application into a temporary directory, builds the embedded Go application, uses a fresh temporary data directory, and removes both after the run. The setup/sign-in/empty-instance scenario uses the real local backend; dashboard, duplicate, and archive/restore UI scenarios use deterministic API fixtures, with backend behavior verified in Go API tests. Evidence is written under `docs/evidence/minecraft-panel-production-readiness/playwright/`. These tests do not prove Linux/systemd service control or real Minecraft behavior.
- CRAP/complexity, duplication, and mutation are separate mandatory local gates; a failing, incomplete, malformed, or unknown report blocks delivery. Coverage percentages are inputs to CRAP, not a separate coverage threshold. Do not weaken thresholds or expand UI/product tests to compensate for a baseline failure.
- **CRAP/complexity:** Run `scripts/quality/crap.sh` with pinned poly-crap 0.8.2. The effective requirement is every function CRAP `<10` (`--threshold 9.99 --min 0 --fail-above`, pessimistic missing coverage). Scopes are the Go repository, Python `deploy/`, and TypeScript `web/`; the runner creates Go race coverage, Python coverage from the existing `scripts/tests` and `deploy` suites, and Vitest coverage. Baseline on 2026-11-05 **FAILED for all three languages**: Go includes `cmd/control/updater.go::copyPanelDatabase` at CRAP 1260; Python `deploy/install.py::directory` at 220.16; TypeScript `web/src/App.tsx::keyboard` at 90. Evidence: `.quality/reports/coverage/crap-{go,python,typescript}-20261105T004717Z-13603.json`.
- **Duplication:** Run `python3 scripts/quality/duplication.py` (locked Python 3.12.15 environment). Dryer is pinned to Git commit `66ff6d21a42c04afcad89c78a80066176d1294b0`; scope is `cmd/`, `internal/`, `deploy/`, and `web/src/`. Similarity must be `<0.8`; candidates `>=0.8` fail the gate. Baseline on 2026-11-05 **FAILED** with 30 candidates. Evidence: `.quality/reports/duplication/summary-20261105T000614Z-91184.json` (text and EDN are in the same directory/run).
- **Mutation:** Run `scripts/quality/mutation.sh go`, `scripts/quality/mutation.sh python`, and `scripts/quality/mutation.sh typescript`. Each language must reach `killed/generated >=80%`; only killed mutants count, and every other status remains a non-kill in the denominator. Missing, unknown, interrupted, or otherwise incomplete results fail closed.
- Go uses Gremlins 0.6.0 with one worker. Both the dry run and any eligible full run operate only on an isolated temporary workspace copied from the explicit allowlist (`go.mod`, `go.sum`, `cmd/`, `internal/` including tracked `internal/secrets` Go source/tests only, `web/embed.go`, `web/embed_test.go`, and `web/dist/`); the checkout is never mutated. The copier rejects symlinks and excludes data, credentials, caches, databases, `node_modules`, and unrelated ignored trees. The copied workspace passed `go test -race -count=1 -timeout=5m ./...`. The runner always dry-runs first and skips actual mutation when the maximum possible score is below 80%. The 2026-11-05 isolated preflight **FAILED at 76.63%** (4,426 RUNNABLE, 1,350 NOT COVERED, 5,776 total); the wrapper exited 2 with the expected below-threshold diagnostic and full mutation did not start. Evidence: `.quality/reports/mutation/gremlins-go-dry-20261105T171607Z-78835.json`, matching `.log`, and `.quality/reports/mutation/gremlins-go-dry-summary-20261105T171607Z-78835.json`.
  - Python uses Mutmut 3.8.0 with one worker in an isolated copy; only `deploy/install.py`, `deploy/bootstrap.py`, and `deploy/verify_release.py` are mutated. The 2026-11-05 baseline **FAILED at 0.00%** (0 killed / 2,262 generated; 183 survived and 2,079 had no associated tests). Evidence: `.quality/reports/mutation/mutmut-python-summary-20261105T004411Z-3170.json` and matching raw JSON/log.
  - TypeScript uses Stryker core and Vitest runner 10.1.1, copy mode (`inPlace: false`), concurrency 2, and `web/src/**/*.ts`/`web/src/**/*.tsx`. The 2026-11-05 baseline **FAILED at 39.45%** (1,707 killed / 4,327 generated; 999 NoCoverage, 1 RuntimeError, 1,417 Survived, 203 Timeout). Evidence: `.quality/reports/mutation/stryker-typescript-summary-20261105T004919Z-14852.json` and matching raw JSON/log.

### Known command limitations in the current tree

- `make check` currently invokes the missing `scripts/check.sh`; the target is unavailable. Do not silently repair the Makefile as part of unrelated work.
- The release and sandbox targets (`dist`, `release-plan`, `release-test`, `release-dry-run`, and `test-sandbox`) also reference deleted release/sandbox files. They are not part of the supported `make test` path and must not be reported as passing.
- Browser E2E covers setup/sign-in, the empty-instance state, dashboard, duplication, archive/restore, and selective backup profile/preview/restore UI at desktop and mobile sizes. Browser flows use deterministic API fixtures where documented; Go integration tests cover backend behavior. A real Linux/systemd host and Minecraft server are not configured on the current macOS workstation; host lifecycle remains NOT_TESTED until a disposable supported host is available.
