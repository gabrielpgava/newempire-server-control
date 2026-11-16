# Observability Review — New Empire Server Control Production Readiness

## Workflow impact

High. Instance jobs, backups/restores, runtime updates, notifications, and service readiness are operational workflows where a misleading success state could risk world data.

## Verified observability

- `/healthz` returned HTTP 200 with `{"status":"ok"}` from the task-owned panel on November 15, 2026. It is a liveness check only.
- Authenticated `/api/v1/health` checks the panel database; `/internal/health` is loopback-only and requires the private updater health token.
- Jobs persist steps, errors, results, and recovery states. The Jobs UI continues to expose those records after reconnect.
- Runtime readiness requires authenticated RCON; systemd running state alone is not shown as Minecraft readiness.
- Unavailable metrics are shown as `Not reported`, distinct from a measured zero. Dashboard and overview browser tests cover both states.
- `internal/api/background.go` logs scheduler and automation failures, incomplete metric samples, deferred notifications, upload cleanup, and session cleanup through `slog`.
- The operator runbook documents journal inspection, liveness/readiness boundaries, offline diagnostics, and recovery guidance without exposing credentials.

Evidence: `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/http-response-2026-11-15.txt`, `docs/evidence/minecraft-panel-production-readiness/commands-2026-11-15/http-server.log`, `docs/evidence/minecraft-panel-production-readiness/live-http-2026-11-15/browser-workflow.json`, and `docs/operator-runbook.md`.

## Findings and residual risks

1. **Medium — runtime update completion does not capture a startup-log snapshot.** The update job in `internal/api/runtime_jobs.go` completes after `awaitReady` sees authenticated RCON readiness. A failed start leaves a useful recovery error, but the success result does not include the startup logs. The existing Logs page remains available, yet PRD FR006 asks for startup and log verification before success. This requires an explicit log acceptance rule and a failing-log regression before claiming that criterion is complete.
2. **High — host diagnostics remain unverified.** No supported Linux/systemd manager is available on the current Darwin workstation. The task's fresh E2E configuration also has no Java executable allowlist. No production host or Minecraft data was used.
3. **High — mandatory CRAP, duplication, and mutation gates are not all passing.** Results and any interrupted mutation attempts are recorded in the evidence logs; thresholds remain unchanged.

No missing secret redaction or uncaught application exception was observed in the live sign-in browser check. The full browser E2E passed 18 UI workflows, but several operational pages use deterministic API fixtures and do not prove live Minecraft behavior.

## Verdict

**Diagnostic readiness:** Moderate for panel-level health, persisted jobs, metrics availability, and journal access; low for a real Minecraft/update incident because the supported host was not exercised and successful update jobs do not capture startup logs.  
**Operational risk:** High until the supported-host lifecycle, backup/restore, and update-recovery drills complete.  
**Recommendations:** Run the documented drills on a disposable Linux/systemd host, define a version-tolerant startup-log acceptance rule with a failing-log regression, and preserve job-correlated log evidence without exposing secret values.

**Verdict: APPROVED WITH RESERVATIONS** for the available panel-level health, job, metric, and log surfaces. This review does not approve production readiness. Real Linux/systemd/Minecraft evidence and the log-verification criterion remain open.
