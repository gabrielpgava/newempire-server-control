# Security review — Automated hosting readiness

2026-12-17 · **Approved for this scope**

- `PUT /instances/{id}/recovery-policy` requires `admin` role, enforces `checkRestorePending` and `assertStopped`, and delegates unit updates exclusively to the root-owned `new-empire-runtime reconfigure` helper.
- `auto_start` only invokes fixed `systemctl enable`/`disable` calls for the validated `nec-mc-<id>.service` unit inside `servicehelper`; `auto_restart_on_crash` bounds restarts via `StartLimitIntervalSec=300` and `StartLimitBurst=3`.
- `verifyStartupLogs` strips `i.RCONSecret` (`[REDACTED]`) before scanning lines or returning error messages / `startup_logs` summaries; tested with `TestRunningRuntimeUpdateVerifiesStartupLogsAndRedactsSecrets`.
- `deploy/sudoers/new-empire-control` adds only `backup-capture` to the existing exact 32-hex instance ID regex, preserving `NOSETENV`, `NOPASSWD`, and fixed binary confinement; `deploy/install.py` removes the origin-incompatible `http://localhost:8080` alias; `deploy/bootstrap.py` and `install.sh` pins remain SHA-256 verified.
- `make security` passed with `govulncheck v1.9.0` reporting 0 reachable vulnerabilities and `npm audit --omit=dev` reporting 0 vulnerabilities.
