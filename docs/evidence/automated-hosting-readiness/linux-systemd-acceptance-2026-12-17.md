# Live Linux/systemd & Minecraft ARM64 Acceptance Evidence (2026-12-17 / 2026-12-18 UTC)

This record documents end-to-end live acceptance testing of `newempire-server-control` on a disposable Debian 13 ARM64 virtual machine with real `systemd`, `sudo`, `nftables`, `OpenJDK`, and Fabric Minecraft.

> **Disclaimer:** Test-only Minecraft EULA acceptance was exercised inside a disposable, isolated QEMU virtual machine. Physical amd64 validation, live signed-release self-updater rollback, and `quality-gates-remediation` gates remain separate open items.

## Environment & Build

- **Evaluated commit (`origin/main`):** `86c9bb5d066ab80e32371a967e0c14ec1209316e` (`PR #24`, following `7e2d793` `PR #23`, `18c9d09` `PR #22`, `17ce259` `PR #20`, `15035aa` `PR #19`, `2d555dd` `PR #18`)
- **Guest OS & Kernel:** `Debian GNU/Linux 13 (trixie)` (`DEBIAN_VERSION_FULL=13.8`), `Linux 6.12.122+deb13-arm64 #1 SMP Debian 6.12.122-1 (2026-12-15) aarch64`
- **Cloud image verification:** `debian-13-generic-arm64.qcow2` verified against HTTPS `SHA512SUMS` (`659b0c994ed75fc74aeeb1b199b25c584caac2128726546343165e9b5bf5598f838cd6ed72c0a8114498722b796bb5cb3b39fce2a7c435f7f431b3ba03b10a9d`)
- **Service manager & security stack:** `systemd 257 (257.13-1~deb13u1)`, `Sudo version 1.9.16p2`, `nftables v1.1.3`
- **Java runtime:** `openjdk version "21.0.13.1" 2026-11-17` (`/usr/lib/jvm/java-21-openjdk-arm64/bin/java`)
- **Minecraft & Fabric:** Minecraft `1.21.1`, Fabric Loader `0.20.1`, Fabric Installer `1.1.2`
- **Binary:** Static cross-compiled Linux ARM64 binary (`CGO_ENABLED=0 GOOS=linux GOARCH=arm64 GOARM64=v8.0`) installed using `deploy/install.py` (`required_versions()`, `approved_java()`, `visudo --check`, `install()`), starting and enabling `new-empire-control.service`.
- **Sanitization:** No setup tokens, passwords, session cookies, or private credentials were logged or retained; ephemeral QEMU workspace and disk images were deleted upon completion (`QEMU_CLEAN_ZERO_PROCESSES`).

## Live Linux Defects Discovered & Resolved During Acceptance

1. **Unreadable `0600` Minecraft files breaking backup restore preview (`PR #22`, `18c9d09`):**
   - **Symptom:** Real Fabric 1.21.1 creates `world/level.dat` as `0600` owned by `nec-mc-*`. Live `GET /api/v1/instances/{id}/backups/{backupID}/preview` returned `HTTP 503` because `treeManifest` opened every regular file even though `restoreEffects` and `restorePlanHash` only inspect path, directory flag, and byte size.
   - **Fix:** Added `treeStatManifest` in `internal/api/files.go` and switched restore preview and `restore` plan checks to metadata-only stat traversal (`TestRestorePreviewAndRestoreSucceedWithUnreadableInstanceFile`).
2. **`EACCES` on restore / trash / import inside `root:root 0755` `/srv/new-empire/instances` (`PR #23`, `7e2d793`, `ADR-0007`):**
   - **Symptom:** `trustedDir` requires `/srv/new-empire/instances` to remain `root:root 0755` (`st.Mode&0022 == 0`), which caused unprivileged `Mkdir(".nesc-restore-*")`, `Mkdir(".nesc-recovery-*")`, and parent `RenameNoReplace` to fail with `permission denied`.
   - **Fix:** Kept `/srv/new-empire/instances` `root:root 0755`; provisioned panel-owned (`0700`) same-filesystem workspaces (`.nesc-staging` and `.nesc-recovery-<id>`); and added audited, stopped-only `new-empire-runtime restore-commit <instance-id> <stage-id>` to perform `backups.CommitRestore`, POSIX ACL/ownership normalization, and root manifest inode updates.

