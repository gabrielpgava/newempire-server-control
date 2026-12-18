# Impact Analysis Report

## Metadata

- **Title:** Installer Setup and Service Logs
- **Slug:** `installer-setup-logging`
- **Date:** 2026-11-03
- **Author:** Agent
- **Intent:** `intent/installer-setup-logging.md`
- **PRD:** `intent/installer-setup-logging_prd.md`

## Executive Summary

The change is contained to the existing Linux/systemd installer, but its trust-chain pins must be updated together. The first-owner setup code remains excluded from captured logs in compliance with project security standards; output explains safe local retrieval. The affected code does not change application authorization, stored data, database schema, or tenant isolation.

## Estimated Complexity

- **Technical:** Low
- **Business:** Low
- **Operational:** Low to medium, due to installer diagnostics and immutable source pins.

## Impacted Systems/Modules

| System/Module | Impact |
| --- | --- |
| Root shell installer (`install.sh`) | Yes |
| Immutable bootstrap (`deploy/bootstrap.py`) | Yes |
| Native installer (`deploy/install.py`) | Yes |
| Installer tests (`deploy/test_deploy.py`, `deploy/test_bootstrap.py`, `deploy/test_installer_entrypoint.py`) | Yes |
| Local test entrypoints (`Makefile`) | Yes; corrects the existing Python discovery path/pattern so mandatory suites run |
| systemd service manager | Yes, existing start command/output only |
| Go application/backend | No code change |
| Web frontend/UI | No |
| SQLite/schema/data | No |
| Minecraft runtime and Docker deployment | No; Docker remains unsupported |

## Impact per System/Module

### Installer and verified bootstrap chain

**Impacted components:** shell entrypoint, source commit, hash manifest, native installer, installer tests.

**Contracts:** Existing command-line options, root forwarding, signed release verification, and systemd service name remain unchanged. Captured output explains the local retrieval path without including the validated first-owner code; progress becomes clearer.

**Risk:** Medium for compatibility/integrity. At analysis time, `bootstrap.py` expected SHA-256 `cb8d1fd0…`, matching historical `install.py` at commit `e0332ed`, while the source at the then-current HEAD hashed to `183674d6…`. Without a coordinated refresh, the official installer could fetch old behavior or reject a mismatch. Mitigation: update source/digests in the existing chain, retain fail-closed behavior, test local hashes, and verify committed source bytes against `SOURCE_COMMIT`. The final expected digest is recorded in the Validation Report.

### Local test discovery

**Impacted component:** `Makefile` targets `test` and `release-test`.

**Finding:** The configured discovery command searched `scripts` for `*_test.py`, while the actual tests are `scripts/tests/test_*.py`; it exited after running zero tests and prevented later suites from running. The user approved correcting both Python discovery commands. The project testing standards separately mark `release-test` unsupported because its Go command references the absent `scripts/release` package; fixing that legacy target is outside this Intent. **Risk:** low; the correction enables existing script tests and does not change runtime behavior.

### systemd and host prerequisite

**Impacted components:** prerequisite diagnostic and existing `systemctl enable --now new-empire-control.service` call.

**Risk:** Low. No alternate service management path is introduced. Only claim startup after the existing systemd command succeeds; explicit no-systemd rejection occurs before installation/service commands.

### Setup credential reporting

**Impacted components:** `print_installation_access()` output behavior and tests.

**Risk:** Interactive output still displays the bootstrap credential and a terminal recorder could retain it. This is existing behavior. Preserve the warning not to share the code or terminal recordings and the strict path/file/owner/mode/type/size/format checks. Redirected/captured output must not open or print the token; it explains the omission and provides a local retrieval command.

## Data / Database

No structures, migrations, indexes, writes, or data-volume effects. The code is read only for reporting.

## Multi-Tenancy

Not applicable to this single-installation host installer.

## Security Impact

- Authentication/authorization implementation unchanged.
- No tenant or database queries.
- Setup code remains excluded from captured installer output; interactive terminal display is existing behavior and retains its warning.
- Existing protected token-file traversal and validation must not be relaxed.
- Immutable commit and SHA-256 verification must not be weakened or replaced with a mutable branch fetch.

## Performance

Negligible output overhead; no additional external requests. Existing bootstrap/download bounds remain.

