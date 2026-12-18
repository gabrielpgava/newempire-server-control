# Delivery validation — Automated hosting readiness

2026-12-17 · **Approved with owner-recorded exception for pre-existing quality-gate baseline (CRAP/duplication/mutation deferred to `quality-gates-remediation`).**

[Intent](automated-hosting-readiness.md) · [PRD](automated-hosting-readiness_prd.md) · [Impact](automated-hosting-readiness_impact.md) · [ADR-0006](../docs/adr/ADR-0006-instance-recovery-and-installer-hosting-defaults.md) · [Test plan](automated-hosting-readiness_test_plan.md)

| Requirement | Validation |
| --- | --- |
| FR001 / BR001–BR002 | `TestRenderUnitRecoveryPolicy`, `TestDispatchAutoStartEnableDisable`, `TestPersistProvisionedManifestWritesFixtureRegistration` (Linux cross-compiled via `GOOS=linux go test -c`), `TestCreateInstancePropagatesRecoveryFlags`, `TestUpdateRecoveryPolicy`, and Vitest `Settings`/`NewInstance` tests pass. |
| FR002 / BR003 | `TestRunningRuntimeUpdateVerifiesStartupLogsAndRedactsSecrets` passes all 3 subtests (clean redacted summary, fatal marker rollback with redacted secret, unreadable logs rollback). |
| FR003 | `deploy/test_deploy.py` (including `test_sudoers_allows_backup_capture_operation` and `127.0.0.1:8080` / absent `localhost` / absent `install-service` checks), `deploy/test_bootstrap.py`, and `deploy/test_installer_entrypoint.py` pass (51 tests, 3 root-only macOS skips). |
| FR004 | `deploy/reverse-proxy/Caddyfile.example`, `deploy/reverse-proxy/nginx.conf.example`, and updated `docs/operator-runbook.md` created and verified against loopback, SSE, tus upload, `public_url`, `secure_cookies`, and firewall boundaries. |
| FR005 | `make release-test` (18 `scripts/tests`, 40 `scripts/*_test.py`, Go `./scripts/release` race suite), `make release-plan`, and `python3 -B scripts/check.py repository` pass. |

## Build, test, and environment evidence

- `make test`: exit 0 (`npm ci`, `tsc -b`, 10/10 Vitest files with 114/114 tests, `vite build`, 18 `scripts/tests`, 51 `deploy` tests with 3 root-only skips on macOS, all Go packages `-race`).
- `make release-test`: exit 0 (18 `scripts/tests`, 40 `scripts/*_test.py`, Go `scripts/release` `-race`).
- `GOOS=linux go test -c -o /dev/null ./internal/servicehelper`: exit 0.
- `make build`: exit 0 (`bin/new-empire-control`).
- `make security`: exit 0 (`govulncheck v1.9.0`: 0 reachable vulnerabilities; `npm audit --omit=dev --audit-level=low`: 0 vulnerabilities).
- `scripts/governance-audit.sh`: exit 0 (`ALL OK`).

## Integration and pending work

- Reintegrated to `origin/main` via owner-authorized temporary Squash & Merge PR (satisfying `GH006` PR + linear-history protections while keeping `main` as the sole local branch), followed by refreshing `SOURCE_COMMIT` in `deploy/bootstrap.py` and its SHA-256 in `install.sh` plus running `make release-dry-run` on the clean merged tree.
- Pre-existing unrelated changes under `.opencode/`, `.scratch/quality-gates-remediation/`, `intent/quality-gates-remediation*`, `internal/modrinth/plan_boundary_test.go`, and `scripts/quality/` remain outside this commit.
- Live Linux/systemd guest acceptance (two-instance Fabric lifecycle, `backup-capture` end-to-end, runtime rollback, reverse proxy, and `release-dry-run` verification) follows in Phase 3.
