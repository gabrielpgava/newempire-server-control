# Automated hosting readiness

Slug: `automated-hosting-readiness` · Date: 2026-12-17 · Author: Agent · Intent confirmed by owner.

## Problem and evidence

Even with core lifecycle, Modrinth, backups, schedules, and non-disruptive scheduled backups implemented, self-hosted Minecraft servers cannot yet be operated reliably end-to-end without manual intervention:
1. Managed systemd units are rendered with `Restart=no` and never enabled on start, so Minecraft does not recover from crashes or start after a host reboot.
2. Runtime updates verify RCON readiness only without inspecting startup logs for fatal mixin/entrypoint failures.
3. The official installer (`deploy/install.py`) and sudoers policy (`deploy/sudoers/new-empire-control`) omit `backup-capture` (leaving online scheduled backups failing on `0600` world files), print an origin-incompatible `http://localhost:8080` alias, and print a stale `install-service` instruction.
4. No Caddy/Nginx HTTPS reverse-proxy template exists for remote browser access over `127.0.0.1:8080`.
5. Local check and release targets in `Makefile` (`make check`, `make dist`, `make release-plan`, `make release-test`, `make release-dry-run`, `make test-sandbox`) reference deleted scripts under `scripts/`.

## Users, scope and benefits

Self-hosted Minecraft server owners and administrators gain resilient instance operation (boot persistence, bounded crash recovery), safer runtime updates, an up-to-date installer with working online backup permissions, HTTPS reverse-proxy examples, and a working local build/release verification pipeline.

## Constraints and non-goals

- Keep `main` as the sole local branch and respect remote branch protections via temporary Squash & Merge PRs.
- Preserve all pre-existing uncommitted `quality-gates-remediation` files outside this delivery.
- Owner explicitly authorized delivering this functional hosting slice with a recorded exception deferring pre-existing CRAP/duplication/mutation baseline remediation to `quality-gates-remediation`.
- Non-goals: no official signed GitHub release publication in this slice (only `make release-dry-run` with an ephemeral key), no Minecraft Docker runtime adapter, and no changes to database `SchemaVersion` (JSON-persisted instance settings remain backward-compatible with `SchemaVersion = 3`).

## Success criteria

- Instances support per-instance `auto_start` and `auto_restart_on_crash` configuration via API, systemd unit rendering/enablement, and UI.
- Runtime update jobs capture and verify startup logs before completing, rolling back on fatal errors and redacting RCON credentials.
- Installer and sudoers authorize `backup-capture`, remove the `localhost` origin mismatch and stale `install-service` message, and update pinned bootstrap hashes.
- Reverse-proxy templates (Caddy and Nginx) and runbook guidance cover HTTPS exposure and game-port firewall setup.
- `make check`, `make release-plan`, `make release-test`, and `make release-dry-run` execute successfully using restored local check/release scripts.