## Integration Impact

Existing GitHub raw-content and systemd integrations are exercised. No new integration, dependency, API, or release format.

## Operational Impact

Expected to clarify safe token retrieval and troubleshoot install progress. Captured output does not contain the setup credential. Unsupported containers receive actionable guidance rather than apparent success.

## Customer / User Impact

Administrators receive safe local retrieval guidance in captured output and can distinguish a successful service start from an unsupported host or failed start. Existing users using TTY output continue to see the validated code; missing/unsafe token behavior remains safe.

## Metrics

No instrumentation/metric changes. Qualitative impact: fewer support requests caused by unclear credential retrieval or ambiguous startup output.

## Identified Risks

### Risk 01 — Interactive terminal recording

- **Likelihood:** Low to medium; terminal recording or manual sharing is possible.
- **Impact:** High; while setup is pending, the code can establish the first owner.
- **Mitigation:** Do not emit the code in redirected/captured output; preserve strict token-file validation; display a warning not to share the code or terminal recordings; print only after successful service startup.

### Risk 02 — Stale or inconsistent installer pins

- **Likelihood:** High if pins are not refreshed consistently; the pre-change mismatch was detected and is addressed by this delivery.
- **Impact:** High for install availability and delivery correctness.
- **Mitigation:** Keep immutable SHA checks; update `FILES`, source commit, and root bootstrap checksum; commit in a safe sequence; verify actual bytes in the referenced commit and test tamper rejection.

### Risk 03 — False service success

- **Likelihood:** Low.
- **Impact:** Medium.
- **Mitigation:** Start progress before the systemd call; report success only after a zero exit; test the failing call path.

### Risk 04 — No-systemd runtime accidentally treated as supported

- **Likelihood:** Low.
- **Impact:** Medium.
- **Mitigation:** Clear prerequisite error and a test proving no install/start call occurs when `/run/systemd/system` is absent.

## Potential Regressions

### PR001

Redirected output must continue omitting the token without opening its file and must provide local retrieval guidance; TTY output preserves existing validated display behavior.

### PR002

Updating pinned files could break the root installation entrypoint. Tests must cover the downloaded bootstrap digest, source files, arguments, and tamper rejection.

### PR003

Progress or success messages could appear out of order or falsely claim service state. Test successful and failed systemd paths.

## Rollback Strategy

Revert only this delivery’s commits on local `main` after coordinating a new verified source commit and matching root checksum. Do not edit or bypass pins manually. Existing installed host data is not changed by a code rollback; do not remove setup credentials or installation state. Preserve all out-of-scope untracked user files.

## Test Strategy

- Focused Python tests for captured/interactive token output, token safety, missing-token fallback, systemd prerequisite failure, systemd start success/failure, root entrypoint, and bootstrap pin/tamper checks.
- `make test` must discover the script suite and continue through deploy/Go suites. `release-test` must discover the script suite; its subsequent missing-package failure remains a documented pre-existing limitation, not a delivery gate.
- `make test` and `make build` locally.
- Verify source commit contains the exact pinned bytes and root `install.sh` digest matches `deploy/bootstrap.py`.
- No browser E2E: no UI or web workflow changed; CLI/bootstrap behavior is covered by deterministic tests.
- No production host install: current host is macOS and no systemd environment is authorized/available.
- CRAP/complexity, duplication, and mutation tools are unconfigured. The user explicitly authorized a scoped per-delivery exception on 2026-11-03; record that they were not run and do not label them passed.

## ADR Decision

No ADR required. This is a contained installer-output and prerequisite-diagnostic change; it adds no architecture, dependency, data structure, integration, or authentication model. The immutable trust-chain design is preserved.

## Implementation Approval

- [x] Impacted systems/users identified.
- [x] Security, operational, regression, and pin-chain risks documented with mitigations.
- [x] Rollback strategy defined.
- [x] Tests defined.

## Final Assessment

**Recommendation:** Implement with adjustments.

**Rationale:** The request has clear user value and can be implemented in the existing installer while preserving the no-token-logging rule. Keep strict token validation and all bootstrap pins; the user approved the narrow Makefile test-discovery correction and the scoped exception for unconfigured quality gates.

**Next step:** Complete implementation and pin refresh, then execute the approved Test Plan and required post-implementation reviews.
