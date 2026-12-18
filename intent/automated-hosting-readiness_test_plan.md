# Test plan — Automated hosting readiness

2026-12-17 · [Intent](automated-hosting-readiness.md) · [PRD](automated-hosting-readiness_prd.md) · [Impact](automated-hosting-readiness_impact.md)

| Requirements | Behavioral verification |
| --- | --- |
| FR001, BR001–002 | Unit tests in `internal/servicehelper/` verify `renderUnit` output (`Restart=no` vs `Restart=on-failure`, `RestartSec=10s`, `StartLimitIntervalSec=300`, `StartLimitBurst=3`) and `dispatchInstanceOperation` calling `systemctl enable` on `start` / `disable` on `stop` only when `auto_start` is true (`reconfigure` disables when false). API tests verify `POST /instances` propagation and `PUT /instances/{id}/recovery-policy` (succeeds when stopped, rejects 409 when running, rejects 403 for operator/viewer). Vitest tests verify UI checkboxes in `NewInstance` and `Settings`. |
| FR002, BR003 | API tests in `internal/api/` verify clean startup logs attach redacted `startup_logs` summary (`RCONSecret` stripped), fatal startup log lines trigger rollback and fail the update job, and `Logs()` failure triggers rollback. |
| FR003 | `deploy/test_deploy.py` verifies `http://localhost:8080` and `install-service` are absent from installer output, `127.0.0.1:8080` is present, `deploy/sudoers/new-empire-control` allows `backup-capture`, and `deploy/test_bootstrap.py` + `deploy/test_installer_entrypoint.py` verify matching pinned SHA-256 hashes. |
| FR004 | Verify `deploy/reverse-proxy/Caddyfile.example`, `deploy/reverse-proxy/nginx.conf.example`, and `docs/operator-runbook.md` document exact `127.0.0.1:8080`, SSE/tus headers, `public_url` + `secure_cookies`, and firewall rules. |
| FR005 | Run `make check`, `make release-plan`, `make release-test`, and `make release-dry-run` (against clean merged `origin/main` commit with ephemeral key), plus `make test`, `make build`, `make security`, and `scripts/governance-audit.sh`. |

Quality gates note: Per owner authorization on 2026-12-17, pre-existing CRAP (`<10`), Dryer duplication (`<0.8`), and mutation (`>=80%`) baseline failures are deferred to `quality-gates-remediation` and not re-run as blocking gates in this slice.
