# Operator runbook

This runbook covers the installed Linux/systemd panel. Minecraft lifecycle behavior still requires validation on the target host and Java/Fabric versions; a healthy panel process does not prove a server is ready.

## Network access

The panel's HTTP listener is loopback-only. Do not set `NEC_LISTEN` to a wildcard or LAN address: the application does not terminate TLS. For remote browser access, use an SSH tunnel or a same-host HTTPS reverse proxy to `127.0.0.1:8080` (examples are provided in [deploy/reverse-proxy/Caddyfile.example](../deploy/reverse-proxy/Caddyfile.example) and [deploy/reverse-proxy/nginx.conf.example](../deploy/reverse-proxy/nginx.conf.example)). When exposing behind HTTPS, set `public_url` in `/etc/new-empire-control/config.json` to your exact HTTPS origin and set `"secure_cookies": true`, then restart `new-empire-control.service`. Origin/CSRF checks are exact.

## Host firewall and Minecraft ports

Each instance configures its own `nftables` ingress drop rule for its RCON port (`iifname != "lo" tcp dport <rcon_port> drop`) before startup. Open only the configured Minecraft game TCP port (default `25565`) in your host/cloud firewall (`ufw`/`nftables`) for players; never expose `8080` or instance RCON ports publicly.

First-owner setup uses a protected one-time token in the panel data directory. Read it locally from an interactive terminal and enter it in the setup page. Do not paste the token into logs, tickets, or screenshots. The installer omits it from non-interactive output.

## Service and health checks

Inspect the panel service and its journal without changing its state:

```sh
sudo systemctl status new-empire-control.service --no-pager
sudo journalctl -u new-empire-control.service -b --no-pager
curl --fail --silent --show-error http://127.0.0.1:8080/healthz
```

`/healthz` is a liveness check: HTTP 200 with `{"status":"ok"}` means the HTTP process answered. It does not check SQLite or Minecraft. The signed-in UI uses the authenticated `/api/v1/health` endpoint for the panel database. Minecraft readiness is separate and requires a verified runtime/RCON response; a systemd process alone is not ready.

The updater uses `/internal/health`, which is restricted to loopback and requires the private `health-token` from the data directory. Do not expose that token or use this updater endpoint as an unauthenticated monitoring probe.

The service runs as `new-empire-control`, uses the system journal, restarts after failure, and has a 120-second stop timeout. Review active jobs and recovery state before planned maintenance. Do not run the HTTP service as root or remove `panel.lock` to force a diagnostic.

## Offline diagnostics

The `doctor` command checks initialized SQLite integrity and foreign keys and reports whether the configured runtime helper exists. It does not prove systemd permissions, firewall behavior, Java compatibility, or Minecraft readiness. It needs exclusive access to the panel database, so run it only while the panel service is stopped:

```sh
sudo systemctl stop new-empire-control.service
sudo -u new-empire-control /opt/new-empire-control/control doctor --config /etc/new-empire-control/config.json
sudo systemctl start new-empire-control.service
```

If the command reports that the panel lock is held, stop and investigate the owning process; never delete the lock file as a workaround.

## Jobs, backups, and recovery

Use the Jobs page to inspect a durable job's last step, result, and recovery state. An interrupted job is not automatically replayed. Keep conflicting operations blocked while a recovery marker is unresolved; other instances remain independently manageable.

For online backup-save recovery and restore previews, follow [Job and transaction recovery](job-recovery-operations.md). Restore confirmation must use the exact `preview_hash` from the latest preview. A verified archive is not proof that a restore has been rehearsed.

For instance measurements and notifications, see [Administration overview](admin-dashboard-operations.md). Missing systemd counters or runtime samples are reported as unavailable rather than as measured zero.

## Instance boot and crash recovery

Instances support per-instance `auto_start` (enables the unit on explicit `start` and disables it on explicit `stop`, so intentionally stopped instances remain off across host reboots) and `auto_restart_on_crash` (`Restart=on-failure`, `RestartSec=10s`, bounded by `StartLimitBurst=3` in `300s`). Update these flags in the instance **Settings** page while the instance is stopped.

## Evidence and deployment limits

Record the host OS, systemd version, Java/Fabric versions, exact command, job ID, and sanitized result for operational drills. Keep setup tokens, passwords, RCON secrets, master keys, and the updater health token out of captured logs. See [acceptance evidence](acceptance.md) for verified checks and explicitly untested host-level requirements; do not use this runbook as a production-readiness certification.
