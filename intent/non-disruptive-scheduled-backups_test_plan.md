# Test plan — Non-disruptive scheduled backups

RCON regression: require receipt of a valid response packet before sending the boundary probe on a synchronous connection. Retain tests for fragmented UTF-8, wrong IDs, missing boundary and response limits. Repeat the real Minecraft schedule and check PID and readiness.

2026-11-23 · [Intent](non-disruptive-scheduled-backups.md) · [PRD](non-disruptive-scheduled-backups_prd.md) · [Impact](non-disruptive-scheduled-backups_impact.md)

| Requirements | Evidence |
| --- | --- |
| FR001–002, BR001/003 | Real scheduler enqueue and durable worker on disposable SQLite; assert RCON command order and no stop/start for ready, stopped, unready and unknown runtime; confirm failure event and job error. |
| FR003, BR002 | Inject `save-on` failure, assert no automatic stop, durable marker after automatic reconciliation, and explicit confirmed recovery still capable of stopping the test double. |
| FR004 | Existing manual API, online backup and save-recovery regression tests; verify the internal marker is not honored on manual API input. |
| FR005 | Assert a second Unix identity cannot read Minecraft-owned `0600` but capture includes those bytes, including after replacement. Test registration and path/owner/link/mount rejections, ZIP and tar.zst, selection, output over 4 MiB, interrupted/truncated stream, cleanup, and no catalog entry on failure. Validate successful capture, verification and staged extraction with real Minecraft and unchanged PID, plus a stopped backup that does not launch it. |

Agent owns focused Go race checks, `GOTOOLCHAIN=go1.27.4 make test`, build and locally built Chromium Playwright E2E using the existing harness. Disposable Debian/systemd acceptance separately verifies current code with Fabric and a live schedulable instance, including archive verification and extraction. Deployed restore preview and swap are separate acceptance criteria; extraction alone does not prove restore.

Mandatory project commands are defined in `.ai/context/testing-standards.md`: `make security` (govulncheck v1.9.0 and npm production audit), CRAP with poly-crap 0.8.2 (`<10`), duplication with the pinned Dryer commit (`<0.8`), and all three pinned mutation runners (`>=80%` killed/generated per language, fail closed). Existing failures and unrelated in-progress remediation are not waived. Run `scripts/governance-audit.sh` for the new records.
