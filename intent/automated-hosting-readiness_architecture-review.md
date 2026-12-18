# Architecture review — Automated hosting readiness

**Approved for implementation.**

- Keeps the Go modular-monolith and root-owned `servicehelper` privilege boundary intact.
- Storing `auto_start` and `auto_restart_on_crash` on `model.Instance` JSON preserves SQLite `SchemaVersion = 3` and avoids offline recovery incompatibilities.
- Delegating `systemctl enable`/`disable` exclusively to `servicehelper` (`start`, `stop`, and `reconfigure`) prevents the unprivileged panel process from modifying system units directly and guarantees intentional stops stay stopped across host reboots.
- Bounding systemd restarts (`StartLimitIntervalSec=300`, `StartLimitBurst=3`, `RestartSec=10s`) prevents infinite crash loops.
- Startup log inspection in `runtime_jobs.go` reuses `Runtime.Logs` and the existing `completeRuntimeStart(..., false)` rollback path while redacting `RCONSecret` before matching or returning lines.
- Consolidating `backup-capture` into `deploy/sudoers/new-empire-control` aligns fresh installations with [ADR-0005](../docs/adr/ADR-0005-online-backup-instance-identity.md) without weakening argument regex confinement.