## Executed Acceptance Tests (Single-Pass Clean Instance `23b66c28b601500602535b1a57b5094e`)

All checks ran sequentially against the live panel HTTP/CSRF API, systemd, nftables, and Fabric 1.21.1 server:

| Test | Scenario | Observed Result |
| --- | --- | --- |
| Install & Health | `visudo --check --file deploy/sudoers/new-empire-control`, `deploy/install.py` `install()`, `GET /healthz`, owner `/api/v1/setup` + `/api/v1/auth/login` | **PASS** — `sudoers` parsed OK (`backup-capture` + `restore-commit`); `new-empire-control.service` enabled/active; `/healthz` 200; auth + CSRF token verified |
| Test 1 | Create Fabric `1.21.1` instance with `auto_start: true` and `auto_restart_on_crash: true` | **PASS** — systemd unit rendered `Restart=on-failure`, `RestartSec=10s`, `StartLimitIntervalSec=300`, `StartLimitBurst=3`; initial `ActiveState=inactive`; `/srv/new-empire/instances` `root:root 0755`; `.nesc-staging` & `.nesc-recovery-23b66c28b601500602535b1a57b5094e` `new-empire-control 0700` |
| Test 2 | `POST /actions/start`, readiness, unit enablement, nftables RCON isolation, RCON `list` | **PASS** — ready PID1 `6117`; `systemctl is-enabled == enabled`; `nft list table inet nec_23b66c28b601500602535b1a57b5094e` confirmed `iifname != "lo" tcp dport 25576 drop`; RCON `list` returned `'There are 0 of a max of 20 players online: '` |
| Test 3 | `kill -9 6117` bounded systemd crash recovery | **PASS** — `systemd` automatically restarted Minecraft cleanly to ready PID2 `6411` |
| Test 4 | Write `0600` `world/acceptance-proof.bin` owned by `nec-mc-*`, trigger live online ZIP backup via `backup-capture`, inspect archive and live preview | **PASS** — backup `e0d4f3009677e6df266b2e26f53e64c7` succeeded without stopping Minecraft (`pid2_unchanged=6411`, `ready=true`); ZIP contained `data/world/level.dat` and `data/world/acceptance-proof.bin` with matching SHA-256 `c09aa3bc50bb49a6fe95f3d1e896d27cf7bf62f41158692f419956c24dcbc1d7`; live `GET /backups/{id}/preview` returned `200` with 64-char `preview_hash` |
| Test 5 | Intentional stop, file `write`/`trash`/`recover` under `root:root 0755` parent, proof deletion, refresh preview, full `POST /backups/{id}/restore` (`restore-commit`), start PID3 | **PASS** — intentional stop disabled unit (`systemctl is-enabled == disabled`); file `write`/`trash`/`recover` succeeded (`FILE_TRASH_RECOVER_PASS`); full restore succeeded (`installed: true`), restored `world/acceptance-proof.bin` matched SHA-256 `c09aa3bc50bb49a6fe95f3d1e896d27cf7bf62f41158692f419956c24dcbc1d7`, root manifest `inode` matched `262146`, and Minecraft started cleanly to ready PID3 `6880` |
| Test 7 | `systemctl restart new-empire-control.service` while Minecraft is running | **PASS** — panel PID changed `1850 -> 7041`, `/healthz` returned 200, re-login succeeded, Minecraft PID `6880` remained unchanged and `ready=true` |
| Test 6 | Stop instance and `PUT /api/v1/instances/{id}/recovery-policy` (`auto_start: false`, `auto_restart_on_crash: false`) | **PASS** — unit updated to `Restart=no` without `Restart=on-failure` and remained `disabled` |

## Additional Verification on `0a5c5a1` / `86c9bb5`

- `make test` (`0a5c5a1`): **114/114** Vitest tests, TypeScript `tsc -b` + Vite production build, **18/18** `scripts/tests`, **51** `deploy` tests (3 root-only skipped on macOS host), and all Go `-race` packages passed.
- `GOOS=linux go test -c -o /dev/null ./internal/servicehelper` and `scripts/governance-audit.sh`: **PASS**.
- `deploy` suite on `86c9bb5`: **51** tests passed (3 root-only skipped on macOS host).
- `go run ./scripts/release dry-run` (`ebdc71d`, before PR #22/#23/#24): built and verified all 9 ephemeral-signed release assets in an isolated clean clone; an official signed release (`v0.2.0`) has **not** yet been published.
