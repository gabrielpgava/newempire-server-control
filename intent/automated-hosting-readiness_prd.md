# PRD — Automated hosting readiness

Slug: `automated-hosting-readiness` · 2026-12-17 · [Intent](automated-hosting-readiness.md)

| ID | Requirement and acceptance |
| --- | --- |
| FR001 | Instances support `auto_start` and `auto_restart_on_crash` booleans (persisted in `model.Instance` JSON without schema migration, exposed in `POST /instances`, `PUT /instances/{id}/recovery-policy` admin-only when stopped, and instance creation/settings UI). When `auto_restart_on_crash` is true, `renderUnit` sets `Restart=on-failure`, `RestartSec=10s`, `StartLimitIntervalSec=300`, `StartLimitBurst=3`; otherwise `Restart=no`. When `auto_start` is true, `start` runs `systemctl enable` after starting, `stop` runs `systemctl disable` after stopping (so intentional stops stay stopped on reboot), and `reconfigure` disables the unit if `auto_start` is false. |
| FR002 | During a running-instance `"runtime"` update job, after `awaitReady` succeeds, the worker fetches up to 100 recent runtime log lines (`verifyStartupLogs`), redacts `RCONSecret`, fails and triggers the existing runtime rollback path if `Logs` fails or any fatal startup signature appears, and attaches a redacted summary (`checked`, `line_count`, `tail`) on success. |
| FR003 | `deploy/sudoers/new-empire-control` includes `backup-capture` in the allowed instance-operation regex (`^(start\|stop\|restart\|status\|prepare\|reconfigure\|backup-capture) [0-9a-f]{32}$`). `deploy/install.py` removes the `http://localhost:8080` alias and the stale `install-service` notice, keeping exact `127.0.0.1:8080` / `public_url` instructions. `deploy/bootstrap.py` and `install.sh` hashes match all pinned deployment files. |
| FR004 | Add `deploy/reverse-proxy/Caddyfile.example` and `deploy/reverse-proxy/nginx.conf.example` configured for HTTPS proxying to `127.0.0.1:8080` (with SSE `/api/v1/events` unbuffered and tus upload support) and update `docs/operator-runbook.md` with reverse-proxy, firewall game-port, and recovery-policy procedures. |
| FR005 | Restore `scripts/check.py`, `scripts/check_test.py`, `scripts/check.sh`, `scripts/release.py`, `scripts/release_test.py`, `scripts/release/main.go`, `scripts/release/main_test.go`, and `scripts/test-sandbox.sh` from pre-cleanup history (`d5b4fd8~1`), adapted to the current repository layout (`scripts/tests/`, `scripts/governance-audit.sh`, current docs) so `make check`, `make release-plan`, `make release-test`, and `make release-dry-run` run cleanly. |

- **BR001**: Intentional `stop` or stopped-maintenance states must never be overridden by `auto_start` across host reboot.
- **BR002**: Crash restarts must be bounded (`StartLimitBurst=3` in `300s`) to prevent restart loops from masking persistent failures.
- **BR003**: Startup log verification on runtime updates never exposes `RCONSecret` in job errors, results, or API responses.
- **Security & compatibility**: Preserve least-privilege systemd hardening, root-owned helper boundaries, exact CSRF origin checks, and SQLite `SchemaVersion = 3`.
- **Single delivery slice**: All five requirements target one cohesive vertical delivery slice on `main` (plus a follow-up pin refresh commit once the merged commit SHA on `origin/main` is known). Pre-existing CRAP/duplication/mutation gate baselines carry an owner-approved exception deferred to `quality-gates-remediation`.
