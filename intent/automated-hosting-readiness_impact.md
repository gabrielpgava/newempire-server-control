# Impact analysis — Automated hosting readiness

Slug: `automated-hosting-readiness` · 2026-12-17 · [PRD](automated-hosting-readiness_prd.md)

## Affected modules and boundaries

- **`internal/model/model.go` & `internal/api/creation.go`, `internal/api/runtime.go`, `internal/api/routes.go`**: Adds optional `auto_start` and `auto_restart_on_crash` fields to `Instance` JSON and `PUT /instances/{id}/recovery-policy` (admin-only, requires proven stopped instance via `assertStopped` and no pending restore). No SQLite migration is required because `instances.data` stores JSON.
- **`internal/servicehelper/` (`validate.go`, `helper.go`, `provision_linux.go`)**: Updates rendered systemd units and `enable`/`disable` orchestration within the existing root-owned runtime helper boundary.
- **`internal/api/runtime_jobs.go`**: Adds `verifyStartupLogs` inside the existing runtime migration transaction before `completeRuntimeStart(ctx, updated, true)`.
- **`web/src/` (`api.ts`, `pages/NewInstance.tsx`, `pages/Settings.tsx`)**: Exposes `auto_start` and `auto_restart_on_crash` controls in instance creation and server settings.
- **`deploy/` & `install.sh` & `docs/operator-runbook.md`**: Adds `backup-capture` to `deploy/sudoers/new-empire-control`, removes `localhost` alias and stale `install-service` text in `deploy/install.py`, adds `deploy/reverse-proxy/` examples, and refreshes `deploy/bootstrap.py` / `install.sh` integrity pins.
- **`scripts/` & `Makefile`**: Restores local check/release/sandbox scripts from `d5b4fd8~1` without touching `scripts/quality/` or pre-existing `quality-gates-remediation` work.

## Risks and mitigations

| Risk | Likelihood / impact | Mitigation |
| --- | --- | --- |
| `auto_start` restarts an intentionally stopped instance after reboot | Medium / medium | `stop` disables the unit (`systemctl disable`) when `auto_start` is true; `start` re-enables it. |
| Crash loop fills logs or masks bad configuration | Medium / medium | Bound restarts with `StartLimitIntervalSec=300` and `StartLimitBurst=3` plus `RestartSec=10s`. |
| False-positive fatal log match aborts healthy runtime update | Low / high | Match explicit fatal Java/Fabric/Minecraft phrases (`MixinApplyError`, `Uncaught exception in thread`, `Failed to start the minecraft server`, etc.) after RCON readiness already passed. |
| Secret leakage in startup log summary or error | Low / critical | Redact `i.RCONSecret` from every line before inspection, error formatting, and job result persistence. |
| Bootstrap hash mismatch breaks `deploy/test_bootstrap.py` or `install.sh` | High if missed / high | Recompute SHA-256 hashes for every modified file in `deploy/` and refresh `SOURCE_COMMIT` + `install.sh` hash after squash-merge to `origin/main`. |
| Restored `scripts/release` fails due to removed `docs/` paths | Medium / medium | Audit `git ls-files` path expectations in `scripts/release/main.go` and run `release-test` + `release-dry-run`. |
