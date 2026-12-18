# Observability review — Automated hosting readiness

2026-12-17 · **Approved for this scope**

- `PUT /instances/{id}/recovery-policy` records an `instance.recovery_policy` audit entry with the updated `auto_start` and `auto_restart_on_crash` values.
- Running-instance runtime updates record `startup_logs` (`checked`, `line_count`, `tail`) in the job result on success and surface the redacted fatal log line in the job error on rollback.
- Crash-recovery limits (`StartLimitIntervalSec=300`, `StartLimitBurst=3`) remain visible through systemd status/journal and existing `server_crashed` notification sampling in `internal/api/metrics.go`.
- `docs/operator-runbook.md` documents HTTPS reverse-proxy setup, game-port firewall boundaries, and boot/crash recovery semantics.
