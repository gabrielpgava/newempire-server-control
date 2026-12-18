# Test Plan — Installer Setup and Service Logs

## Metadata

- **Title:** Installer Setup and Service Logs
- **Slug:** `installer-setup-logging`
- **Date:** 2026-11-03
- **Author:** Agent
- **Intent:** `intent/installer-setup-logging.md`
- **PRD:** `intent/installer-setup-logging_prd.md`
- **Impact Analysis:** `intent/installer-setup-logging_impact.md`

## Summary

Validate interactive token reporting, token suppression and local retrieval guidance for redirected output, no-secret behavior for invalid/missing tokens, accurate installer progress and systemd success/failure, unsupported systemd diagnostics, and continued fail-closed bootstrap pins.

## Coverage Matrix

| FR | Happy Path | Alternative | Error Scenario | Expected Evidence |
| --- | --- | --- | --- | --- |
| FR001 | TC001: valid code appears in TTY output | TC002: captured output omits code and gives local command | TC003: unsafe/missing code is never printed | focused `deploy.test_deploy` output and assertions |
| FR002 | TC004: stage messages appear in order | TC005: successful root-piped invocation forwards args | TC006: download/hash failure stops later stages | installer-entrypoint/bootstrap unit-test output |
| FR003 | TC007: service success appears after successful systemctl call | TC008: successful service is followed by access report | TC009: systemctl failure has no success confirmation | `deploy.test_deploy` output/assertions |
| FR004 | TC010: active-systemd prerequisite allows installation path | TC011: Docker-like no-systemd host is rejected | TC011 also asserts no install/start call | installer prerequisite test output |
| FR005 | TC012: all pinned local bytes and source commit agree | TC013: top-level pinned bootstrap passes | TC014: tampered bootstrap/file is rejected | bootstrap/entrypoint tests plus SHA/Git verification output |
| FR006 | TC015: `make test` discovers script, deploy, and Go tests | TC016: `release-test` discovers script tests before its legacy Go command | Python discovery must not run zero tests; the unsupported missing-package failure remains documented | local Make output |

## Unit Tests

### TC001 — Interactive setup code

- **Validated rule:** BR001.
- **Input:** Safe owner-owned regular token file with exact mode, size, link count, and token format; TTY stdout.
- **Expected:** Existing code appears once with a warning not to share it or terminal recordings; file bytes remain unchanged; no code generation or replacement.

### TC002 — Captured output suppression

- **Validated rule:** BR001.
- **Input:** Same safe token with redirected/non-TTY stdout.
- **Expected:** Token file is not opened, code is absent, output explains it is withheld to avoid logging credentials and includes the local `sudo cat -- <path>` command; token remains unchanged.

### TC003 — Missing or unsafe token

- **Validated rule:** BR002.
- **Input:** Missing token plus symlink, hardlink, wrong owner/mode/type, oversize, or malformed token fixtures; test TTY and redirected output as applicable.
- **Expected:** No unsafe/missing code appears; missing-token wait remains bounded for TTY; captured output gives local retrieval guidance without reading the token; file is never modified.

### TC004 — Installer progress order

- **Validated rule:** FR002.
- **Input:** Successful mocked bootstrap/native install flow.
- **Expected:** Prerequisite, download/verification, install, and start messages occur only as stages are reached; no unrelated secrets appear.

### TC005 — Root entrypoint arguments

- **Validated rule:** Compatibility.
- **Input:** Pipe-compatible `install.sh` with version arguments and mocked download.
- **Expected:** Verified bootstrap executes with arguments preserved and temporary files are removed.

### TC006 — Bootstrap fails closed

- **Validated rule:** BR005.
- **Input:** Download error, redirect, truncation, digest mismatch, or tampering.
- **Expected:** Nonzero result with an integrity error visible when a digest fails; native installer is not invoked; stage is cleaned.

### TC007 — Service start success

- **Validated rule:** BR004.
- **Input:** `systemctl enable --now` mock returns success.
- **Expected:** Start-progress message precedes the call and success confirmation follows it.

### TC008 — Post-start access report

- **Validated rule:** BR001.
- **Input:** Successful service start and safe token.
- **Expected:** Installation/service success is printed before access details; TTY output may show the validated code after startup, while captured output contains only local retrieval guidance.

### TC009 — Service start failure

- **Validated rule:** BR004.
- **Input:** systemctl mock raises `CalledProcessError`.
- **Expected:** Nonzero installer result, actionable failure, and no successful installation/service confirmation or setup code.

