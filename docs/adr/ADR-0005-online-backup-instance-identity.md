# ADR-0005 — Capture managed online backups as the instance user

2026-11-24 · Approved for implementation and disposable local testing only · Owner and agent

[PRD](../../intent/non-disruptive-scheduled-backups_prd.md) · [Impact](../../intent/non-disruptive-scheduled-backups_impact.md) · [ADR-0003](ADR-0003-durable-online-backup-save-recovery.md) · [ADR-0004](ADR-0004-scheduled-backup-save-recovery.md)

## Context and alternatives

In the disposable systemd test Minecraft created `world/level.dat` with mode `0600`; the panel could not open it after RCON save coordination. Shared groups, inherited ACLs and umask cannot guarantee access to Minecraft's replacement files. A root archive reader would make each file lookup privileged. A generic sudo grant would let the panel choose an arbitrary command. Neither is acceptable.

## Decision

Add a read-only, exactly allowlisted `backup-capture <ID>` operation. The existing helper validates the registration and pins the trusted managed root by descriptor and recorded identity. Only a fixed worker with the registered instance's UID/GID, no supplementary groups or elevated capabilities, traverses it. Actual opens must reject symlinks, mount crossings, hardlinks, special files and unexpected managed owners. The caller cannot supply a filesystem root, destination or executable.

The panel owns the bounded temporary archive, verification and catalog publication. Incomplete output, cancellation and unsuccessful worker exit must not produce a catalog entry. Resume saving as soon as capture ends; verification and publication do not require suspended saves. Preserve existing stopped and adopted-instance policies; do not introduce automatic chmod, ownership changes or process stops.

## Consequences and rollback

No database, archive format, account or unit migration. The additive `deploy/sudoers/new-empire-backup-capture` policy is deliberately not installed by bootstrap. An explicit root-owned, `visudo`-checked install is required; authorization covers only the disposable VM. Drain capture work and resolve any pending save fences before removing the new rule; keep verified archives. Restore preview and swap require independent acceptance and are not validated by capture alone. Revisit if the supported deployment model no longer uses one Unix identity per managed instance.
