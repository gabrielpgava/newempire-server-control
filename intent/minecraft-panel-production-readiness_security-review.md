# Security Review — New Empire Server Control Production Readiness

## Risk classification

High. The delivery changes authentication boundaries, filesystem access, job authorization, and local network exposure.

## Findings

No critical or high security defect was found in the reviewed changes.

- **HTTP listener exposure:** `internal/config/config.go` now rejects wildcard and non-loopback HTTP binds because the server does not terminate TLS. `internal/config/config_test.go:30` covers rejected and accepted listener addresses. The README directs remote access through SSH or a same-host HTTPS reverse proxy.
- **Installer origin guidance (residual):** fresh-install output still prints `http://localhost:8080` beside the default `http://127.0.0.1:8080` origin. The exact Origin check rejects a browser using the alias. A local edit was reverted because `deploy/bootstrap.py` pins `install.py` to a fixed source commit and hash; a safe installer correction requires a new trusted source revision. The README/runbook direct operators to the exact Dashboard URL.
- **File authorization:** the backend continues to require administrator permission for list, preview/download, export, and mutation routes (`internal/api/routes.go:74–77`). The Files UI disables its query and suppresses file actions for non-administrators (`web/src/pages/Files.tsx:26, 82`); the viewer browser regression verifies that it sends no file request. Existing API coverage confirms a viewer receives HTTP 403 (`internal/api/api_test.go:569`).
- **Instance authorization and CSRF:** the race-tested API/job suites pass. Existing session, origin, CSRF, rate-limit, role, and revocation tests remain in `make test`.
- **Schedule target validation:** schedule creation checks that its instance is active before persistence (`internal/api/api.go:600`); the regression covers missing and archived targets.
- **Sensitive data:** the browser captures contain no credentials, the CLI/setup tooling avoids printing generated values in non-interactive logs, and no credential file was read or changed during this review.
- **Dependency scan:** `make build && make security` exited 0. `govulncheck` reported zero vulnerabilities in reachable code and one advisory in the required module graph that it did not find called; production `npm audit` reported zero vulnerabilities. See `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/build-security.log`.

## Residual limitations

- HTTPS reverse-proxy cookies, privileged systemd helper permissions, and the real two-instance Minecraft lifecycle were not validated on a supported Linux host. The current host evidence is `docs/evidence/minecraft-panel-production-readiness/runtime-host-prerequisite-2026-11-15.txt`.
- The full runtime-update success path verifies authenticated RCON readiness but does not capture or evaluate a startup-log snapshot before completion. The logs remain available through the existing Logs surface; acceptance semantics for log-based success remain unresolved.
- `crap.sh`, duplication, and mutation are separate mandatory quality gates. Their failures are recorded in the readiness report and are not waived by the passing build or test suite.

## Verdict

**APPROVED WITH RESERVATIONS** for the reviewed security changes. This is not a production-readiness approval; the host-level blockers and mandatory quality-gate failures remain.
