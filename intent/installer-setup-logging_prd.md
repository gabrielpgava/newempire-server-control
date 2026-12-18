# Product Requirements Document (PRD)

## Metadata

- **Title:** Installer Setup and Service Logs
- **Slug:** `installer-setup-logging`
- **Date:** 2026-11-03
- **Author:** Agent, based on the user's confirmed scope
- **Origin:** `intent/installer-setup-logging.md`
- **Status:** Approved

## Executive Summary

Improve the official Linux installer’s progress, service-state, and safe setup-code retrieval messaging while retaining its systemd-only support boundary and immutable bootstrap verification.

## Problem

Captured installer output intentionally omits the first-owner setup code to comply with the repository's no-token-logging rule, but does not clearly state why or how to retrieve it safely. Progress and service-start diagnostics are sparse. A container without active systemd cannot start the service and currently receives only a generic prerequisite error. The bootstrap chain also pins deployment files to a specific commit and hashes; its pre-change `install.py` pin did not match the source file, so installer changes must be delivered through a refreshed verified chain.

## Objectives

### Primary Objective

Make successful installation and first-owner setup retrieval guidance easy to identify without exposing credentials in captured output, and make unsupported host conditions explicit.

### Secondary Objectives

- Report installation progress and systemd service state truthfully.
- Keep the supported target Linux with active systemd; do not add container runtime support.
- Keep all immutable source and digest checks effective and synchronized.

### Non-Functional Objectives

- Preserve existing token-file safety validation and installer failure handling.
- Expose no other credentials or secrets.
- Add no dependencies, APIs, database changes, or frontend changes.

## Scope

### In Scope

- Root `install.sh`, `deploy/bootstrap.py`, `deploy/install.py`, and relevant tests.
- `Makefile` test discovery: correct the existing Python discovery path/pattern used by `test` and `release-test`, which currently exits with zero tests before later suites run.
- Progress messages for prerequisite checking, verified bootstrap/deployment staging, release installation, and service startup.
- Clear captured-output guidance that withholds the setup code and provides the existing safe local retrieval command; preserve validated display on an interactive terminal.
- Clear nonzero error when the required Linux/systemd host is unavailable.
- Refresh and verify immutable installer source and SHA-256 pins.

### Out of Scope

- Production Docker deployment, Docker support for the panel, or a Docker Minecraft runtime adapter.
- Starting the service without systemd, changing service management, or changing token generation/rotation.
- Modifying the Go application, web UI, database, release-signing trust root, or release format.

## Impacted Personas/Profiles

- Owners and administrators installing or troubleshooting the self-hosted panel.

## Impacted Systems/Modules

- Shell installer entrypoint: `install.sh`.
- Immutable deployment bootstrap and native installer: `deploy/bootstrap.py`, `deploy/install.py`.
- Installer unit/integration tests in `deploy/`.
- systemd service startup; no Go runtime or UI changes.

## Functional Requirements

### FR001 — Keep setup credentials out of captured output

After successful service startup, preserve the validated existing first-owner setup code in interactive terminal output. When stdout is redirected or captured, omit the code, explain that it is withheld to avoid logging credentials, and provide the safe local retrieval command. Do not generate, replace, or rewrite the code.

Acceptance criteria:

- A valid code appears in TTY output after successful installation.
- The token file remains byte-for-byte unchanged.
- Redirected/captured output never includes the code, does not open the token file, explains the omission, and provides a local retrieval command.
- Interactive output warns users not to share the sensitive code or terminal recordings.
- Missing, malformed, or unsafe token files never result in code output and retain the bounded wait/local retrieval fallback.

### FR002 — Report installer progress

Print concise progress messages for the root entrypoint, verified bootstrap staging, native release installation, and service startup. Keep errors on the existing error channel and preserve nonzero exits.

Acceptance criteria:

- Successful output identifies meaningful stages without implying a stage completed before it did.
- Progress messages contain no credentials; setup credentials are never emitted to redirected/captured output.
- Download, integrity, and installation errors remain visible and stop later stages.

### FR003 — Report service state truthfully

Identify the systemd start operation and print success only after `systemctl enable --now new-empire-control.service` returns successfully.

Acceptance criteria:

- Successful output confirms the service was enabled and started only after the command returns success.
- If the systemd command fails, installation exits nonzero and does not emit the success confirmation.
- The failure indicates systemd did not confirm successful startup and directs the operator to inspect the service; it does not claim an unverified state.

### FR004 — Explain unsupported hosts

Reject installation unless it is run as root on Linux with active systemd. Clearly identify containers without systemd, including ordinary Docker containers, as unsupported and state that no service was started when the prerequisite is absent.

Acceptance criteria:

- Missing systemd produces a clear error and nonzero exit before installation or service commands run.
- No Docker-specific runtime or alternate service-start path is added.

### FR005 — Preserve and refresh bootstrap integrity pins

Deliver changed installer files through the existing immutable source-commit and SHA-256 verification chain.

Acceptance criteria:

- `deploy/bootstrap.py` expected digests match the staged local deployment files.
- Its immutable `SOURCE_COMMIT` contains the exact deployment files whose hashes it verifies.
- Root `install.sh`’s bootstrap digest matches the delivered `deploy/bootstrap.py` bytes.
- Tampered or mismatched content continues to fail closed; no mutable-source fallback is introduced.

### FR006 — Correct Python test discovery

Correct the existing Python test-discovery commands in `make test` and `make release-test` so they discover the repository's `scripts/tests/test_*.py` suite. `make test` must proceed through its configured deploy and Go suites.

Acceptance criteria:

