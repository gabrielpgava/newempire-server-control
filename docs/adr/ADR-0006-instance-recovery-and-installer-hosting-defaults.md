# ADR-0006 — Per-instance recovery policy, startup log verification, and installer hosting defaults

2026-12-17 · Approved for implementation · Owner and agent

[Intent](../../intent/automated-hosting-readiness.md) · [PRD](../../intent/automated-hosting-readiness_prd.md) · [Impact](../../intent/automated-hosting-readiness_impact.md)

## Context and alternatives

1. **Instance boot and crash recovery**: `renderUnit` hardcoded `Restart=no` and provisioning never ran `systemctl enable`, leaving servers down after crashes or host reboots. Unconditionally enabling `Restart=always` and `systemctl enable` on all units would restart intentionally stopped servers or spin infinitely on broken modpacks.
2. **Database persistence**: Adding SQL columns requires a schema migration (`SchemaVersion = 4`) and affects offline recovery fixtures.
3. **Backup-capture sudoers**: `ADR-0005` left `deploy/sudoers/new-empire-backup-capture` outside bootstrap, preventing automated online backups on fresh installs.
4. **Local release/check scripts**: Removing `scripts/check.*` and `scripts/release*` broke documented `Makefile` targets without replacing local reproducible packaging.

## Decision

1. **Per-instance recovery flags in `Instance` JSON**: Add `auto_start` and `auto_restart_on_crash` booleans to `model.Instance` (stored in `instances.data` JSON, keeping `SchemaVersion = 3`). When `auto_restart_on_crash` is enabled, `renderUnit` emits `Restart=on-failure`, `RestartSec=10s`, `StartLimitIntervalSec=300`, and `StartLimitBurst=3`. When `auto_start` is enabled, `start` runs `systemctl enable`, `stop` runs `systemctl disable`, and `reconfigure` disables the unit if `auto_start` was turned off. Admin updates via `PUT /instances/{id}/recovery-policy` require a proven stopped instance.
2. **Startup-log gate in runtime updates**: `runtime_jobs.go` inspects up to 100 recent journal lines after `awaitReady`, redacts `RCONSecret`, fails into the existing rollback path on fatal startup errors or unreadable logs, and records a redacted tail on success.
3. **Unified sudoers and exact-origin installer output**: Consolidate `backup-capture` into `deploy/sudoers/new-empire-control` installed by `deploy/install.py`, remove the CSRF-incompatible `http://localhost:8080` alias and obsolete `install-service` notice, add Caddy/Nginx HTTPS reverse-proxy templates under `deploy/reverse-proxy/`, and keep `bootstrap.py` / `install.sh` pinned to the merged `origin/main` commit.
4. **Restored local check and release pipeline**: Restore `scripts/check.{py,sh}`, `scripts/release*`, and `scripts/test-sandbox.sh` from `d5b4fd8~1`, updated for the current repository paths.

## Consequences and rollback

- Existing instances default to `auto_start: false, auto_restart_on_crash: false` until enabled in settings or at creation time, preserving backward compatibility.
- Rollback requires only reverting the commit (no database downgrade needed); operators with active `auto_start` instances should stop or disable units before downgrading.
