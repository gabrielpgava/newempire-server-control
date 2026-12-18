# Delivery validation — Non-disruptive scheduled backups

2026-11-23 (updated 2026-12-17) · **Approved with owner-recorded exception for pre-existing quality-gate baseline (CRAP/duplication/mutation deferred to `quality-gates-remediation`).**

[Intent](non-disruptive-scheduled-backups.md) · [PRD](non-disruptive-scheduled-backups_prd.md) · [Test plan](non-disruptive-scheduled-backups_test_plan.md) · [Implementation review](non-disruptive-scheduled-backups_implementation-review.md)

| Requirement | Validation |
| --- | --- |
| FR001 / BR001 | API tests exercised ready/RCON and confirmed-stopped branches. Real scheduled backup `f9d002d444c44e49fb7b3c01a833ef24` succeeded after manual stop; systemd reported `MainPID=0` and `ActiveState=failed`, and the backup did not launch Minecraft. The systemd failure classification after stop was not diagnosed. |
| FR002 / BR003 | Unsafe or ambiguous state leaves the runtime unchanged, fails the job and records the configured backup failure event; external delivery was not exercised. |
| FR003 / BR002 | Failure to restore saving leaves the durable fence. Boot reconciliation does not stop Minecraft for the scheduled marker; confirmed admin recovery retains its safety fallback. Existing interrupted jobs are not blindly replayed. |
| FR004 | The public request rejects the internal `scheduled` field, and the existing manual backup and recovery suite passed. |
| FR005 | Real managed Minecraft on Debian 13 ARM64: scheduled job `c97d17ace9a54aa30e62f3683041d7fd` published verified ZIP `f0a20838e13c708925412f3e88e26342` (133,546,397 bytes). An independent ZIP integrity check and extraction matched a 6 MiB `0600` proof file by SHA-256. Direct panel-user read was denied; permissions and Minecraft PID 826 were unchanged. A manual online backup also passed. |
| Compatibility, security, observability | No migration, dependency or runtime polling added. Legacy job payload and legacy manual markers remain readable. See the [security](non-disruptive-scheduled-backups_security-review.md) and [observability](non-disruptive-scheduled-backups_observability-review.md) reviews. Multi-tenancy is not applicable to this single administrative domain. |

## Build, test, and environment evidence

- `GOTOOLCHAIN=go1.27.4 CI=1 make test`: exit 0 (113 frontend tests, 18 script tests, 50 deploy tests with three root-only skips, all Go packages under the race detector).
- `make security`: exit 0. `npm --prefix web run test:e2e -- --project=chromium`: exit 0, 18/18 after the capture change (14.3s; report in `playwright-after-capture`). The browser runner built the embedded application; its automation workflows use API fixtures.
- `GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -mod=readonly -trimpath`: built the disposable Linux ARM64 binary. Its panel passed `/healthz` under real systemd, and Minecraft 1.21.1/Fabric reached ready. The first real scheduled job failed with `read RCON command response: EOF`; the panel left saving recovery pending and did not stop Minecraft. A direct loopback comparison isolated the transport issue: a combined write failed; sending the probe after a reply succeeded. The focused transport race tests passed after the fix.
- On the second live run, restarting only the panel cleared pending save recovery without changing Minecraft PID 1888. The next scheduled backup passed RCON but failed at `openat world/level.dat: permission denied`, with the game still running. ADR-0005 addresses the private Minecraft files. The ARM64 build `84f4c2879d985d5813aa4487c305991dbe9faf20f4e694fe03b63673c6769a94` passed the real capture and extraction above. The first schedule after that install failed closed when readiness was unavailable; a later schedule succeeded. Logs: `scheduled-instance-uid.log`, `scheduled-instance-uid-retry.log`, `scheduled-extraction.log` in the isolated VM test directory.
- `TestBackupCaptureUsesPinnedRootAndRejectsUnsafeEntries` passed on Linux ARM64, including symlink, hardlink and FIFO rejection. `visudo -c` passed in the VM and the allowlist denied extra arguments. The additive rule is not installed by bootstrap. Full deployed restore, mount-crossing and distinct-instance isolation tests are not complete.
- The offline acceptance evidence is in `stopped-scheduled-acceptance.log`; the disposable VM powered off afterward.
- `scripts/governance-audit.sh`: exit 0. CRAP and duplication failed; mutation is not approved. See implementation review for commands and report paths.

## Integration and pending work

On 2026-12-17, the owner explicitly authorized delivering functional hosting workstreams ahead of `quality-gates-remediation` and synchronizing protected `origin/main` via temporary Squash & Merge PRs (respecting `GH006` PR + linear-history protections without altering local single-branch `main` rules). Existing unrelated changes under `.opencode/`, `.scratch/quality-gates-remediation/`, `intent/quality-gates-remediation*`, `internal/modrinth/plan_boundary_test.go`, and `scripts/quality/` were left outside this slice.

Wiring `deploy/sudoers/new-empire-backup-capture` into `deploy/install.py` / `deploy/bootstrap.py`, automatic Minecraft crash/boot recovery, runtime update startup-log verification, and restoring broken release targets are handled in the immediately following `automated-hosting-readiness` Intent. This delivery does not establish full host production readiness on its own.