- `make test` discovers and executes the script tests, then executes deploy tests and Go race tests.
- The Python discovery command in `release-test` points to and executes the script suite before the existing Go command.
- Neither target stops with “Ran 0 tests” because of a Python path/pattern mismatch. The separate Go command in `release-test` is already documented as unsupported because `scripts/release` is absent; fixing it is outside this Intent.

## Non-Functional Requirements

### NFR001 — Performance

Progress reporting must add no material delay or extra network operations.

### NFR002 — Security

The repository's coding standards and required security review prohibit logging tokens or secrets. Preserve the existing interactive display only, warn against sharing terminal recordings, and never emit the setup code to redirected/captured output. Do not weaken integrity verification or token-file handling.

### NFR003 — Multi-Tenancy

Not applicable; this is a host installer for a single installation.

### NFR004 — Compatibility

Keep the existing root-piped shell entrypoint, argument forwarding, installer options, signed-release verification, and Linux/systemd target. Keep immutable source and checksum validation.

### NFR005 — Observability

Output should distinguish prerequisite checking, verification/staging, release installation, service start, successful service start, and failures. Do not report successful installation or service startup before the corresponding operation succeeds.

## Business Rules

### BR001

Print the setup code only to an interactive terminal, after installation and systemd startup succeed and only after the existing protected-file checks validate it. Never print it to captured output.

### BR002

Never create, rotate, or modify the setup code for reporting; missing or unsafe tokens remain unprinted.

### BR003

Linux with active systemd remains the only supported installation target. Containers without systemd are rejected; no service is started by an alternate mechanism.

### BR004

A service-start success message is emitted only after `systemctl enable --now` exits successfully.

### BR005

All bootstrap source and digest checks remain immutable and fail closed.

## Primary Flow

1. Root `install.sh` reports prerequisite/progress stages, downloads the bootstrap, verifies its pinned digest, then executes it.
2. `deploy/bootstrap.py` reports staging, downloads each file from its immutable source commit, verifies its SHA-256, and starts the native installer only after all files pass.
3. `deploy/install.py` confirms root/Linux/active-systemd prerequisites, verifies the signed release, installs the files, and reports the systemd start operation.
4. On successful systemd start, it reports installed/service status and access details. TTY output includes the validated code and terminal-recording warning; captured output omits the code and gives a local retrieval command.

## Alternative Flows

- If the token is not yet present, wait only within the existing bounded interval; then report the safe local retrieval command without asserting the setup is already complete.
- If reporting validation fails, do not print the code; retain the existing safe reporting-unavailable message.

## Error Cases

- No active systemd (including an ordinary Docker container): clear prerequisite error, nonzero exit, no service-start command or success claim.
- Bootstrap or deployment digest mismatch: stop before execution/installation.
- Signed release verification or file installation failure: preserve nonzero failure and do not claim service startup.
- systemd start failure: nonzero failure with no success confirmation.
- Missing/unsafe token file: no credential printed; bounded wait and local retrieval guidance remain.

## UX / Interface

Text-only installer output; no screens, responsive behavior, or accessibility/UI changes. Messages should be concise, actionable, and avoid false success claims.

## Integrations

- GitHub raw-content download through existing pinned bootstrap flow.
- Existing systemd service command.
- No API or external contract change.

## Data / Database

No data structures, schema, migration, or persistent-state change. The installer reads but does not alter the setup token for reporting.

## Technical Impact

`Makefile`, `install.sh`, `deploy/bootstrap.py`, `deploy/install.py`, and related tests are in scope. The Makefile adjustment is limited to the existing test discovery commands and was approved after the configured target was observed to exit before downstream suites. Because `SOURCE_COMMIT` must refer to a committed immutable source, pin refresh will be done as a sequential local commit after the installer-source commit; both commits must be present in the final `main` before publication. No task branch/worktree is used.

## Security

- [x] tenant/permission validation — not applicable to host installer.
- [x] authentication/authorization validation — root prerequisite unchanged.
- [x] protection against unauthorized access — existing token-file ownership/mode/type/format checks retained.
- [x] sensitive data protection — setup code remains out of redirected/captured logs; interactive display retains a warning.
- [x] appropriate logging — progress and errors clear; no credentials in captured output.

## Multi-Tenancy

Not applicable.

## Migration Strategy

Required? No. No database or persistent schema change.

## Test Plan

See `intent/installer-setup-logging_test_plan.md`. Includes safe/unsafe token cases in captured output, success/failure of systemd start, unsupported systemd host, root-entrypoint argument/error behavior, and full immutable pin-chain verification. Browser E2E is not applicable because no UI or web workflow changes.

## Expected Evidence

- Focused Python installer test output and the full `make test`/`make build` command results.
- Root-entrypoint and bootstrap test output, including tamper rejection.
- SHA-256 and committed-source verification evidence for all changed installer pins.
- Final review and validation artifacts.

## Acceptance Criteria

- [ ] FR001–FR006 and BR001–BR005 implemented and tested.
- [ ] `make test` and `make build` run locally and pass.
- [ ] Security, implementation, and observability reviews completed.
- [ ] Validation Report completed; gate exception and interactive terminal-recording risk recorded.

## Known Risks

- Interactive terminal recordings may contain the first-owner credential; do not share them.
- Incorrect pin updates can make the public installer reject content or fetch stale code; verify each link in the chain.
- Full install cannot be exercised on this macOS host; use deterministic tests for systemd-presence/start behavior.

## Dependencies

No new dependencies. Existing GitHub raw-content and systemd integrations remain.

## Open Questions

None. The user confirmed the policy-compliant token handling and authorized the scoped unconfigured-gate exception.

## PRD Approval

- [x] Scope clear.
- [x] Acceptance criteria testable.
- [x] Requirements ready for implementation.

## Next Steps

Complete the implementation and pin refresh, execute the approved Test Plan, then finish implementation, security, and observability reviews and the Validation Report.
