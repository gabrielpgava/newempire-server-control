# Impact — Non-disruptive scheduled backups

Linux acceptance exposed an existing RCON interoperability defect: Minecraft 1.21.1 closed the connection when the command and boundary probe arrived together. Sending the unchanged probe only after the first valid response prevents this. This is indispensable to FR001/FR003; authentication, packet bounds and mandatory boundary confirmation remain unchanged. The change is independently revertible, but older code can fail live commands.

Slug: `non-disruptive-scheduled-backups` · 2026-11-23 · [PRD](non-disruptive-scheduled-backups_prd.md)

The scheduler already persists the job classification. The backup worker is the correct decision point because runtime state can change while queued. Persist the scheduled cleanup policy with the save recovery marker. Manual requests cannot supply an internal job marker. Existing instance scoping and serialization remain in force; no separate tenants.

The real-host permission failure requires the managed online read path and one additive helper operation ([ADR-0005](../docs/adr/ADR-0005-online-backup-instance-identity.md)). No database, dependency, public API or UI change. Existing installations must explicitly update their sudoers policy; no production deployment is authorized. The panel still owns verification and storage.

| Risk | Likelihood / impact | Mitigation |
| --- | --- | --- |
| Live but unready runtime gets stopped | Present today / high | Scheduled path fails closed unless ready or confirmed stopped. |
| Saving cannot be re-enabled | Occasional / high | Retain durable fence; report failure; allow explicitly confirmed administrative recovery. |
| Older panel ignores scheduled marker on downgrade | Low / high | Before downgrade, resolve pending save markers and disable backup schedules if outages are unacceptable; never remove markers to bypass recovery. |
| Nightly backup fails when configured RCON is unhealthy | Occasional / medium | Visible job failure and notification; documented manual recovery. |
| Malicious tree redirects capture or broadens helper access | Possible / high | Exact command, recorded root identity, instance UID, confined actual opens, no root file reads. |
| Stream interrupted or older deployment lacks permission | Occasional / high | Fail without catalog entry, clean temporary data, resume saves or retain fence, report failure; rollback policy as specified in ADR-0005. |

Scope excludes host restart and launch verification, restored runtime pipeline, signed release tooling and repository-wide metrics remediation. ADR required to record modification of automatic save recovery safety behavior.