### TC010 — Valid systemd prerequisite

- **Validated rule:** BR003.
- **Input:** Linux/root and `/run/systemd/system` present via controlled mocks.
- **Expected:** Prerequisite check proceeds to the next validation without an unsupported-host error.

### TC011 — No systemd / Docker-like host

- **Validated rule:** BR003.
- **Input:** Root/Linux but `/run/systemd/system` absent.
- **Expected:** Clear message that systemd is required, Docker without systemd is unsupported, and no service was started; nonzero exit; install and systemctl functions are not called.

### TC012 — Pin manifest matches local deployment files

- **Validated rule:** BR005.
- **Input:** Existing `deploy/test_bootstrap.py` staging test.
- **Expected:** Each of the nine local deployment files hashes to `FILES` and all are staged unchanged.

### TC013 — Root pin matches bootstrap

- **Validated rule:** FR005.
- **Input:** Execute `deploy.test_installer_entrypoint` success path against current `deploy/bootstrap.py`.
- **Expected:** Root `install.sh` accepts the bootstrap bytes, preserves args, and runs the verified script.

### TC014 — Committed immutable source verification

- **Validated rule:** BR005.
- **Input:** Read each deployment source at `SOURCE_COMMIT` via `git show` and compare its digest with `FILES`; compare root shell’s expected SHA-256 to `sha256sum deploy/bootstrap.py`.
- **Expected:** Exact source bytes and root checksum agree; no mutable-source fallback.

### TC015 — Main test target discovery

- **Validated rule:** FR006.
- **Input:** Run `make test` locally.
- **Expected:** Script tests are discovered under `scripts/tests`, then deploy tests and Go race tests execute; no zero-test discovery abort.

### TC016 — Release test target discovery

- **Validated rule:** FR006.
- **Input:** Run `make release-test` locally.
- **Expected:** Script tests are discovered under `scripts/tests`; the subsequent existing Go command is known to fail because `scripts/release` is absent, as already documented by project testing standards. This unsupported legacy target is not a delivery gate and is not repaired here.

## Integration Tests

Run the root entrypoint and bootstrap unittest modules with mocks for network, subprocess, and host prerequisites. No live network, production/staging service, database, or real host installation is used.

## E2E Tests

Not applicable: no visual/web workflow changes; Playwright is not configured, and the product runtime is unavailable on this macOS host. Deterministic shell-entrypoint/bootstrap and native installer tests cover the CLI workflow. Do not run a production installation or claim Docker is supported.

## Regression Tests

- Preserve validated interactive token output and token-file bytes.
- Keep captured-output suppression, unsafe/missing-token suppression, and bounded TTY wait.
- Keep shell argument forwarding, sudo forwarding, download error/tamper rejection, private staging cleanup, and service command ordering.
- Keep signed-release verification and existing Linux/systemd restriction.

## Security

Test invalid/unsafe/missing token behavior in both terminal modes; assert only validated code is printed to a TTY, captured output never opens/prints the token, and the token is never generated or changed. Assert the TTY warning and that no secret enters captured progress output. Verify bootstrap tamper rejection and exact source/hash chain.

## Performance

Not applicable; progress prints add no network requests or meaningful processing.

## Quality Gates and Authorized Exception

- `make test`: mandatory configured local suite; execute and retain command result.
- `make build`: mandatory build for executable target; execute and retain command result.
- CRAP/complexity, duplication, and mutation: mandatory but unconfigured (no compatible tools, versions, commands, scopes, or thresholds). On 2026-11-03 the user explicitly authorized a scoped exception for these three gates for this delivery. Record them as **Not Configured / exception authorized**, not passed; do not install tools or change global gate configuration.
- Browser E2E: not applicable because no UI is changed.
- `make check`: unavailable due missing `scripts/check.sh`; unrelated and not repaired.
- `make release-test`: its Python discovery correction is covered, but the target remains unsupported because `go test ./scripts/release` refers to a missing directory; this is documented in `.ai/context/testing-standards.md` and is outside scope.

## Evidence

Record focused test output, `make test`, `make build`, relevant source/checksum verification output, and the review/validation artifacts.

## Checklist

- [x] All FRs covered.
- [x] All BRs covered.
- [x] Positive and negative scenarios defined.
- [x] Regressions identified.
- [x] Multi-tenancy marked not applicable with rationale.
- [x] Security coverage defined.
- [x] E2E applicability justified.

## Next Step

Complete implementation and the immutable pin refresh, execute this plan, then finish implementation/security/observability reviews and the Validation Report.
