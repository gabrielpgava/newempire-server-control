# Implementation review — Non-disruptive scheduled backups

2026-11-23 · **Blocked by mandatory quality gates**

The change reuses the existing durable scheduler, worker, backup pipeline and save-recovery fence. The internal payload remains compatible with previously queued schedules; older recovery records retain their stop fallback. No database migration or dependency was needed. The new status branch errs on the side of neither taking an unsafe snapshot nor stopping an active game.

Focused regression tests failed before the fix and passed afterward. Linux acceptance then uncovered a pre-existing RCON interoperability defect: the VM returned EOF for a combined command and boundary write, but answered both requests when sent in order. The client keeps the existing authenticated, bounded, multi-packet exchange and waits for a valid reply before sending the boundary probe. The ordering regression failed with `write pipe: i/o timeout` before that fix; `go test -race ./internal/rcon ./internal/runtime -count=1` passed afterward.

`GOTOOLCHAIN=go1.27.4 CI=1 make test` and `make security` exited 0 both before and after the transport fix. Chromium Playwright (18/18) ran before the transport fix; its workflow fixtures do not exercise real RCON. The VM exposed a separate file-permission failure. ADR-0005 follows the existing privileged helper, but executes capture under the registered Minecraft identity; archive building and verification share the existing panel code.

| Gate | Result |
| --- | --- |
| CRAP `<10` | `scripts/quality/crap.sh` exited 1 for Go, Python, and TypeScript; `.quality/reports/coverage/crap-{go,python,typescript}-20261123T235912Z-55795.json`. |
| Duplication `<0.8` | `python3 scripts/quality/duplication.py` exited 1, 27 candidates; `.quality/reports/duplication/dryer-20261124T000216Z-58210.txt`. |
| Mutation `>=80%` per language | Not approved. Go rerun exited 1 at 47.63% (3,070 of 6,446), `.quality/reports/mutation/gremlins-go-20261124T000153Z-56874.log`; this predates ADR-0005 code. No passing evidence for Python or TypeScript. The separate remediation work was not altered. |

The test passes do not waive any of these gates.
